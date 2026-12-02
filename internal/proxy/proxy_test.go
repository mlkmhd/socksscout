package proxy

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func setTestRoutes(pool *proxyPool, routes []upstream) {
	results := make([]measurement, 0, len(routes))
	for _, route := range routes {
		results = append(results, measurement{route: route, webVerified: true})
	}
	pool.set(results)
}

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
	setTestRoutes(pool, routes)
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
	setTestRoutes(pool, routes)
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
	setTestRoutes(pool, []upstream{primary, backup})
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

func TestTelegramMediaReconnectUsesResponsiveUpstream(t *testing.T) {
	const mediaTarget = "149.154.167.151:443"
	const otherTarget = "149.154.167.51:443"
	const hello = "media request"
	const response = "media response"
	serve := func(reply string) (string, <-chan error) {
		return listenOnce(t, func(conn net.Conn) error {
			request, err := readConnect(conn)
			if err != nil {
				return err
			}
			if request != "CONNECT "+mediaTarget+" HTTP/1.1\r\n" {
				return fmt.Errorf("unexpected request: %q", request)
			}
			if _, err := io.WriteString(conn, "HTTP/1.1 200 OK\r\n\r\n"); err != nil {
				return err
			}
			got := make([]byte, len(hello))
			if _, err := io.ReadFull(conn, got); err != nil {
				return err
			}
			if string(got) != hello {
				return fmt.Errorf("unexpected payload: %q", got)
			}
			if reply == "" {
				return nil
			}
			_, err = io.WriteString(conn, reply)
			return err
		})
	}
	brokenAddr, brokenDone := serve("")
	backupAddr, backupDone := serve(response)
	broken := upstream{protocol: "http", address: brokenAddr}
	backup := upstream{protocol: "http", address: backupAddr}
	pool := &proxyPool{}
	setTestRoutes(pool, []upstream{broken, backup})

	first := connectLocalSocks(t, pool, mediaTarget)
	if _, err := io.WriteString(first, hello); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("expected the broken stream to close, got %v", err)
	}
	first.Close()
	// This destination's failure must leave the upstream available to other DCs.
	if got := pool.telegramRoutes(otherTarget)[0]; got != broken {
		t.Fatalf("first route for other DC = %v, want %v", got, broken)
	}
	if got := pool.telegramRoutes(mediaTarget)[0]; got != backup {
		t.Fatalf("first route for media DC = %v, want %v", got, backup)
	}
	second := connectLocalSocks(t, pool, mediaTarget)
	defer second.Close()
	if _, err := io.WriteString(second, hello); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len(response))
	if _, err := io.ReadFull(second, got); err != nil || string(got) != response {
		t.Fatalf("media reply = %q, error = %v", got, err)
	}
	// Let the first route's cooldown expire so the next check tests the preference for a known reply.
	pool.mu.Lock()
	pool.metrics[broken].targets[mediaTarget] = targetResult{checkedAt: time.Now().Add(-routeCooldown)}
	pool.mu.Unlock()
	pool.recordTraffic(broken, trafficStats{downloadBytes: 128 << 10, downloadTime: time.Second})
	pool.evaluateSpeeds(time.Now())
	if got := pool.snapshot()[0]; got != broken {
		t.Fatalf("first route in global speed ranking = %v, want %v", got, broken)
	}
	if got := pool.telegramRoutes(mediaTarget)[0]; got != backup {
		t.Fatalf("first route for media DC after reranking = %v, want %v", got, backup)
	}
	for _, done := range []<-chan error{brokenDone, backupDone} {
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

func TestWebProbeRequiresCompleteDownload(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		size   int
		ok     bool
	}{
		{"complete", http.StatusOK, webProbeBytes, true},
		{"truncated", http.StatusOK, webProbeBytes / 2, false},
		{"oversized", http.StatusOK, webProbeBytes + 1, false},
		{"forbidden", http.StatusForbidden, webProbeBytes, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Length", fmt.Sprint(max(tc.size, webProbeBytes)))
				w.WriteHeader(tc.status)
				w.Write(bytes.Repeat([]byte("x"), tc.size))
			}))
			defer server.Close()
			if err := verifyWebDownload(t.Context(), server.Client(), downloadProbe{server.URL, webProbeBytes}); (err == nil) != tc.ok {
				t.Fatalf("download probe returned %v", err)
			}
		})
	}
}

func TestWebProbeMeasuresBothDownloads(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/forbidden" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Write([]byte("complete"))
	}))
	defer server.Close()
	got := probeWeb(t.Context(), upstream{protocol: "direct"}, []downloadProbe{
		{server.URL, 8}, {server.URL + "/forbidden", 8},
	})
	if got.attempts != 2 || got.completed != 1 || got.bytes != 8 || got.elapsed <= 0 {
		t.Fatalf("probe stats = %+v", got)
	}
}

func TestHealthCheckUpdatesMetricsForWebRanking(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/forbidden" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Write([]byte("complete"))
	}))
	defer server.Close()
	pool := &proxyPool{}
	route := upstream{protocol: "direct"}
	pool.set([]measurement{{route: route, webVerified: true, web: webProbeSample{
		checkedAt: time.Now().Add(-time.Minute),
		stats:     webProbeStats{attempts: 2, completed: 2, bytes: 16, elapsed: time.Second},
	}}})
	config := probeConfig{url: server.URL, status: http.StatusOK, webProbes: []downloadProbe{
		{server.URL, 8}, {server.URL + "/forbidden", 8},
	}}
	config.checkPool(t.Context(), pool)
	got := pool.evaluateSpeeds(time.Now())[0].webProbes
	if got.attempts != 4 || got.completed != 3 || got.bytes != 24 || got.elapsed <= time.Second {
		t.Fatalf("updated web measurement = %+v", got)
	}
}

func TestWebRoutingSkipsUnverifiedAndStalledRoutes(t *testing.T) {
	const target = "example.com:443"
	first := upstream{protocol: "http", address: "first.example:8080"}
	backup := upstream{protocol: "http", address: "backup.example:8080"}
	partial := upstream{protocol: "http", address: "partial.example:8080"}
	pool := &proxyPool{}
	pool.set([]measurement{{route: partial}, {route: first, webVerified: true}, {route: backup, webVerified: true}})
	if got := pool.clientRoutes(target); !slices.Equal(got, []upstream{first, backup}) {
		t.Fatalf("eligible web routes = %v", got)
	}
	client, server := net.Pipe()
	defer server.Close()
	stalled := make(chan struct{})
	tunnel := &streamTunnel{Conn: client, timeout: 100 * time.Millisecond, onWebFailure: func() {
		pool.recordTargetResult(first, target, false)
		close(stalled)
	}}
	defer tunnel.Close()
	peer := make(chan error, 1)
	go func() {
		var request [1]byte
		if _, err := io.ReadFull(server, request[:]); err != nil {
			peer <- err
			return
		}
		if _, err := server.Write([]byte("a")); err != nil {
			peer <- err
			return
		}
		if _, err := io.ReadFull(server, request[:]); err != nil {
			peer <- err
			return
		}
		select {
		case <-stalled:
			_, err := server.Write([]byte("b"))
			peer <- err
		case <-t.Context().Done():
			peer <- t.Context().Err()
		}
	}()
	for _, want := range []byte("ab") {
		if _, err := tunnel.Write([]byte("q")); err != nil {
			t.Fatal(err)
		}
		var response [1]byte
		if _, err := io.ReadFull(tunnel, response[:]); err != nil || response[0] != want {
			t.Fatalf("reply = %q, error = %v", response, err)
		}
	}
	if err := <-peer; err != nil {
		t.Fatal(err)
	}
	for range routeTrialEvery {
		if got := pool.clientRoutes(target); !slices.Equal(got, []upstream{backup, first}) {
			t.Fatalf("routes for stalled destination = %v", got)
		}
	}
	if got := pool.clientRoutes("another.example:443"); !slices.Equal(got, []upstream{first, backup}) {
		t.Fatalf("routes for another destination = %v", got)
	}
	pool.set([]measurement{{route: first, webVerified: true}, {route: partial}})
	if got := pool.clientRoutes(target); !slices.Equal(got, []upstream{partial, first}) {
		t.Fatalf("expected a best-effort route after the only verified route stalled, got %v", got)
	}
	pool.set([]measurement{{route: partial}})
	if got := pool.clientRoutes(target); !slices.Equal(got, []upstream{partial}) || pool.webRouteCount() != 0 {
		t.Fatalf("expected a best-effort route while no web route is verified, got %v", got)
	}
}

func TestWebTunnelTimesOutOnlyWhileTLSRecordIsIncomplete(t *testing.T) {
	const timeout = 40 * time.Millisecond
	for _, tc := range []struct {
		name   string
		finish bool
	}{
		{"truncated record", false},
		{"idle between records", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, server := net.Pipe()
			defer server.Close()
			server.SetDeadline(time.Now().Add(2 * time.Second))
			failed := false
			tunnel := &streamTunnel{Conn: client, timeout: timeout, trackTLS: true, onWebFailure: func() {
				failed = true
			}}
			defer tunnel.Close()
			peerDone := make(chan error, 1)
			go func() {
				prefix := []byte{23, 3, 3, 0, 3, 'a'}
				if _, err := server.Write(prefix[:3]); err != nil {
					peerDone <- err
					return
				}
				if _, err := server.Write(prefix[3:]); err != nil || !tc.finish {
					peerDone <- err
					return
				}
				if _, err := server.Write([]byte("bc")); err != nil {
					peerDone <- err
					return
				}
				time.Sleep(2 * timeout)
				_, err := server.Write([]byte{23, 3, 3, 0, 1, 'd'})
				peerDone <- err
			}()
			if _, err := io.ReadFull(tunnel, make([]byte, 6)); err != nil {
				t.Fatal(err)
			}
			if tc.finish {
				got := make([]byte, 8)
				if _, err := io.ReadFull(tunnel, got); err != nil || !bytes.Equal(got, []byte{'b', 'c', 23, 3, 3, 0, 1, 'd'}) || failed {
					t.Fatalf("idle TLS stream resumed with %v, error %v, failure reported %t", got, err, failed)
				}
			} else if _, err := tunnel.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) || !failed {
				t.Fatalf("incomplete TLS record returned %v, failure reported %t", err, failed)
			}
			if err := <-peerDone; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSelectFastestTelegramCompatibleRoute(t *testing.T) {
	slow := upstream{protocol: "http", address: "1.1.1.1:80"}
	fast := upstream{protocol: "socks5", address: "8.8.8.8:1080"}
	httpsOnly := upstream{protocol: "http", address: "9.9.9.9:80"}
	pool := &proxyPool{}
	selectFastest(pool, []measurement{
		{route: slow, latency: 300 * time.Millisecond, telegram: true},
		{route: httpsOnly, latency: 10 * time.Millisecond},
		{route: fast, latency: 200 * time.Millisecond, telegram: true},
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
