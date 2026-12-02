package proxy

import "time"

const (
	webProbeHistorySize = 3
	webProbeSampleAge   = 5 * time.Minute
)

type webProbeStats struct {
	attempts  int
	completed int
	bytes     int64
	elapsed   time.Duration
}

func (s *webProbeStats) add(result webProbeStats) {
	s.attempts += result.attempts
	s.completed += result.completed
	s.bytes += result.bytes
	s.elapsed += result.elapsed
}

func (s webProbeStats) successRate() float64 {
	if s.attempts == 0 {
		return 0
	}
	return float64(s.completed) / float64(s.attempts)
}

func (s webProbeStats) downloadRate() float64 {
	if s.elapsed <= 0 {
		return 0
	}
	return float64(s.bytes) / 1024 / s.elapsed.Seconds()
}

type webProbeSample struct {
	stats     webProbeStats
	checkedAt time.Time
}

func (state *routeMetrics) updateWeb(result measurement) {
	if !result.web.checkedAt.IsZero() && result.web.checkedAt.Before(state.webHistory[0].checkedAt) {
		return
	}
	state.webVerified = result.webVerified
	if result.web.checkedAt.After(state.webHistory[0].checkedAt) {
		copy(state.webHistory[1:], state.webHistory[:len(state.webHistory)-1])
		state.webHistory[0] = result.web
	}
}

func (state *routeMetrics) recentWebStats(now time.Time) webProbeStats {
	var stats webProbeStats
	for _, sample := range state.webHistory {
		if now.Sub(sample.checkedAt) < webProbeSampleAge {
			stats.add(sample.stats)
		}
	}
	return stats
}
