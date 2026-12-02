package proxy

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"github.com/mlkmhd/socksscout/internal/endpoint"
	"github.com/mlkmhd/socksscout/internal/v2ray"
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
	poolSize         = 5
	probeURL         = "https://www.cloudflare.com/cdn-cgi/trace"
	webProbeBytes    = 64 << 10
	webProbeTimeout  = 10 * time.Second
	minWebRoutes     = 2
	maxFeedSize      = 512 << 10
	maxV2RayFeedSize = 8 << 20
	probeBatchSize   = 24
	maxPerFeed       = 96
)

// A built-in Telegram Desktop production data center.
const telegramDC = "149.154.167.51:443"

type downloadProbe struct {
	url   string
	bytes int64
}

var webDownloadProbes = []downloadProbe{
	{"https://speed.cloudflare.com/__down?bytes=65536", webProbeBytes},
	{"https://cdn.jsdelivr.net/npm/lodash@4.17.21/lodash.min.js", 73015},
}

type proxyFeed struct {
	protocol              string
	repository            string
	directory             string
	limit                 int64
	sampleSize, sampleTop int
	parse                 func(io.Reader, string) ([]upstream, error)
}

var proxyFeeds = []proxyFeed{
	{"socks5", "Dahono-com/free-proxy-list", "proxies", maxFeedSize, maxPerFeed, 36, parseFeed},
	{"http", "Dahono-com/free-proxy-list", "proxies", maxFeedSize, maxPerFeed, 36, parseFeed},
	{"vless", "barry-far/V2ray-Config", "Splitted-By-Protocol", maxV2RayFeedSize, 12, 4, parseV2RayFeed},
	{"vmess", "barry-far/V2ray-Config", "Splitted-By-Protocol", maxV2RayFeedSize, 12, 4, parseV2RayFeed},
	{"trojan", "barry-far/V2ray-Config", "Splitted-By-Protocol", maxV2RayFeedSize, 12, 4, parseV2RayFeed},
	{"ss", "barry-far/V2ray-Config", "Splitted-By-Protocol", maxV2RayFeedSize, 12, 4, parseV2RayFeed},
}

func parseV2RayFeed(r io.Reader, protocol string) ([]upstream, error) {
	endpoints, err := v2ray.ParseFeed(r, protocol)
	routes := make([]upstream, 0, len(endpoints))
	for _, entry := range endpoints {
		routes = append(routes, upstream{protocol: entry.Protocol, address: entry.Address, profile: entry.Profile})
	}
	return routes, err
}

func parseFeed(r io.Reader, protocol string) ([]upstream, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 512), 512)
	seen := make(map[netip.AddrPort]bool)
	var routes []upstream
	for scanner.Scan() {
		line := strings.TrimPrefix(strings.TrimSpace(scanner.Text()), protocol+"://")
		addr, err := netip.ParseAddrPort(line)
		if err != nil || addr.Port() == 0 || !endpoint.PublicIP(addr.Addr()) || seen[addr] {
			continue
		}
		seen[addr] = true
		routes = append(routes, upstream{protocol: protocol, address: addr.String()})
	}
	return routes, scanner.Err()
}

func (f proxyFeed) download(ctx context.Context, client *http.Client) ([]upstream, error) {
	path := "/" + f.directory + "/" + f.protocol + ".txt"
	for _, endpoint := range []string{
		"https://raw.githubusercontent.com/" + f.repository + "/main" + path,
		"https://cdn.jsdelivr.net/gh/" + f.repository + "@main" + path,
	} {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		response, err := client.Do(request)
		if err != nil {
			continue
		}
		if response.StatusCode != http.StatusOK {
			response.Body.Close()
			continue
		}
		body := &io.LimitedReader{R: response.Body, N: f.limit + 1}
		routes, parseErr := f.parse(body, f.protocol)
		response.Body.Close()
		if parseErr == nil && body.N > 0 && len(routes) > 0 {
			return routes, nil
		}
	}
	return nil, fmt.Errorf("%s list unavailable", f.protocol)
}

func (f proxyFeed) sample(routes []upstream) []upstream {
	if len(routes) <= f.sampleSize {
		return routes
	}
	result := slices.Clone(routes[:f.sampleTop])
	remaining := slices.Clone(routes[f.sampleTop:])
	mathrand.Shuffle(len(remaining), func(i, j int) { remaining[i], remaining[j] = remaining[j], remaining[i] })
	return append(result, remaining[:f.sampleSize-f.sampleTop]...)
}

type discovery struct {
	sources []proxyFeed
	feeds   map[string][]upstream
}

func newDiscovery(disableXray bool) discovery {
	sources := proxyFeeds
	if disableXray {
		sources = slices.DeleteFunc(slices.Clone(sources), func(feed proxyFeed) bool {
			return feed.protocol != "http" && feed.protocol != "socks5"
		})
	}
	return discovery{sources: sources, feeds: make(map[string][]upstream)}
}

func (d *discovery) fetch(ctx context.Context, pool *proxyPool) {
	direct := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second, CheckRedirect: noRedirect}
	fallback := &http.Client{
		Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			conn, _, err := pool.connect(ctx, addr, pool.snapshot())
			return conn, err
		}},
		Timeout: 6 * time.Second, CheckRedirect: noRedirect,
	}
	results := make([][]upstream, len(d.sources))
	var wait sync.WaitGroup
	for i, feed := range d.sources {
		wait.Go(func() {
			routes, err := feed.download(ctx, direct)
			if err != nil && ctx.Err() == nil && len(pool.snapshot()) > 0 {
				routes, _ = feed.download(ctx, fallback)
			}
			results[i] = routes
		})
	}
	wait.Wait()
	for i, feed := range d.sources {
		if len(results[i]) == 0 {
			log.Printf("%s %s list unavailable; cached candidates=%d", feed.repository, feed.protocol, len(d.feeds[feed.protocol]))
			continue
		}
		d.feeds[feed.protocol] = results[i]
		log.Printf("downloaded %d %s candidates from %s", len(results[i]), feed.protocol, feed.repository)
	}
}

func (d *discovery) candidates(findWebRoutes bool) []upstream {
	samples := make([][]upstream, 0, len(d.sources))
	var largest int
	for _, feed := range d.sources {
		// When web routes are scarce, spend more of the same search budget on subscription routes.
		if findWebRoutes {
			switch feed.protocol {
			case "socks5", "http":
				feed.sampleSize = 48
			case "vless", "vmess":
				feed.sampleSize, feed.sampleTop = 48, 12
			case "trojan", "ss":
				feed.sampleSize, feed.sampleTop = 24, 8
			}
		}
		routes := feed.sample(d.feeds[feed.protocol])
		samples = append(samples, routes)
		largest = max(largest, len(routes))
	}
	var candidates []upstream
	for i := 0; i < largest; i++ {
		for _, routes := range samples {
			if i < len(routes) {
				candidates = append(candidates, routes[i])
			}
		}
	}
	return candidates
}

type measurement struct {
	route       upstream
	latency     time.Duration
	telegram    bool
	webVerified bool
	web         webProbeSample
}

type probeConfig struct {
	url       string
	target    string
	status    int
	contains  string
	telegram  bool
	direct    bool
	webProbes []downloadProbe
}

func loadProbeConfig() (probeConfig, error) {
	raw := os.Getenv("PROBE_URL")
	if raw == "" {
		return probeConfig{url: probeURL, status: http.StatusOK, contains: "\ncolo=", telegram: true, webProbes: webDownloadProbes}, nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || !endpoint.PublicHost(parsed.Hostname()) {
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
	if len(config.webProbes) == 0 {
		// A custom probe checks the explicitly configured destination.
		result.webVerified = true
		return result, true
	}
	var wait sync.WaitGroup
	if config.telegram {
		wait.Go(func() { result.telegram = probeTelegram(ctx, route) })
	}
	result.web = webProbeSample{stats: probeWeb(ctx, route, config.webProbes), checkedAt: time.Now()}
	result.webVerified = result.web.stats.completed > 0
	wait.Wait()
	return result, true
}

func probeClient(route upstream, timeout time.Duration) *http.Client {
	transport := &http.Transport{
		DialContext:       func(ctx context.Context, _, addr string) (net.Conn, error) { return route.connect(ctx, addr) },
		DisableKeepAlives: true,
	}
	return &http.Client{Transport: transport, Timeout: timeout, CheckRedirect: noRedirect}
}

func probeWeb(ctx context.Context, route upstream, probes []downloadProbe) webProbeStats {
	results := make(chan webProbeStats, len(probes))
	client := probeClient(route, webProbeTimeout)
	for _, probe := range probes {
		go func() {
			start := time.Now()
			result := webProbeStats{attempts: 1}
			if verifyWebDownload(ctx, client, probe) == nil {
				result.completed = 1
				result.bytes = probe.bytes
				result.elapsed = time.Since(start)
			}
			results <- result
		}()
	}
	var stats webProbeStats
	for range probes {
		stats.add(<-results)
	}
	return stats
}

func verifyWebDownload(ctx context.Context, client *http.Client, probe downloadProbe) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, probe.url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected download probe HTTP status %d", resp.StatusCode)
	}
	size, err := io.Copy(io.Discard, io.LimitReader(resp.Body, probe.bytes+1))
	if err != nil {
		return err
	}
	if size != probe.bytes {
		return fmt.Errorf("download probe received %d bytes, expected %d", size, probe.bytes)
	}
	return nil
}

func (config probeConfig) verify(ctx context.Context, route upstream) error {
	client := probeClient(route, 5*time.Second)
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
		if a.webVerified != b.webVerified {
			if a.webVerified {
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
	pool.set(good)
	active := pool.snapshot()
	if len(active) == 0 {
		log.Print("no verified upstream")
		return
	}
	for _, best := range good {
		if best.route == active[0] {
			var stats webProbeStats
			pool.mu.RLock()
			if state := pool.metrics[best.route]; state != nil {
				stats = state.recentWebStats(time.Now())
			}
			pool.mu.RUnlock()
			log.Printf("selected %s %s: verified HTTPS latency=%s telegram MTProto=%t; available=%d web_verified=%d web_probes=%d/%d web_probe_kib_s=%s",
				best.route.protocol, best.route.address, best.latency.Round(time.Millisecond), best.telegram, len(active), pool.webRouteCount(),
				stats.completed, stats.attempts, formatKiBRate(stats.downloadRate()))
			return
		}
	}
}

func (config probeConfig) refreshPool(ctx context.Context, pool *proxyPool, candidates []upstream) {
	var good []measurement
	seen := make(map[upstream]bool)
	var queue []upstream
	current := pool.discoveryRoutes(true)
	if config.direct {
		current = append([]upstream{{protocol: "direct"}}, current...)
	}
	for _, route := range append(current, candidates...) {
		if !seen[route] {
			seen[route] = true
			queue = append(queue, route)
		}
	}
	webPublished := pool.webRouteCount()
	webFound := 0
	for batch := range slices.Chunk(queue, probeBatchSize) {
		if ctx.Err() != nil {
			return
		}
		results := config.probeBatch(ctx, batch)
		good = append(good, results...)
		for _, result := range results {
			if result.webVerified {
				webFound++
			}
		}
		if webPublished < minWebRoutes && webFound > webPublished || len(results) > 0 && len(pool.snapshot()) == 0 {
			// Start serving while the rest of the candidates are being measured.
			selectFastest(pool, slices.Clone(good))
			webPublished = pool.webRouteCount()
		}
	}
	if ctx.Err() == nil {
		log.Printf("scan finished: %d candidates checked, %d verified", len(queue), len(good))
		selectFastest(pool, good)
	}
}

func (config probeConfig) checkPool(ctx context.Context, pool *proxyPool) {
	routes := pool.discoveryRoutes(false)
	if len(routes) == 0 {
		return
	}
	verified := make(map[upstream]measurement)
	for batch := range slices.Chunk(routes, probeBatchSize) {
		for _, result := range config.probeBatch(ctx, batch) {
			verified[result.route] = result
		}
		if ctx.Err() != nil {
			return
		}
	}
	if ctx.Err() != nil {
		return
	}
	pool.mu.Lock()
	for route, result := range verified {
		if state := pool.metrics[route]; state != nil {
			if state.webVerified != result.webVerified {
				log.Printf("upstream %s web_verified=%t", route.routeID(), result.webVerified)
			}
			state.updateWeb(result)
		}
	}
	pool.rank(time.Now())
	pool.mu.Unlock()
	for _, route := range routes {
		if _, ok := verified[route]; !ok {
			pool.fail(route, fmt.Errorf("HTTPS health check failed"))
		}
	}
}

func (config probeConfig) runDiscovery(ctx context.Context, pool *proxyPool, interval time.Duration, disableXray bool) {
	discovery := newDiscovery(disableXray)
	candidates := func() []upstream {
		return discovery.candidates(!disableXray && len(config.webProbes) > 0 && pool.webRouteCount() < minWebRoutes)
	}
	scan := func() {
		discovery.fetch(ctx, pool)
		config.refreshPool(ctx, pool, candidates())
	}
	listTicker := time.NewTicker(interval)
	defer listTicker.Stop()
	healthTicker := time.NewTicker(time.Minute)
	defer healthTicker.Stop()
	scan()
	lastScan := time.Now()
	recover := func() {
		webRoutes := pool.webRouteCount()
		if time.Since(lastScan) < 30*time.Second || (webRoutes >= minWebRoutes && len(pool.snapshot()) >= poolSize) {
			return
		}
		if webRoutes == 1 && time.Since(lastScan) < 2*time.Minute && len(pool.snapshot()) >= poolSize {
			return
		}
		queue := candidates()
		if len(queue) == 0 && !config.direct {
			return
		}
		config.refreshPool(ctx, pool, queue)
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
