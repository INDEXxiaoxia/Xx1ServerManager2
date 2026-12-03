package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"ServerManager2/internal/sshx"
	"golang.org/x/crypto/ssh"
)

// The SSH server only accepts channels for a fictitious DNS name. Echoing
// their payload also verifies that domain lookup is delegated to SSH.
func TestForwardThroughSSH(t *testing.T) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{NoClientAuth: true}
	cfg.AddHostKey(signer)
	listen := func() net.Listener {
		l, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Close() })
		return l
	}
	endpoint := listen()
	go func() {
		socket, err := endpoint.Accept()
		if err != nil {
			return
		}
		conn, channels, requests, err := ssh.NewServerConn(socket, cfg)
		if err != nil {
			return
		}
		defer conn.Close()
		go ssh.DiscardRequests(requests)
		for ch := range channels {
			var address struct {
				Host       string
				Port       uint32
				Origin     string
				OriginPort uint32
			}
			if ch.ChannelType() != "direct-tcpip" || ssh.Unmarshal(ch.ExtraData(), &address) != nil || address.Host != "echo.test" || address.Port != 8000 {
				ch.Reject(ssh.Prohibited, "invalid destination")
				continue
			}
			c, r, e := ch.Accept()
			if e != nil {
				continue
			}
			go ssh.DiscardRequests(r)
			go func() { defer c.Close(); io.Copy(c, c) }()
		}
	}()
	client := sshx.New("127.0.0.1", endpoint.Addr().(*net.TCPAddr).Port, "tester", "", 4)
	if err := client.Connect(); err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	for _, dynamic := range []bool{false, true} {
		t.Run(fmt.Sprint("dynamic=", dynamic), func(t *testing.T) {
			local := listen()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			session := forwardSession{client: client, dynamic: dynamic}
			done := make(chan struct{})
			go func() {
				defer close(done)
				c, e := local.Accept()
				if e == nil {
					session.serve(ctx, c, "echo.test:8000")
				}
			}()
			c, err := net.Dial("tcp", local.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(4 * time.Second))
			read := func(n int) []byte {
				b := make([]byte, n)
				if _, err := io.ReadFull(c, b); err != nil {
					t.Fatal(err)
				}
				return b
			}
			if dynamic {
				c.Write([]byte{5, 1, 0})
				if string(read(2)) != "\x05\x00" {
					t.Fatal("SOCKS negotiation failed")
				}
				req := append([]byte{5, 1, 0, 3, 9}, []byte("echo.test")...)
				c.Write(binary.BigEndian.AppendUint16(req, 8000))
				if read(10)[1] != 0 {
					t.Fatal("SOCKS connection failed")
				}
			}
			io.WriteString(c, "hello")
			if string(read(5)) != "hello" {
				t.Fatal("echo mismatch")
			}
			cancel()
			select {
			case <-done:
			case <-time.After(4 * time.Second):
				t.Fatal("active connection survived stop")
			}
		})
	}
}
