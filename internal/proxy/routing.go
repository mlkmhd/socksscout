package proxy

import (
	"cmp"
	"context"
	"errors"
	"log"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/mlkmhd/socksscout/internal/v2ray"
)

const (
	routeCooldown      = time.Minute
	routeTrialEvery    = 10
	clientSetupTimeout = (poolSize + 1) * tunnelTimeout
)

type routeMetrics struct {
	priority   int
	lastUsed   time.Time
	window     trafficStats
	measured   trafficStats
	measuredAt time.Time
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

func (p *proxyPool) set(routes []upstream) {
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
	for priority, route := range routes {
		if !p.unavailable[route].IsZero() || metrics[route] != nil {
			continue
		}
		state := p.metrics[route]
		if state == nil {
			state = &routeMetrics{}
		}
		state.priority = priority
		metrics[route] = state
		p.routes = append(p.routes, route)
	}
	p.metrics = metrics
	p.rank()
}

// The caller holds p.mu. Discovery order breaks ties and seeds unmeasured routes.
func (p *proxyPool) rank() {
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

func (p *proxyPool) clientRoutes() []upstream {
	p.mu.Lock()
	defer p.mu.Unlock()
	routes := slices.Clone(p.routes[:min(len(p.routes), poolSize)])
	if len(routes) < 2 || routes[0].protocol == "direct" {
		return routes
	}

	p.clientCount++
	if p.clientCount == routeTrialEvery {
		p.clientCount = 0
		// Let an idle verified route collect real traffic while keeping every active fallback.
		trial := slices.MinFunc(p.routes[1:], func(a, b upstream) int {
			return p.metrics[a].lastUsed.Compare(p.metrics[b].lastUsed)
		})
		if i := slices.Index(routes, trial); i >= 0 {
			routes = slices.Delete(routes, i, i+1)
		}
		routes = slices.Insert(routes, 0, trial)
	}
	p.metrics[routes[0]].lastUsed = time.Now()
	return routes
}

func (p *proxyPool) connectForClient(ctx context.Context, target string) (net.Conn, error) {
	conn, route, err := p.connect(ctx, target, p.clientRoutes())
	if err != nil {
		return nil, err
	}
	return &streamTunnel{Conn: conn, timeout: streamTimeout, report: func(sample trafficStats) {
		p.recordTraffic(route, sample)
	}}, nil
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
		if ctx.Err() == nil && errors.Is(err, errUpstreamDial) {
			p.fail(route, err)
		}
	}
	p.rescan()
	return nil, upstream{}, errors.New("no upstream accepted the connection")
}
