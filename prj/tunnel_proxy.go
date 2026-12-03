package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"runtime"
	"time"

	"github.com/google/uuid"
)

var readUserProxy = platformReadProxy
var writeUserProxy = platformWriteProxy

const proxyJournal = "forward.proxy.recovery"
const proxyFollow = "forward.proxy.follow"

type proxySettings struct {
	Flags uint32
	URL   string
}
type proxyBackup struct{ Before, Installed proxySettings }
type tunnelProxy struct {
	server    *http.Server
	release   func()
	installed proxySettings
	warning   string
}
type TunnelProxyStatus struct {
	Supported, Follow, Active bool
	Warning                   string
}

// The forwarding mutex serializes preference changes, startup and shutdown.
func (a *App) TunnelProxyState() (TunnelProxyStatus, error) {
	a.forwardMu.Lock()
	defer a.forwardMu.Unlock()
	supported := runtime.GOOS == "windows"
	follow, err := a.store.GetSetting(proxyFollow)
	state := TunnelProxyStatus{Supported: supported, Follow: follow == "true", Warning: a.proxy.warning}
	if a.proxy.server != nil {
		current, e := readUserProxy()
		if e != nil {
			return state, e
		}
		state.Active = current == a.proxy.installed
		if !state.Active {
			state.Warning = "系统代理设置已被其他程序更改"
		}
	}
	return state, err
}
func (a *App) SetTunnelProxyFollow(enable bool) error {
	a.forwardMu.Lock()
	defer a.forwardMu.Unlock()
	if runtime.GOOS != "windows" || a.locked.Load() {
		return errors.New("请在已解锁的 Windows 客户端中设置系统代理")
	}
	if enable {
		for _, s := range a.forwards {
			if s.dynamic {
				if err := a.attachProxy(s.listener.Addr().(*net.TCPAddr).Port); err != nil {
					return err
				}
				break
			}
		}
	} else if err := a.detachProxy(); err != nil {
		return err
	}
	if err := a.store.SetSetting(proxyFollow, fmt.Sprint(enable)); err != nil {
		if enable {
			a.detachProxy()
		}
		return err
	}
	a.proxy.warning = ""
	return nil
}
func (a *App) restoreProxyBackup() error {
	raw, err := a.store.GetSetting(proxyJournal)
	if err != nil || raw == "" {
		return err
	}
	var backup proxyBackup
	if err = json.Unmarshal([]byte(raw), &backup); err != nil {
		return err
	}
	current, err := readUserProxy()
	if err != nil {
		return err
	}
	if current == backup.Installed {
		if err = writeUserProxy(backup.Before); err != nil {
			return err
		}
	}
	return a.store.SetSetting(proxyJournal, "")
}
func (a *App) recoverProxy() {
	if runtime.GOOS != "windows" {
		return
	}
	raw, err := a.store.GetSetting(proxyJournal)
	if err != nil || raw == "" {
		return
	}
	release, err := claimUserProxy()
	if err != nil {
		return
	}
	defer release()
	if err = a.restoreProxyBackup(); err != nil {
		a.proxy.warning = err.Error()
	}
}
func (a *App) attachProxy(port int) error {
	if a.proxy.server != nil {
		return nil
	}
	release, err := claimUserProxy()
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			release()
		}
	}()
	if err = a.restoreProxyBackup(); err != nil {
		return err
	}
	before, err := readUserProxy()
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer func() {
		if !keep {
			listener.Close()
		}
	}()
	path := "/" + uuid.NewString() + ".pac"
	installed := proxySettings{Flags: 5, URL: "http://" + listener.Addr().String() + path} // DIRECT | AUTO_PROXY_URL
	data, err := json.Marshal(proxyBackup{before, installed})
	if err != nil {
		return err
	}
	if err = a.store.SetSetting(proxyJournal, string(data)); err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(w, "function FindProxyForURL(url, host) { if (host === 'localhost' || host === '127.0.0.1' || host === '[::1]' || host === '::1') return 'DIRECT'; return 'SOCKS5 127.0.0.1:%d'; }", port)
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 4 * time.Second, IdleTimeout: 10 * time.Second}
	go server.Serve(listener)
	if err = writeUserProxy(installed); err != nil {
		server.Close()
		return errors.Join(err, a.restoreProxyBackup())
	}
	a.proxy = tunnelProxy{server: server, release: release, installed: installed}
	keep = true
	return nil
}
func (a *App) detachProxy() error {
	if a.proxy.server == nil {
		if a.proxy.warning != "" {
			a.recoverProxy()
			raw, err := a.store.GetSetting(proxyJournal)
			if err != nil {
				return err
			}
			if raw != "" {
				return errors.New(a.proxy.warning)
			}
		}
		return nil
	}
	err := a.restoreProxyBackup()
	a.proxy.server.Close()
	a.proxy.release()
	a.proxy = tunnelProxy{}
	if err != nil {
		a.proxy.warning = fmt.Sprintf("恢复系统代理失败：%v", err)
	}
	return err
}
