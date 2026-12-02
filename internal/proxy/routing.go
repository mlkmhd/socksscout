package proxy

import (
	"cmp"
	"context"
	"errors"
	"log"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mlkmhd/socksscout/internal/v2ray"
)

const (
	routeCooldown      = time.Minute
	routeTrialEvery    = 10
	clientSetupTimeout = (poolSize + 1) * tunnelTimeout
	maxRouteTargets    = 128
)

type routeMetrics struct {
	priority    int
	lastUsed    time.Time
	window      trafficStats
	measured    trafficStats
	measuredAt  time.Time
	webVerified bool
	webHistory  [webProbeHistorySize]webProbeSample
	targets     map[string]targetResult
}

type proxyPool struct {
	mu          sync.RWMutex
	routes      []upstream
	metrics     map[upstream]*routeMetrics
	unavailable map[upstream]time.Time
	retry       chan struct{}
	clientCount int
}

func (p *proxyPool) snapshot() []upstream {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Clone(p.routes[:min(len(p.routes), poolSize)])
}

func (p *proxyPool) set(routes []measurement) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now()
	for route, until := range p.unavailable {
		if !now.Before(until) {
			delete(p.unavailable, route)
		}
	}
	metrics := make(map[upstream]*routeMetrics, len(routes))
	p.routes = p.routes[:0]
	for priority, result := range routes {
		route := result.route
		if !p.unavailable[route].IsZero() || metrics[route] != nil {
			continue
		}
		state := p.metrics[route]
		if state == nil {
			state = &routeMetrics{}
		}
		state.priority = priority
		state.updateWeb(result)
		metrics[route] = state
		p.routes = append(p.routes, route)
	}
	p.metrics = metrics
	p.rank(now)
}

// The caller holds p.mu. Discovery order breaks ties and seeds unmeasured routes.
func (p *proxyPool) rank(now time.Time) {
	slices.SortFunc(p.routes, func(a, b upstream) int {
		if a.protocol != b.protocol {
			switch {
			case a.protocol == "direct":
				return -1
			case b.protocol == "direct":
				return 1
			}
		}
		left, right := p.metrics[a], p.metrics[b]
		if left.webVerified != right.webVerified {
			if left.webVerified {
				return -1
			}
			return 1
		}
		leftHasProbes, rightHasProbes := !left.webHistory[0].checkedAt.IsZero(), !right.webHistory[0].checkedAt.IsZero()
		if left.webVerified && leftHasProbes != rightHasProbes {
			if leftHasProbes {
				return -1
			}
			return 1
		}
		if left.webVerified && leftHasProbes {
			a, b := left.recentWebStats(now), right.recentWebStats(now)
			if bySuccess := cmp.Compare(b.successRate(), a.successRate()); bySuccess != 0 {
				return bySuccess
			}
			if bySpeed := cmp.Compare(b.downloadRate(), a.downloadRate()); bySpeed != 0 {
				return bySpeed
			}
			return cmp.Compare(left.priority, right.priority)
		}
		if byRate := cmp.Compare(right.measured.downloadRate(), left.measured.downloadRate()); byRate != 0 {
			return byRate
		}
		return cmp.Compare(left.priority, right.priority)
	})
}

func (p *proxyPool) fail(route upstream, err error) {
	p.mu.Lock()
	if i := slices.Index(p.routes, route); i >= 0 {
		p.routes = slices.Delete(p.routes, i, i+1)
		delete(p.metrics, route)
		if p.unavailable == nil {
			p.unavailable = make(map[upstream]time.Time)
		}
		p.unavailable[route] = time.Now().Add(routeCooldown)
		log.Printf("upstream %s failed: %v; %d active routes left", route.routeID(), err, min(len(p.routes), poolSize))
	}
	p.mu.Unlock()
	p.rescan()
}

func (p *proxyPool) rescan() {
	select {
	case p.retry <- struct{}{}:
	default:
	}
}

// Use a fingerprint to distinguish subscription profiles sharing one endpoint.
func (u upstream) routeID() string {
	id := u.protocol + "://" + u.address
	if u.protocol == "direct" {
		return "direct"
	}
	if u.profile != (v2ray.Profile{}) {
		id += "#" + u.profile.Fingerprint()
	}
	return id
}

func webTarget(target string) bool {
	_, port, _ := net.SplitHostPort(target)
	return port == "443" || port == "80"
}

func targetKey(target string) string {
	host, port, _ := net.SplitHostPort(target)
	return net.JoinHostPort(strings.ToLower(strings.TrimSuffix(host, ".")), port)
}

func (p *proxyPool) webRouteCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	count := 0
	for _, route := range p.routes {
		if p.metrics[route].webVerified {
			count++
		}
	}
	return count
}

func (p *proxyPool) clientRoutes(target string) []upstream {
	p.mu.Lock()
	defer p.mu.Unlock()
	web := webTarget(target)
	now := time.Now()
	requireWebProbe := web && slices.ContainsFunc(p.routes, func(route upstream) bool {
		state := p.metrics[route]
		return state.webVerified && !state.targets[target].failed(now)
	})
	var preferred, cooling []upstream
	for _, route := range p.routes {
		state := p.metrics[route]
		if requireWebProbe && !state.webVerified {
			continue
		}
		if web && state.targets[target].failed(now) {
			cooling = append(cooling, route)
		} else {
			preferred = append(preferred, route)
		}
	}
	routes := append(slices.Clone(preferred), cooling...)
	routes = routes[:min(len(routes), poolSize)]
	if len(preferred) < 2 || routes[0].protocol == "direct" {
		return routes
	}
	if web && !p.metrics[routes[0]].webHistory[0].checkedAt.IsZero() {
		return routes
	}

	p.clientCount++
	if p.clientCount == routeTrialEvery {
		p.clientCount = 0
		// Let an idle verified route collect real traffic while keeping every active fallback.
		trial := slices.MinFunc(preferred[1:], func(a, b upstream) int {
			return p.metrics[a].lastUsed.Compare(p.metrics[b].lastUsed)
		})
		if i := slices.Index(routes, trial); i >= 0 {
			routes = slices.Delete(routes, i, i+1)
		}
		routes = slices.Insert(routes, 0, trial)
	}
	p.metrics[routes[0]].lastUsed = now
	return routes
}

func (p *proxyPool) connectForClient(ctx context.Context, target string) (net.Conn, error) {
	key := targetKey(target)
	telegram := isTelegramTarget(target)
	var routes []upstream
	if telegram {
		routes = p.telegramRoutes(key)
	} else {
		routes = p.clientRoutes(key)
	}
	conn, route, err := p.connect(ctx, target, routes)
	if err != nil {
		return nil, err
	}
	tunnel := &streamTunnel{Conn: conn, timeout: streamTimeout, report: func(sample trafficStats) {
		p.recordTraffic(route, sample)
	}}
	if telegram {
		tunnel.onFirstResponse = func(responded bool) {
			p.recordTargetResult(route, key, responded)
		}
	} else if webTarget(target) {
		tunnel.onWebFailure = func() { p.recordTargetResult(route, key, false) }
		tunnel.trackTLS = strings.HasSuffix(key, ":443")
	}
	return tunnel, nil
}

func (p *proxyPool) recordTraffic(route upstream, sample trafficStats) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if state := p.metrics[route]; state != nil {
		state.window.add(sample)
		state.lastUsed = time.Now()
	}
}

func (p *proxyPool) connect(ctx context.Context, target string, routes []upstream) (net.Conn, upstream, error) {
	for _, route := range routes {
		if ctx.Err() != nil {
			break
		}
		conn, err := route.connect(ctx, target)
		if err == nil {
			return conn, route, nil
		}
		if ctx.Err() != nil {
			break
		}
		if errors.Is(err, errUpstreamDial) {
			p.fail(route, err)
		} else if isTelegramTarget(target) || webTarget(target) {
			p.recordTargetResult(route, targetKey(target), false)
		}
	}
	p.rescan()
	return nil, upstream{}, errors.New("no upstream accepted the connection")
}

type targetResult struct {
	checkedAt time.Time
	responded bool
}

func (result targetResult) failed(now time.Time) bool {
	return !result.responded && now.Sub(result.checkedAt) < routeCooldown
}

func (p *proxyPool) recordTargetResult(route upstream, target string, responded bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	state := p.metrics[route]
	if state == nil {
		return
	}
	if state.targets == nil {
		state.targets = make(map[string]targetResult)
	}
	if _, exists := state.targets[target]; !exists && len(state.targets) >= maxRouteTargets {
		var oldestTarget string
		var oldest time.Time
		for address, result := range state.targets {
			if oldest.IsZero() || result.checkedAt.Before(oldest) {
				oldestTarget, oldest = address, result.checkedAt
			}
		}
		delete(state.targets, oldestTarget)
	}
	state.targets[target] = targetResult{checkedAt: time.Now(), responded: responded}
}
