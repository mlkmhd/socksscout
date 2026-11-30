package proxy

import "time"

const (
	minDownloadBytes = 64 << 10
	minDownloadTime  = 10 * time.Millisecond
	downloadIdleGap  = 2 * time.Second
	downloadUpdate   = time.Second
)

type trafficStats struct {
	firstByteTotal   time.Duration
	firstByteSamples uint64
	downloadBytes    uint64
	downloadTime     time.Duration
}

func (s *trafficStats) add(sample trafficStats) {
	s.firstByteTotal += sample.firstByteTotal
	s.firstByteSamples += sample.firstByteSamples
	s.downloadBytes += sample.downloadBytes
	s.downloadTime += sample.downloadTime
}

func (s trafficStats) averageLatency() time.Duration {
	if s.firstByteSamples == 0 {
		return 0
	}
	return s.firstByteTotal / time.Duration(s.firstByteSamples)
}

func (s trafficStats) downloadRate() float64 {
	if s.downloadTime == 0 {
		return 0
	}
	return float64(s.downloadBytes) / 1024 / s.downloadTime.Seconds()
}

// Ignore idle gaps and the first chunk of each burst, which has no matching transfer interval.
type downloadBurst struct {
	last   time.Time
	bytes  uint64
	active time.Duration
}

func (d *downloadBurst) observe(n int, now time.Time) trafficStats {
	previous := d.last
	d.last = now
	if previous.IsZero() || now.Sub(previous) >= downloadIdleGap {
		return d.flush()
	}
	d.bytes += uint64(n)
	d.active += now.Sub(previous)
	if d.bytes >= minDownloadBytes && d.active >= downloadUpdate {
		return d.flush()
	}
	return trafficStats{}
}

func (d *downloadBurst) flush() trafficStats {
	var sample trafficStats
	if d.bytes >= minDownloadBytes && d.active >= minDownloadTime {
		sample.downloadBytes, sample.downloadTime = d.bytes, d.active
	}
	d.bytes, d.active = 0, 0
	return sample
}
