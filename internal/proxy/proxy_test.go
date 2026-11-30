package proxy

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
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	dead := upstream{protocol: "http", address: closed.Addr().String()}
	defer closed.Close()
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
	rejected, backup := upstream{protocol: "http", address: bad}, upstream{protocol: "http", address: good}
	routes := []upstream{dead, rejected, backup}
	pool.set(routes)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	closed.Close()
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
	// An upstream TCP dial failure remains global even after an in-flight scan finishes.
	pool.set(routes)
	if got := pool.snapshot(); !slices.Equal(got, []upstream{rejected, backup}) {
		t.Fatalf("active routes = %v", got)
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
	conn, err := (upstream{protocol: "socks5", address: addr}).connect(ctx, "telegram.org:443")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestSpeedRankingSwitchesNewConnectionsAcrossDestinations(t *testing.T) {
	serve := func(target, response string) (string, <-chan error) {
		return listenOnce(t, func(conn net.Conn) error {
			request, err := readConnect(conn)
			if err != nil {
				return err
			}
			if request != "CONNECT "+target+" HTTP/1.1\r\n" {
				return fmt.Errorf("unexpected request: %q", request)
			}
			_, err = io.WriteString(conn, "HTTP/1.1 200 OK\r\n\r\n"+response)
			return err
		})
	}
	const firstTarget = "example.com:443"
	const otherTarget = "1.1.1.1:443"
	primaryAddress, primaryDone := serve(firstTarget, "primary")
	backupAddress, backupDone := serve(otherTarget, "backup")
	primary := upstream{protocol: "http", address: primaryAddress}
	backup := upstream{protocol: "http", address: backupAddress}
	pool := &proxyPool{}
	pool.set([]upstream{primary, backup})
	checkReply := func(target, want string) {
		conn := connectLocalSocks(t, pool, target)
		defer conn.Close()
		got := make([]byte, len(want))
		if _, err := io.ReadFull(conn, got); err != nil || string(got) != want {
			t.Fatalf("reply via %s = %q, error = %v", target, got, err)
		}
	}
	checkReply(firstTarget, "primary")
	now := time.Now()
	pool.recordTraffic(primary, trafficStats{downloadBytes: 128 << 10, downloadTime: time.Second})
	pool.recordTraffic(backup, trafficStats{downloadBytes: 64 << 10, downloadTime: time.Second})
	pool.evaluateSpeeds(now)
	if got := pool.snapshot()[0]; got != primary {
		t.Fatalf("initial top route = %v", got)
	}

	pool.recordTraffic(primary, trafficStats{downloadBytes: 64 << 10, downloadTime: 2 * time.Second})
	if got := pool.snapshot()[0]; got != primary {
		t.Fatal("ranking changed before the next evaluation")
	}
	pool.evaluateSpeeds(now.Add(speedCheckInterval))
	checkReply(otherTarget, "backup")
	for _, done := range []<-chan error{primaryDone, backupDone} {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

func connectLocalSocks(t *testing.T, pool *proxyPool, target string) net.Conn {
	t.Helper()
	client, relay := net.Pipe()
	t.Cleanup(func() { client.Close() })
	go serveClient(t.Context(), relay, pool)
	client.SetDeadline(time.Now().Add(10 * time.Second))
	if err := socksConnect(client, target); err != nil {
		t.Fatal(err)
	}
	return client
}

func TestNoFirstResponseTimesOut(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	tunnel := &streamTunnel{Conn: client, timeout: 25 * time.Millisecond}
	go io.Copy(io.Discard, server)
	if _, err := tunnel.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	if _, err := tunnel.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("expected read timeout, got %v", err)
	}
}

func TestSelectFastestTelegramCompatibleRoute(t *testing.T) {
	slow := upstream{protocol: "http", address: "1.1.1.1:80"}
	fast := upstream{protocol: "socks5", address: "8.8.8.8:1080"}
	httpsOnly := upstream{protocol: "http", address: "9.9.9.9:80"}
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
