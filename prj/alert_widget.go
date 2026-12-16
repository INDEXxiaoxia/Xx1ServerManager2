package main

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"sort"
	"sync"
	"time"
)

//go:embed widget/*
var widgetAssets embed.FS

type widgetProcess struct {
	sync.Mutex
	pipe     io.WriteCloser
	previous []byte
	retry    time.Time
}
type widgetData struct {
	Theme, Normal, Alarm, Size string
	Items                      []alertStatus
	Rules, TotalRules          int
}

func (a *App) SetAlertTheme(name string) {
	if slices.Contains([]string{"light", "dark", "cyber", "sakura", "gemini"}, name) {
		a.alerts.Lock()
		a.alerts.theme = name
		a.alerts.Unlock()
	}
}
func (a *App) closeAlertWidget() {
	p := &a.widget
	p.Lock()
	defer p.Unlock()
	if p.pipe != nil {
		p.pipe.Close()
		p.pipe = nil
	}
	p.previous = nil
	p.retry = time.Time{}
}
func (a *App) syncAlertWidget() {
	m := &a.alerts
	m.Lock()
	enabled := m.options.Widget
	data := widgetData{Size: m.options.WidgetSize, Theme: m.theme, TotalRules: len(m.rules)}
	if enabled {
		if m.options.Custom {
			data.Normal = m.options.NormalImage
			data.Alarm = m.options.AlarmImage
		}
		for _, s := range m.states {
			if s.Message != "" {
				data.Items = append(data.Items, s)
			}
		}
		for _, r := range m.rules {
			if r.Enabled {
				data.Rules++
			}
		}
	}
	m.Unlock()
	if !enabled {
		a.closeAlertWidget()
		return
	}
	sort.Slice(data.Items, func(i, j int) bool { return data.Items[i].At.After(data.Items[j].At) })
	b, e := json.Marshal(data)
	if e != nil {
		return
	}
	p := &a.widget
	p.Lock()
	defer p.Unlock()
	if p.pipe == nil {
		if time.Now().Before(p.retry) {
			return
		}
		p.retry = time.Now().Add(5 * time.Second)
		exe, e := os.Executable()
		if e != nil {
			return
		}
		cmd := exec.CommandContext(a.ctx, exe, "--alert-widget")
		pipe, e := cmd.StdinPipe()
		if e != nil {
			return
		}
		if e = cmd.Start(); e != nil {
			pipe.Close()
			return
		}
		p.pipe = pipe
		go func() {
			cmd.Wait()
			p.Lock()
			if p.pipe == pipe {
				pipe.Close()
				p.pipe = nil
				p.previous = nil
			}
			p.Unlock()
		}()
	}
	if bytes.Equal(b, p.previous) {
		return
	}
	if _, e = p.pipe.Write(append(b, '\n')); e != nil {
		p.pipe.Close()
		p.pipe = nil
		p.previous = nil
		return
	}
	p.previous = b
}
func runAlertWidget() error {
	files, _ := fs.Sub(widgetAssets, "widget")
	var mu sync.RWMutex
	state := []byte("{}")
	title := fmt.Sprintf("Xx1 · 监测报警 %d", os.Getpid())
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/state.json" {
			http.NotFound(w, r)
			return
		}
		mu.RLock()
		defer mu.RUnlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(state)
	})
	return wails.Run(&options.App{Title: title, Width: 360, Height: 68, StartHidden: true, Frameless: true, DisableResize: true, AlwaysOnTop: true, BackgroundColour: &options.RGBA{}, Windows: &windows.Options{DisableFramelessWindowDecorations: true, WindowIsTranslucent: true, WebviewIsTransparent: true, WindowClassName: fmt.Sprintf("Xx1Widget%d", os.Getpid()), DisableWindowIcon: true}, AssetServer: &assetserver.Options{Assets: files, Handler: handler}, OnDomReady: func(ctx context.Context) {
		savePosition := positionAlertWidget(title)
		runtime.WindowShow(ctx)
		done := make(chan struct{})
		go func() {
			ticker := time.NewTicker(500 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					savePosition()
				case <-done:
					savePosition()
					runtime.Quit(ctx)
					return
				}
			}
		}()
		go func() {
			scanner := bufio.NewScanner(os.Stdin)
			scanner.Buffer(make([]byte, 8192), 4<<20)
			size := "large"
			for scanner.Scan() {
				var update struct{ Size string }
				if json.Unmarshal(scanner.Bytes(), &update) == nil && update.Size != size {
					w, h := 360, 68
					switch update.Size {
					case "medium":
						w, h = 288, 58
					case "xl":
						w, h = 448, 84
					}
					runtime.WindowSetSize(ctx, w, h)
					clampAlertWidget(title)
					size = update.Size
				}

				mu.Lock()
				state = slices.Clone(scanner.Bytes())
				mu.Unlock()
			}
			close(done)
		}()
	}})
}
