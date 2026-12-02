package proxy

import (
	"cmp"
	"net/netip"
	"slices"
	"time"
)

const telegramRouteLifetime = time.Hour

// https://core.telegram.org/resources/cidr.txt and the Telegram Desktop built-in DC 2 fallback.
var telegramNetworks = []netip.Prefix{
	netip.MustParsePrefix("91.108.56.0/22"),
	netip.MustParsePrefix("91.108.4.0/22"),
	netip.MustParsePrefix("91.108.8.0/22"),
	netip.MustParsePrefix("91.108.16.0/22"),
	netip.MustParsePrefix("91.108.12.0/22"),
	netip.MustParsePrefix("149.154.160.0/20"),
	netip.MustParsePrefix("91.105.192.0/23"),
	netip.MustParsePrefix("91.108.20.0/22"),
	netip.MustParsePrefix("185.76.151.0/24"),
	netip.MustParsePrefix("2001:b28:f23d::/48"),
	netip.MustParsePrefix("2001:b28:f23f::/48"),
	netip.MustParsePrefix("2001:67c:4e8::/48"),
	netip.MustParsePrefix("2001:b28:f23c::/48"),
	netip.MustParsePrefix("2a0a:f280::/32"),
	netip.MustParsePrefix("95.161.76.100/32"),
}

func isTelegramTarget(target string) bool {
	addr, err := netip.ParseAddrPort(target)
	if err != nil {
		return false
	}
	ip := addr.Addr().Unmap()
	return slices.ContainsFunc(telegramNetworks, func(prefix netip.Prefix) bool {
		return prefix.Contains(ip)
	})
}

func (result targetResult) telegramPriority(now time.Time) int {
	if result.responded && now.Sub(result.checkedAt) < telegramRouteLifetime {
		return 0
	}
	if result.failed(now) {
		return 2
	}
	return 1
}

func (p *proxyPool) telegramRoutes(target string) []upstream {
	p.mu.RLock()
	defer p.mu.RUnlock()
	routes := slices.Clone(p.routes)
	now := time.Now()
	slices.SortStableFunc(routes, func(a, b upstream) int {
		left, right := p.metrics[a].targets[target], p.metrics[b].targets[target]
		priority := left.telegramPriority(now)
		if order := cmp.Compare(priority, right.telegramPriority(now)); order != 0 {
			return order
		}
		if priority == 0 {
			return right.checkedAt.Compare(left.checkedAt)
		}
		return 0
	})
	return routes[:min(len(routes), poolSize)]
}

// Recheck verified web routes and responsive Telegram routes outside the global top five.
func (p *proxyPool) discoveryRoutes(includeTelegram bool) []upstream {
	p.mu.RLock()
	defer p.mu.RUnlock()
	routes := slices.Clone(p.routes[:min(len(p.routes), poolSize)])
	now := time.Now()
	for _, route := range p.routes[len(routes):] {
		state := p.metrics[route]
		if state.webVerified {
			routes = append(routes, route)
			continue
		}
		if !includeTelegram {
			continue
		}
		for _, result := range state.targets {
			if result.responded && now.Sub(result.checkedAt) < telegramRouteLifetime {
				routes = append(routes, route)
				break
			}
		}
	}
	return routes
}
