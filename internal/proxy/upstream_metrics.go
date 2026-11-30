package proxy

import (
	"context"
	"encoding/csv"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	speedCheckInterval = 5 * time.Minute
	speedSampleMaxAge  = time.Hour
)

type speedRow struct {
	route      upstream
	window     trafficStats
	measured   trafficStats
	measuredAt time.Time
}

func (p *proxyPool) evaluateSpeeds(now time.Time) []speedRow {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, state := range p.metrics {
		if state.window.downloadTime > 0 {
			state.measured, state.measuredAt = state.window, now
		} else if now.Sub(state.measuredAt) >= speedSampleMaxAge {
			state.measured, state.measuredAt = trafficStats{}, time.Time{}
		}
	}
	p.rank()

	rows := make([]speedRow, 0, len(p.routes))
	for _, route := range p.routes {
		state := p.metrics[route]
		rows = append(rows, speedRow{route, state.window, state.measured, state.measuredAt})
		state.window = trafficStats{}
	}
	return rows
}

func (p *proxyPool) runSpeedChecks(ctx context.Context, path string) {
	save := func() {
		now := time.Now()
		rows := p.evaluateSpeeds(now)
		if err := saveUpstreamMetrics(path, now, rows); err != nil {
			log.Printf("save upstream metrics: %v", err)
		}
		if len(rows) > 0 {
			log.Printf("ranked %d verified routes; first=%s download_kib_s=%s",
				len(rows), rows[0].route.routeID(), formatDownloadRate(rows[0].measured))
		}
	}
	ticker := time.NewTicker(speedCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			save()
			return
		case <-ticker.C:
			save()
		}
	}
}

func saveUpstreamMetrics(path string, evaluatedAt time.Time, rows []speedRow) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".upstream-metrics-*.csv")
	if err != nil {
		return err
	}
	defer func() {
		file.Close()
		os.Remove(file.Name())
	}()

	writer := csv.NewWriter(file)
	if err := writer.Write([]string{
		"rank", "upstream", "active", "download_kib_s", "download_bytes", "download_active_ms",
		"measured_at", "evaluated_at", "latency_ms", "latency_samples",
	}); err != nil {
		return err
	}
	for i, row := range rows {
		measuredAt := ""
		if !row.measuredAt.IsZero() {
			measuredAt = row.measuredAt.UTC().Format(time.RFC3339Nano)
		}
		if err := writer.Write([]string{
			strconv.Itoa(i + 1), row.route.routeID(), strconv.FormatBool(i < poolSize),
			formatDownloadRate(row.measured), strconv.FormatUint(row.measured.downloadBytes, 10),
			formatMilliseconds(row.measured.downloadTime), measuredAt, evaluatedAt.UTC().Format(time.RFC3339Nano),
			formatMilliseconds(row.window.averageLatency()), strconv.FormatUint(row.window.firstByteSamples, 10),
		}); err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	if err := file.Chmod(0644); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func formatDownloadRate(sample trafficStats) string {
	if rate := sample.downloadRate(); rate > 0 {
		return strconv.FormatFloat(rate, 'f', 2, 64)
	}
	return ""
}

func formatMilliseconds(value time.Duration) string {
	if value == 0 {
		return ""
	}
	return strconv.FormatFloat(float64(value)/float64(time.Millisecond), 'f', 6, 64)
}
