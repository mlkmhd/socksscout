package proxy

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestVerifiedStandbyCanJoinTopFiveByMeasuredSpeed(t *testing.T) {
	routes := make([]upstream, poolSize+1)
	for i := range routes {
		routes[i] = upstream{protocol: "http", address: fmt.Sprintf("proxy%d.example:8080", i)}
	}
	pool := &proxyPool{}
	setTestRoutes(pool, routes)
	standby := routes[poolSize]
	for i := range routeTrialEvery * poolSize {
		trial := pool.clientRoutes("example.com:443")
		if i < routeTrialEvery-1 && !slices.Equal(trial, routes[:poolSize]) {
			t.Fatalf("initial routes = %v", trial)
		}
		if i == routeTrialEvery*poolSize-1 &&
			(trial[0] != standby || !slices.Equal(trial[1:], routes[:poolSize])) {
			t.Fatalf("expected standby trial with all active fallbacks, got %v", trial)
		}
	}
	pool.recordTraffic(routes[0], trafficStats{downloadBytes: 128 << 10, downloadTime: time.Second})
	pool.recordTraffic(standby, trafficStats{downloadBytes: 64 << 10, downloadTime: 100 * time.Millisecond})
	pool.recordTraffic(standby, trafficStats{downloadBytes: 128 << 10, downloadTime: 400 * time.Millisecond})

	now := time.Now()
	rows := pool.evaluateSpeeds(now)
	setTestRoutes(pool, routes)
	if got := pool.snapshot(); len(got) != poolSize || got[0] != standby {
		t.Fatalf("top five after speed evaluation and discovery update = %v", got)
	}
	path := filepath.Join(t.TempDir(), "upstream-metrics.csv")
	if err := saveUpstreamMetrics(path, now, rows); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	logged, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(logged) != len(routes)+1 || !slices.Equal(logged[1][:6], []string{
		"1", standby.routeID(), "true", "384.00", "196608", "500.000000",
	}) || logged[len(logged)-1][2] != "false" {
		t.Fatalf("logged speeds or active routes = %v", logged)
	}

	idle := pool.evaluateSpeeds(now.Add(speedCheckInterval))
	if idle[0].route != standby || idle[0].window != (trafficStats{}) || !idle[0].measuredAt.Equal(now) {
		t.Fatalf("idle window lost the previous sample: %+v", idle[0])
	}
	pool.evaluateSpeeds(now.Add(speedSampleMaxAge))
	if got := pool.snapshot(); !slices.Equal(got, routes[:poolSize]) {
		t.Fatalf("stale sample affected ranking: %v", got)
	}
	pool.fail(routes[0], errUpstreamDial)
	if got := pool.snapshot(); !slices.Equal(got, routes[1:]) {
		t.Fatalf("failure did not promote a verified standby: %v", got)
	}
}

func TestWebRankUsesRecentCompletionRateBeforeSpeed(t *testing.T) {
	fast := upstream{protocol: "http", address: "fast.example:8080"}
	steady := upstream{protocol: "http", address: "steady.example:8080"}
	now := time.Now()
	measure := func(route upstream, at time.Time, completed int, elapsed time.Duration) measurement {
		return measurement{
			route: route, webVerified: completed > 0,
			web: webProbeSample{checkedAt: at, stats: webProbeStats{
				attempts: 2, completed: completed, bytes: int64(completed) * webProbeBytes, elapsed: elapsed,
			}},
		}
	}
	initialFast := measure(fast, now.Add(-time.Minute), 1, 200*time.Millisecond)
	initialSteady := measure(steady, now.Add(-time.Minute), 2, 2*time.Second)
	pool := &proxyPool{}
	pool.set([]measurement{initialFast, initialSteady})
	pool.recordTraffic(fast, trafficStats{downloadBytes: 512 << 10, downloadTime: 50 * time.Millisecond})
	rows := pool.evaluateSpeeds(now)
	if rows[0].route != steady || rows[0].webProbes.attempts != 2 || rows[0].webProbes.completed != 2 {
		t.Fatalf("expected the slower route with complete downloads first, got %+v", rows[0])
	}
	// Publishing the same scan again must not give an old sample extra weight.
	pool.set([]measurement{initialFast, initialSteady})
	if rows := pool.evaluateSpeeds(now); rows[0].webProbes.attempts != 2 {
		t.Fatalf("repeated scan changed probe counts: %+v", rows[0].webProbes)
	}
	for range 2 * routeTrialEvery {
		if got := pool.clientRoutes("example.com:443")[0]; got != steady {
			t.Fatalf("live web request used the lower-ranked route %v", got)
		}
	}
	for i := range webProbeHistorySize {
		at := now.Add(time.Duration(i+1) * time.Second)
		pool.set([]measurement{measure(steady, at, 1, 2*time.Second), measure(fast, at, 2, time.Second)})
	}
	rows = pool.evaluateSpeeds(now.Add(time.Minute))
	if rows[0].route != fast || rows[0].webProbes.attempts != 6 || rows[0].webProbes.completed != 6 {
		t.Fatalf("new probe outcomes did not replace older ones: %+v", rows[0])
	}
}
