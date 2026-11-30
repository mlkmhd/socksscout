package main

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
)

const (
	routeLatencyTarget = 3 * time.Second
	routeCooldown      = time.Minute
	fastRouteLifetime  = 5 * time.Minute
	maxKnownTargets    = 1024
)

type routeStatus uint8

const (
	routeFast routeStatus = iota
	routeUntested
	routeSlow
	routeFailed
)

type routeObservation struct {
	status  routeStatus
	latency time.Duration
	until   time.Time
}

func (o routeObservation) statusAt(now time.Time) routeStatus {
	if !now.Before(o.until) {
		return routeUntested
	}
	return o.status
}

type targetHistory struct {
	routes  map[upstream]routeObservation
	updated time.Time
}

type proxyPool struct {
	mu          sync.RWMutex
	routes      []upstream
	unavailable map[upstream]time.Time
	targets     map[string]*targetHistory
	retry       chan struct{}
}

func (p *proxyPool) snapshot() []upstream {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Clone(p.routes)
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
	p.routes = nil
	for _, route := range routes {
		if p.unavailable[route].IsZero() && len(p.routes) < poolSize {
			p.routes = append(p.routes, route)
		}
	}
	for target, history := range p.targets {
		for route, observation := range history.routes {
			if observation.statusAt(now) == routeUntested || !slices.Contains(p.routes, route) {
				delete(history.routes, route)
			}
		}
		if len(history.routes) == 0 {
			delete(p.targets, target)
		}
	}
}

func (p *proxyPool) fail(route upstream, err error) {
	p.mu.Lock()
	if i := slices.Index(p.routes, route); i >= 0 {
		p.routes = slices.Delete(p.routes, i, i+1)
		if p.unavailable == nil {
			p.unavailable = make(map[upstream]time.Time)
		}
		p.unavailable[route] = time.Now().Add(routeCooldown)
		log.Printf("upstream %s %s failed: %v; %d routes left", route.protocol, route.address, err, len(p.routes))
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

func targetKey(target string) string {
	host, port, _ := net.SplitHostPort(target)
	return net.JoinHostPort(strings.ToLower(strings.TrimSuffix(host, ".")), port)
}

func (p *proxyPool) routesFor(target string) []upstream {
	p.mu.RLock()
	defer p.mu.RUnlock()
	routes := slices.Clone(p.routes)
	if history := p.targets[target]; history != nil {
		now := time.Now()
		slices.SortStableFunc(routes, func(a, b upstream) int {
			first, second := history.routes[a], history.routes[b]
			status := first.statusAt(now)
			if order := cmp.Compare(status, second.statusAt(now)); order != 0 {
				return order
			}
			if status == routeFast || status == routeSlow {
				return cmp.Compare(first.latency, second.latency)
			}
			return 0
		})
	}
	return routes
}

func (p *proxyPool) observe(target string, route upstream, latency time.Duration, err error) {
	status, lifetime := routeFast, fastRouteLifetime
	if err != nil {
		status, lifetime = routeFailed, routeCooldown
	} else if latency >= routeLatencyTarget {
		status, lifetime = routeSlow, routeCooldown
	}
	p.mu.Lock()
	if !slices.Contains(p.routes, route) {
		p.mu.Unlock()
		return
	}
	now := time.Now()
	history := p.targets[target]
	if history == nil {
		if p.targets == nil {
			p.targets = make(map[string]*targetHistory)
		}
		if len(p.targets) >= maxKnownTargets {
			var oldest string
			var oldestTime time.Time
			for key, entry := range p.targets {
				if oldestTime.IsZero() || entry.updated.Before(oldestTime) {
					oldest, oldestTime = key, entry.updated
				}
			}
			delete(p.targets, oldest)
		}
		history = &targetHistory{routes: make(map[upstream]routeObservation)}
		p.targets[target] = history
	}
	previous := history.routes[route].statusAt(now)
	history.routes[route] = routeObservation{status, latency, now.Add(lifetime)}
	history.updated = now
	p.mu.Unlock()
	if previous == status || status == routeFast {
		return
	}
	if err != nil {
		log.Printf("upstream %s %s failed for %s: %v", route.protocol, route.address, target, err)
	} else {
		log.Printf("upstream %s %s slow for %s: initial latency=%s (target <%s)", route.protocol, route.address, target, latency.Round(time.Millisecond), routeLatencyTarget)
	}
	p.rescan()
}

func (p *proxyPool) connect(ctx context.Context, target string) (net.Conn, error) {
	key := targetKey(target)
	for _, route := range p.routesFor(key) {
		if ctx.Err() != nil {
			break
		}
		start := time.Now()
		conn, err := route.connect(ctx, target)
		if err == nil {
			ready := time.Now()
			latency := ready.Sub(start)
			observe := func(latency time.Duration, err error) { p.observe(key, route, latency, err) }
			if latency >= routeLatencyTarget {
				observe(latency, nil)
			}
			return &observedTunnel{
				Conn: conn, ready: ready, setupTime: latency,
				timeout: streamTimeout, observe: observe,
			}, nil
		}
		if ctx.Err() == nil {
			if errors.Is(err, errUpstreamDial) {
				p.fail(route, err)
			} else {
				p.observe(key, route, 0, err)
			}
		}
	}
	p.rescan()
	return nil, errors.New("no upstream accepted the connection")
}
