package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	poolSize       = 5
	probeURL       = "https://www.cloudflare.com/cdn-cgi/trace"
	maxFeedSize    = 512 << 10
	probeBatchSize = 24
	maxPerFeed     = 96
)

// A built-in Telegram Desktop production data center.
const telegramDC = "149.154.167.51:443"

var feedBases = []string{
	"https://raw.githubusercontent.com/Dahono-com/free-proxy-list/main/proxies/",
	"https://cdn.jsdelivr.net/gh/Dahono-com/free-proxy-list@main/proxies/",
}

func parseFeed(r io.Reader, protocol string) ([]upstream, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 512), 512)
	seen := make(map[netip.AddrPort]bool)
	var routes []upstream
	for scanner.Scan() {
		line := strings.TrimPrefix(strings.TrimSpace(scanner.Text()), protocol+"://")
		addr, err := netip.ParseAddrPort(line)
		if err != nil || addr.Port() == 0 || !publicIP(addr.Addr()) || seen[addr] {
			continue
		}
		seen[addr] = true
		routes = append(routes, upstream{protocol: protocol, address: addr.String()})
	}
	return routes, scanner.Err()
}

func download(ctx context.Context, client *http.Client, protocol string) ([]upstream, error) {
	for _, base := range feedBases {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+protocol+".txt", nil)
		if err != nil {
			return nil, err
		}
		response, err := client.Do(request)
		if err != nil {
			continue
		}
		body := &io.LimitedReader{R: response.Body, N: maxFeedSize + 1}
		routes, parseErr := parseFeed(body, protocol)
		response.Body.Close()
		if response.StatusCode == http.StatusOK && parseErr == nil && body.N > 0 && len(routes) > 0 {
			return routes, nil
		}
	}
	return nil, fmt.Errorf("%s list unavailable", protocol)
}

func sample(routes []upstream) []upstream {
	if len(routes) <= maxPerFeed {
		return routes
	}
	const top = 36
	result := append([]upstream(nil), routes[:top]...)
	remaining := append([]upstream(nil), routes[top:]...)
	mathrand.Shuffle(len(remaining), func(i, j int) { remaining[i], remaining[j] = remaining[j], remaining[i] })
	return append(result, remaining[:maxPerFeed-top]...)
}

type discovery struct {
	feeds map[string][]upstream
}

func (d *discovery) fetch(ctx context.Context, pool *proxyPool) []upstream {
	for _, protocol := range []string{"socks5", "http"} {
		// Both mirror URLs are verified using the system CA bundle, including via an upstream.
		transport := &http.Transport{DisableKeepAlives: true}
		routes, err := download(ctx, &http.Client{Transport: transport, Timeout: 5 * time.Second, CheckRedirect: noRedirect}, protocol)
		if err != nil && len(pool.snapshot()) > 0 {
			transport = &http.Transport{DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
				conn, _, err := pool.connect(ctx, addr)
				return conn, err
			}, DisableKeepAlives: true}
			routes, err = download(ctx, &http.Client{Transport: transport, Timeout: 6 * time.Second, CheckRedirect: noRedirect}, protocol)
		}
		if err != nil {
			log.Printf("%v; cached candidates=%d", err, len(d.feeds[protocol]))
			continue
		}
		d.feeds[protocol] = routes
		log.Printf("downloaded %d %s candidates", len(routes), protocol)
	}
	return d.candidates()
}

func (d *discovery) candidates() []upstream {
	socks, httpRoutes := sample(d.feeds["socks5"]), sample(d.feeds["http"])
	var candidates []upstream
	for i := 0; i < max(len(socks), len(httpRoutes)); i++ {
		if i < len(socks) {
			candidates = append(candidates, socks[i])
		}
		if i < len(httpRoutes) {
			candidates = append(candidates, httpRoutes[i])
		}
	}
	return candidates
}

type measurement struct {
	route    upstream
	latency  time.Duration
	telegram bool
}

type probeConfig struct {
	url      string
	target   string
	status   int
	contains string
	telegram bool
	direct   bool
}

func loadProbeConfig() (probeConfig, error) {
	raw := os.Getenv("PROBE_URL")
	if raw == "" {
		return probeConfig{url: probeURL, status: http.StatusOK, contains: "\ncolo=", telegram: true}, nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || !publicHost(parsed.Hostname()) {
		return probeConfig{}, fmt.Errorf("PROBE_URL must be an HTTPS URL to a public host without credentials, query, or fragment")
	}
	port := parsed.Port()
	if port == "" {
		port = "443"
	}
	if portNumber, err := strconv.ParseUint(port, 10, 16); err != nil || portNumber == 0 {
		return probeConfig{}, fmt.Errorf("invalid port in PROBE_URL")
	}
	status := http.StatusOK
	if rawStatus := os.Getenv("PROBE_STATUS"); rawStatus != "" {
		status, err = strconv.Atoi(rawStatus)
		if err != nil || status < 200 || status > 599 {
			return probeConfig{}, fmt.Errorf("invalid PROBE_STATUS")
		}
	}
	return probeConfig{
		url: raw, target: net.JoinHostPort(strings.ToLower(parsed.Hostname()), port), status: status,
		contains: os.Getenv("PROBE_BODY_CONTAINS"), direct: os.Getenv("PROBE_DIRECT_FIRST") == "true",
	}, nil
}

func (config probeConfig) probe(ctx context.Context, route upstream) (measurement, bool) {
	result := measurement{route: route}
	start := time.Now()
	if err := config.verify(ctx, route); err != nil {
		return result, false
	}
	result.latency = time.Since(start)
	if config.telegram {
		result.telegram = probeTelegram(ctx, route)
	}
	return result, true
}

func (config probeConfig) verify(ctx context.Context, route upstream) error {
	transport := &http.Transport{
		DialContext:       func(ctx context.Context, _, addr string) (net.Conn, error) { return route.connect(ctx, addr) },
		DisableKeepAlives: true,
	}
	client := &http.Client{Transport: transport, Timeout: 5 * time.Second, CheckRedirect: noRedirect}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, config.url, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != config.status {
		return fmt.Errorf("unexpected probe HTTP status %d", response.StatusCode)
	}
	if config.contains == "" {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 8192))
	if err != nil {
		return err
	}
	if !strings.Contains(string(body), config.contains) {
		return fmt.Errorf("unexpected probe response")
	}
	return nil
}

// Check the first MTProto handshake response without using account credentials.
// https://core.telegram.org/mtproto/auth_key
func probeTelegram(ctx context.Context, route upstream) bool {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := route.connect(ctx, telegramDC)
	if err != nil {
		return false
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline)

	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return false
	}
	now := time.Now()
	fraction := (uint64(now.Nanosecond()) << 32) / 1e9
	msgID := (uint64(now.Unix())<<32 | fraction) &^ 3
	// Abridged transport preface and length, followed by the unencrypted req_pq_multi.
	packet := binary.LittleEndian.AppendUint64([]byte{0xef, 10}, 0)
	packet = binary.LittleEndian.AppendUint64(packet, msgID)
	packet = binary.LittleEndian.AppendUint32(packet, 20)
	packet = binary.LittleEndian.AppendUint32(packet, 0xbe7e8ef1)
	if _, err := conn.Write(append(packet, nonce[:]...)); err != nil {
		return false
	}
	var header [4]byte
	if _, err := io.ReadFull(conn, header[:1]); err != nil {
		return false
	}
	words := int(header[0])
	if words == 127 {
		if _, err := io.ReadFull(conn, header[:3]); err != nil {
			return false
		}
		words = int(binary.LittleEndian.Uint32(header[:]))
	}
	if words < 10 || words > 1024 {
		return false
	}
	response := make([]byte, words*4)
	_, err = io.ReadFull(conn, response)
	return err == nil && binary.LittleEndian.Uint64(response[:8]) == 0 &&
		binary.LittleEndian.Uint32(response[20:24]) == 0x05162463 && bytes.Equal(response[24:40], nonce[:])
}

func (config probeConfig) probeBatch(ctx context.Context, candidates []upstream) []measurement {
	var wait sync.WaitGroup
	verified := make(chan measurement, len(candidates))
	for _, route := range candidates {
		wait.Go(func() {
			if result, ok := config.probe(ctx, route); ok {
				verified <- result
			}
		})
	}
	wait.Wait()
	close(verified)
	var results []measurement
	for result := range verified {
		results = append(results, result)
	}
	return results
}

func selectFastest(pool *proxyPool, good []measurement) {
	slices.SortFunc(good, func(a, b measurement) int {
		if (a.route.protocol == "direct") != (b.route.protocol == "direct") {
			if a.route.protocol == "direct" {
				return -1
			}
			return 1
		}
		if a.telegram != b.telegram {
			if a.telegram {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.latency, b.latency)
	})
	routes := make([]upstream, 0, len(good))
	for _, result := range good {
		routes = append(routes, result.route)
	}
	pool.set(routes)
	active := pool.snapshot()
	if len(active) == 0 {
		log.Print("no verified upstream; a recovery scan will retry")
		return
	}
	for _, best := range good {
		if best.route == active[0] {
			log.Printf("selected %s %s: verified HTTPS latency=%s telegram MTProto=%t; available=%d",
				best.route.protocol, best.route.address, best.latency.Round(time.Millisecond), best.telegram, len(active))
			return
		}
	}
}

func (config probeConfig) refreshPool(ctx context.Context, pool *proxyPool, candidates []upstream) {
	var good []measurement
	seen := make(map[upstream]bool)
	var queue []upstream
	current := pool.snapshot()
	if config.direct {
		current = append([]upstream{{protocol: "direct"}}, current...)
	}
	for _, route := range append(current, candidates...) {
		if !seen[route] {
			seen[route] = true
			queue = append(queue, route)
		}
	}
	for batch := range slices.Chunk(queue, probeBatchSize) {
		if ctx.Err() != nil {
			return
		}
		results := config.probeBatch(ctx, batch)
		good = append(good, results...)
		if len(results) > 0 && len(pool.snapshot()) == 0 {
			// Start serving while the rest of the candidates are being measured.
			selectFastest(pool, append([]measurement(nil), good...))
		}
	}
	if ctx.Err() == nil {
		log.Printf("scan finished: %d candidates checked, %d verified", len(queue), len(good))
		selectFastest(pool, good)
	}
}

func (config probeConfig) checkPool(ctx context.Context, pool *proxyPool) {
	routes := pool.snapshot()
	if len(routes) == 0 {
		return
	}
	verified := make(map[upstream]bool)
	for _, result := range config.probeBatch(ctx, routes) {
		verified[result.route] = true
	}
	if ctx.Err() != nil {
		return
	}
	for _, route := range routes {
		if !verified[route] {
			pool.fail(route, fmt.Errorf("HTTPS health check failed"))
		}
	}
}

func (config probeConfig) runDiscovery(ctx context.Context, pool *proxyPool, interval time.Duration) {
	discovery := discovery{feeds: make(map[string][]upstream)}
	scan := func() { config.refreshPool(ctx, pool, discovery.fetch(ctx, pool)) }
	scan()
	lastScan := time.Now()
	listTicker := time.NewTicker(interval)
	defer listTicker.Stop()
	healthTicker := time.NewTicker(time.Minute)
	defer healthTicker.Stop()
	recover := func() {
		if len(pool.snapshot()) >= 2 || time.Since(lastScan) < 30*time.Second {
			return
		}
		candidates := discovery.candidates()
		if len(candidates) == 0 {
			candidates = discovery.fetch(ctx, pool)
		}
		config.refreshPool(ctx, pool, candidates)
		lastScan = time.Now()
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-listTicker.C:
			scan()
			lastScan = time.Now()
		case <-healthTicker.C:
			config.checkPool(ctx, pool)
			recover()
		case <-pool.retry:
			recover()
		}
	}
}
