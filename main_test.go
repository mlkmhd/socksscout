package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func listenOnce(t *testing.T, handler func(net.Conn) error) (string, <-chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(3 * time.Second))
		done <- handler(conn)
	}()
	return listener.Addr().String(), done
}

func readConnect(conn net.Conn) (string, error) {
	reader := bufio.NewReader(conn)
	request, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		if line == "\r\n" {
			return request, nil
		}
	}
}

func TestLocalSocksToHTTPConnectWithFailover(t *testing.T) {
	bad, badDone := listenOnce(t, func(conn net.Conn) error {
		if _, err := readConnect(conn); err != nil {
			return err
		}
		_, err := io.WriteString(conn, "HTTP/1.1 503 Unavailable\r\n\r\n")
		return err
	})
	good, goodDone := listenOnce(t, func(conn net.Conn) error {
		request, err := readConnect(conn)
		if err != nil {
			return err
		}
		if request != "CONNECT example.com:443 HTTP/1.1\r\n" {
			return fmt.Errorf("unexpected request: %q", request)
		}
		// Application bytes can arrive in the same packet as the CONNECT response.
		_, err = io.WriteString(conn, "HTTP/1.1 200 OK\r\n\r\nhello")
		return err
	})
	pool := &proxyPool{retry: make(chan struct{}, 1)}
	pool.set([]upstream{{"http", bad}, {"http", good}})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		if conn, err := listener.Accept(); err == nil {
			serveClient(t.Context(), conn, pool)
		}
	}()
	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(3 * time.Second))
	if err := socksConnect(conn, "example.com:443"); err != nil {
		t.Fatal(err)
	}
	var payload [5]byte
	if _, err := io.ReadFull(conn, payload[:]); err != nil || string(payload[:]) != "hello" {
		t.Fatalf("tunneled data = %q, error = %v", payload, err)
	}
	for _, done := range []<-chan error{badDone, goodDone} {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if len(pool.retry) != 1 {
		t.Fatal("failover should trigger a rescan")
	}
}

func TestSocksUpstreamReceivesHostname(t *testing.T) {
	addr, done := listenOnce(t, func(conn net.Conn) error {
		greeting := make([]byte, 3)
		if _, err := io.ReadFull(conn, greeting); err != nil {
			return err
		}
		if string(greeting) != "\x05\x01\x00" {
			return fmt.Errorf("bad greeting: %v", greeting)
		}
		if _, err := conn.Write([]byte{5, 0}); err != nil {
			return err
		}
		want := "\x05\x01\x00\x03\x0ctelegram.org\x01\xbb"
		got := make([]byte, len(want))
		if _, err := io.ReadFull(conn, got); err != nil {
			return err
		}
		if string(got) != want {
			return fmt.Errorf("destination did not arrive as a hostname: %q", got)
		}
		_, err := conn.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
		return err
	})
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	conn, err := (upstream{"socks5", addr}).connect(ctx, "telegram.org:443")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestEstablishedTunnelFailurePromotesBackup(t *testing.T) {
	broken, brokenDone := listenOnce(t, func(conn net.Conn) error {
		if _, err := readConnect(conn); err != nil {
			return err
		}
		if _, err := io.WriteString(conn, "HTTP/1.1 200 OK\r\n\r\n"); err != nil {
			return err
		}
		var data [1]byte
		if _, err := io.ReadFull(conn, data[:]); err != nil {
			return err
		}
		return conn.(*net.TCPConn).SetLinger(0)
	})
	backup, backupDone := listenOnce(t, func(conn net.Conn) error {
		if _, err := readConnect(conn); err != nil {
			return err
		}
		_, err := io.WriteString(conn, "HTTP/1.1 200 OK\r\n\r\n backup")
		return err
	})
	primary, fallback := upstream{"http", broken}, upstream{"http", backup}
	pool := &proxyPool{retry: make(chan struct{}, 1)}
	pool.set([]upstream{primary, fallback})
	connect := func() net.Conn {
		client, relay := net.Pipe()
		t.Cleanup(func() { client.Close() })
		go serveClient(t.Context(), relay, pool)
		client.SetDeadline(time.Now().Add(3 * time.Second))
		if err := socksConnect(client, "example.com:443"); err != nil {
			t.Fatal(err)
		}
		return client
	}
	first := connect()
	if _, err := first.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("expected client tunnel to close, got %v", err)
	}
	// A scan that started before the failure must not immediately restore the bad route.
	pool.set([]upstream{primary, fallback})
	if got := pool.snapshot(); !slices.Equal(got, []upstream{fallback}) {
		t.Fatalf("active routes after failure = %v", got)
	}
	second := connect()
	var data [7]byte
	if _, err := io.ReadFull(second, data[:]); err != nil || string(data[:]) != " backup" {
		t.Fatalf("backup reply %q, error %v", data, err)
	}
	for _, done := range []<-chan error{brokenDone, backupDone} {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

func TestNoFirstResponseTimesOut(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	failed := make(chan error, 1)
	tunnel := &observedTunnel{Conn: client, timeout: 25 * time.Millisecond, fail: func(err error) { failed <- err }}
	go io.Copy(io.Discard, server)
	if _, err := tunnel.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	if _, err := tunnel.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("expected read timeout, got %v", err)
	}
	if err := <-failed; !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("incorrect failure reported: %v", err)
	}
}

func TestSelectFastestTelegramCompatibleRoute(t *testing.T) {
	slow := upstream{"http", "1.1.1.1:80"}
	fast := upstream{"socks5", "8.8.8.8:1080"}
	httpsOnly := upstream{"http", "9.9.9.9:80"}
	pool := &proxyPool{}
	selectFastest(pool, []measurement{
		{slow, 300 * time.Millisecond, true},
		{httpsOnly, 10 * time.Millisecond, false},
		{fast, 200 * time.Millisecond, true},
	})
	if got := pool.snapshot(); !slices.Equal(got, []upstream{fast, slow, httpsOnly}) {
		t.Fatalf("incorrect priority: %v", got)
	}
}

func TestFeedRejectsLocalAddresses(t *testing.T) {
	list := "127.0.0.1:1080\n192.168.1.1:8080\n[::1]:1080\n10.0.0.1:3128\n1.1.1.1:3128\n1.1.1.1:3128\n"
	candidates, err := parseFeed(strings.NewReader(list), "http")
	if err != nil || len(candidates) != 1 || candidates[0].address != "1.1.1.1:3128" {
		t.Fatalf("parsed candidates = %v, error = %v", candidates, err)
	}
}
