package main

import (
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

func TestTunnelProxyLifecycle(t *testing.T) {
	// Read-only smoke test of the native ABI. System writes use an in-memory adapter.
	if _, err := platformReadProxy(); err != nil {
		t.Fatal(err)
	}
	before := proxySettings{Flags: 11, URL: "http://old.invalid/proxy.pac"}
	current := before
	originalRead, originalWrite := readUserProxy, writeUserProxy
	defer func() { readUserProxy, writeUserProxy = originalRead, originalWrite }()
	readUserProxy = func() (proxySettings, error) { return current, nil }
	writeUserProxy = func(settings proxySettings) error { current = settings; return nil }
	a := newTestApp(t)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	a.forwards = map[string]*forwardSession{"dynamic": {listener: listener, dynamic: true}}
	if err = a.SetTunnelProxyFollow(true); err != nil {
		t.Fatal(err)
	}
	defer a.detachProxy()
	state, err := a.TunnelProxyState()
	if err != nil || !state.Follow || !state.Active {
		t.Fatal("proxy did not activate", err)
	}
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	response, err := (&http.Client{Transport: transport}).Get(current.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil || !strings.Contains(string(body), "SOCKS5 "+listener.Addr().String()) {
		t.Fatal("unexpected PAC response")
	}
	if err = a.SetTunnelProxyFollow(false); err != nil || current != before {
		t.Fatal("previous proxy not restored", err)
	}
	if err = a.SetTunnelProxyFollow(true); err != nil {
		t.Fatal(err)
	}
	external := proxySettings{Flags: 1}
	current = external
	if err = a.detachProxy(); err != nil || current != external {
		t.Fatal("overwrote external proxy change", err)
	}
}
