package proxy

import (
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const listenerAddr = ":1080"

func pipe(client, remote net.Conn) {
	done := make(chan struct{})
	copyStream := func(dst, src net.Conn) {
		if _, err := io.Copy(dst, src); err != nil {
			client.Close()
			remote.Close()
			return
		}
		if half, ok := dst.(interface{ CloseWrite() error }); ok {
			half.CloseWrite()
		}
	}
	go func() {
		defer close(done)
		copyStream(remote, client)
	}()
	copyStream(client, remote)
	<-done
}

// Run starts the configured local proxy or performs its HTTP health check.
func Run() {
	probe, err := loadProbeConfig()
	if err != nil {
		log.Fatal(err)
	}
	httpProxy, err := loadHTTPProxyConfig(probe)
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) > 1 {
		if len(os.Args) != 2 || os.Args[1] != "check" || httpProxy.listen == "" {
			log.Fatal("usage: local-proxy [check] (check requires HTTP mode)")
		}
		if err = probe.verify(context.Background(), upstream{protocol: "http", address: httpProxy.checkAddr}); err != nil {
			log.Fatal(err)
		}
		return
	}
	refresh := time.Hour
	if raw := os.Getenv("REFRESH_INTERVAL"); raw != "" {
		value, err := time.ParseDuration(raw)
		if err != nil || value < 5*time.Minute {
			log.Fatal("REFRESH_INTERVAL must be at least 5m")
		}
		refresh = value
	}
	disableXray := false
	if raw := os.Getenv("DISABLE_XRAY_UPSTREAMS"); raw != "" {
		disableXray, err = strconv.ParseBool(raw)
		if err != nil {
			log.Fatal("DISABLE_XRAY_UPSTREAMS must be true or false")
		}
	}
	metricsPath := os.Getenv("UPSTREAM_METRICS_FILE")
	if metricsPath == "" {
		metricsPath = "data/upstream-metrics.csv"
	}
	if err := os.MkdirAll(filepath.Dir(metricsPath), 0755); err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	address, serve, protocol := listenerAddr, serveClient, "SOCKS5"
	if httpProxy.listen != "" {
		address, serve, protocol = httpProxy.listen, httpProxy.serve, "HTTP proxy"
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	go func() { <-ctx.Done(); listener.Close() }()
	pool := &proxyPool{retry: make(chan struct{}, 1)}
	metricsDone := make(chan struct{})
	go func() {
		defer close(metricsDone)
		pool.runSpeedChecks(ctx, metricsPath)
	}()
	go probe.runDiscovery(ctx, pool, refresh, disableXray)
	limit := make(chan struct{}, 128)
	log.Printf("%s listening on %s, listing refresh every %s, upstream speed ranking every %s",
		protocol, address, refresh, speedCheckInterval)
	for {
		client, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				<-metricsDone
				return
			}
			log.Fatal(err)
		}
		select {
		case limit <- struct{}{}:
			go func() {
				defer func() { <-limit }()
				serve(ctx, client, pool)
			}()
		default:
			client.Close()
		}
	}
}

// Refuse redirects so probes and feeds stay on the configured public endpoints.
func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
