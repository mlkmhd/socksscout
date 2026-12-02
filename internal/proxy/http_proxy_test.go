package proxy

import (
	"fmt"
	"io"
	"net"
	"testing"
	"time"
)

func TestHTTPProxyScopesPublicUpstreamsToProbeTarget(t *testing.T) {
	ctx := t.Context()
	target := "push.zulipchat.com:443"
	public, publicDone := listenOnce(t, func(conn net.Conn) error {
		line, err := readConnect(conn)
		if err != nil {
			return err
		}
		if line != "CONNECT "+target+" HTTP/1.1\r\n" {
			return fmt.Errorf("wrong target on public upstream: %q", line)
		}
		_, err = io.WriteString(conn, "HTTP/1.1 200 OK\r\n\r\nrelay")
		return err
	})
	fallback, fallbackDone := listenOnce(t, func(conn net.Conn) error {
		line, err := readConnect(conn)
		if err != nil {
			return err
		}
		if line != "GET http://127.0.0.1/private HTTP/1.1\r\n" {
			return fmt.Errorf("unexpected fallback request: %q", line)
		}
		_, err = io.WriteString(conn, "HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\n\r\n")
		return err
	})
	config := httpProxyConfig{target: target, fallback: fallback}
	pool := &proxyPool{retry: make(chan struct{}, 1)}
	setTestRoutes(pool, []upstream{{protocol: "http", address: public}})
	serve := func(conn net.Conn) error {
		config.serve(ctx, conn, pool)
		return nil
	}
	listener, served := listenOnce(t, serve)
	conn, err := (upstream{protocol: "http", address: listener}).connect(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	conn.SetReadDeadline(time.Now().Add(time.Second))
	var payload [5]byte
	if _, err := io.ReadFull(conn, payload[:]); err != nil || string(payload[:]) != "relay" {
		t.Fatalf("tunnel payload %q: %v", payload, err)
	}
	conn.Close()
	if err := <-served; err != nil {
		t.Fatal(err)
	}
	listener, served = listenOnce(t, serve)
	conn, err = net.DialTimeout("tcp", listener, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	conn.SetDeadline(time.Now().Add(time.Second))
	if _, err := io.WriteString(conn, "GET http://127.0.0.1/private HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	status := make([]byte, len("HTTP/1.1 403"))
	if _, err := io.ReadFull(conn, status); err != nil || string(status) != "HTTP/1.1 403" {
		t.Fatalf("fallback status %q: %v", status, err)
	}
	conn.Close()
	for _, done := range []<-chan error{publicDone, fallbackDone, served} {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

func TestHTTPModeBindsProbeToPublicTLSHost(t *testing.T) {
	t.Setenv("PROBE_URL", "https://push.zulipchat.com/api/v1/remotes/server/analytics")
	t.Setenv("PROBE_STATUS", "405")
	t.Setenv("PROBE_BODY_CONTAINS", "allowed_methods")
	t.Setenv("PROBE_DIRECT_FIRST", "true")
	t.Setenv("HTTP_PROXY_LISTEN", ":4750")
	t.Setenv("HTTP_PROXY_FALLBACK", "zulip:4750")
	probe, err := loadProbeConfig()
	if err != nil {
		t.Fatal(err)
	}
	config, err := loadHTTPProxyConfig(probe)
	if err != nil {
		t.Fatal(err)
	}
	if config.target != "push.zulipchat.com:443" || config.checkAddr != "127.0.0.1:4750" || probe.status != 405 || probe.telegram || !probe.direct {
		t.Fatalf("wrong configuration: %+v %+v", config, probe)
	}
	t.Setenv("HTTP_PROXY_LISTEN", "")
	if _, err := loadHTTPProxyConfig(probe); err == nil {
		t.Fatal("unscoped SOCKS5 must not allow direct routing")
	}
	t.Setenv("PROBE_URL", "https://169.254.169.254/")
	if _, err := loadProbeConfig(); err == nil {
		t.Fatal("private target accepted")
	}
}
