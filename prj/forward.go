package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ServerManager2/internal/sshx"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type ForwardConfig struct {
	ID, Name, Server, Kind, Target, Note string
	Port                                 int
}
type forwardSession struct {
	listener net.Listener
	client   *sshx.Client
	dynamic  bool
	cancel   context.CancelFunc
}

func forwardTarget(raw string) (string, error) {
	if !strings.Contains(raw, "://") {
		raw = "tcp://" + raw
	}
	u, e := url.Parse(raw)
	if e != nil || u.User != nil || u.Hostname() == "" {
		return "", errors.New("请输入有效的目标地址")
	}
	port := u.Port()
	switch u.Scheme {
	case "http":
		if port == "" {
			port = "80"
		}
	case "https":
		if port == "" {
			port = "443"
		}
	case "tcp":
		if u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
			return "", errors.New("TCP 地址应为 主机:端口")
		}
	default:
		return "", errors.New("地址支持 TCP、HTTP 或 HTTPS")
	}
	n, e := strconv.Atoi(port)
	if e != nil || n < 1 || n > 65535 {
		return "", errors.New("目标端口须为 1–65535")
	}
	return net.JoinHostPort(u.Hostname(), port), nil
}

func (a *App) ActiveForwards() []string {
	a.forwardMu.Lock()
	defer a.forwardMu.Unlock()
	ids := []string{}
	for id := range a.forwards {
		ids = append(ids, id)
	}
	return ids
}

func (a *App) CheckForward(f ForwardConfig, start bool) error {
	a.forwardMu.Lock()
	defer a.forwardMu.Unlock()
	if a.locked.Load() {
		return errors.New("请先解锁")
	}
	if f.ID == "" || strings.TrimSpace(f.Name) == "" || f.Server == "" || f.Port < 1 || f.Port > 65535 {
		return errors.New("请填写名称、服务器和有效的本机端口")
	}
	dynamic := f.Kind == "dynamic"
	if !dynamic && f.Kind != "local" {
		return errors.New("未知转发类型")
	}
	target := ""
	if !dynamic {
		var err error
		target, err = forwardTarget(f.Target)
		if err != nil {
			return err
		}
	}
	if a.forwards[f.ID] != nil {
		return errors.New("该转发正在运行")
	}
	if start && dynamic {
		for _, s := range a.forwards {
			if s.dynamic {
				return errors.New("请先停用正在运行的动态转发")
			}
		}
	}
	step := func(n int) { runtime.EventsEmit(a.ctx, "forward:step", f.ID, n) }
	step(0)
	l, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(f.Port)))
	if err != nil {
		return fmt.Errorf("本机端口不可用：%w", err)
	}
	keep := false
	defer func() {
		if !keep {
			l.Close()
		}
	}()
	step(1)
	sv, err := a.getServerWithPassword(f.Server)
	if err != nil {
		return err
	}
	client := a.newServerClient(sv, 10)
	if err = client.Connect(); err != nil {
		return fmt.Errorf("SSH 连接失败：%w", err)
	}
	defer func() {
		if !keep {
			client.Close()
		}
	}()
	if !dynamic {
		step(2)
		ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
		conn, err := client.DialForward(ctx, target)
		cancel()
		if err != nil {
			return fmt.Errorf("服务器连接目标失败：%w", err)
		}
		conn.Close()
	}
	if !start {
		return nil
	}
	if dynamic {
		follow, err := a.store.GetSetting(proxyFollow)
		if err != nil {
			return err
		}
		if follow == "true" {
			if err = a.attachProxy(f.Port); err != nil {
				return fmt.Errorf("系统代理启用失败：%w", err)
			}
		}
	}
	if a.forwards == nil {
		a.forwards = map[string]*forwardSession{}
	}
	ctx, cancel := context.WithCancel(a.ctx)
	s := &forwardSession{l, client, dynamic, cancel}
	a.forwards[f.ID] = s
	keep = true
	go func() {
		client.WaitForDisconnect()
		a.forwardMu.Lock()
		defer a.forwardMu.Unlock()
		if a.forwards[f.ID] == s {
			a.closeForward(f.ID)
		}
	}()
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go s.serve(ctx, conn, target)
		}
	}()
	return nil
}
func (a *App) closeForward(id string) {
	if s := a.forwards[id]; s != nil {
		if s.dynamic {
			a.detachProxy()
		}
		delete(a.forwards, id)
		s.cancel()
		s.listener.Close()
		s.client.InterruptTransport()
	}
}
func (a *App) StopForward(id string) {
	a.forwardMu.Lock()
	defer a.forwardMu.Unlock()
	a.closeForward(id)
}
func (a *App) stopForwards() {
	a.forwardMu.Lock()
	defer a.forwardMu.Unlock()
	for id := range a.forwards {
		a.closeForward(id)
	}
}

// SOCKS5 supports CONNECT with remote DNS. Only the loopback listener accepts requests.
func socksTarget(c net.Conn) (string, error) {
	read := func(n int) ([]byte, error) { b := make([]byte, n); _, e := io.ReadFull(c, b); return b, e }
	h, e := read(2)
	if e != nil || h[0] != 5 {
		return "", errors.New("SOCKS5 required")
	}
	methods, e := read(int(h[1]))
	if e != nil {
		return "", e
	}
	if !strings.ContainsRune(string(methods), 0) {
		c.Write([]byte{5, 255})
		return "", errors.New("unsupported authentication")
	}
	if _, e = c.Write([]byte{5, 0}); e != nil {
		return "", e
	}
	h, e = read(4)
	if e != nil {
		return "", e
	}
	if h[0] != 5 || h[1] != 1 || h[2] != 0 {
		socksReply(c, 7)
		return "", errors.New("CONNECT required")
	}
	var host string
	switch h[3] {
	case 1, 4:
		n := 4
		if h[3] == 4 {
			n = 16
		}
		b, e := read(n)
		if e != nil {
			return "", e
		}
		host = net.IP(b).String()
	case 3:
		n, e := read(1)
		if e != nil {
			return "", e
		}
		b, e := read(int(n[0]))
		if e != nil || len(b) == 0 {
			return "", errors.New("invalid domain")
		}
		host = string(b)
	default:
		socksReply(c, 8)
		return "", errors.New("unsupported address")
	}
	p, e := read(2)
	if e != nil {
		return "", e
	}
	return net.JoinHostPort(host, strconv.Itoa(int(binary.BigEndian.Uint16(p)))), nil
}
func socksReply(c net.Conn, status byte) { c.Write([]byte{5, status, 0, 1, 0, 0, 0, 0, 0, 0}) }
func (s *forwardSession) serve(ctx context.Context, local net.Conn, target string) {
	defer local.Close()
	stop := context.AfterFunc(ctx, func() { local.Close() })
	defer stop()
	if s.dynamic {
		local.SetDeadline(time.Now().Add(12 * time.Second))
		var err error
		target, err = socksTarget(local)
		if err != nil {
			return
		}
	}
	dial, cancel := context.WithTimeout(ctx, 10*time.Second)
	remote, err := s.client.DialForward(dial, target)
	cancel()
	if err != nil {
		if s.dynamic {
			socksReply(local, 5)
		}
		return
	}
	defer remote.Close()
	if s.dynamic {
		socksReply(local, 0)
		local.SetDeadline(time.Time{})
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		io.Copy(remote, local)
		if half, ok := remote.(interface{ CloseWrite() error }); ok {
			half.CloseWrite()
		}
	}()
	io.Copy(local, remote)
	local.(*net.TCPConn).CloseWrite()
	<-done
}
