package proxy

import (
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

const streamTimeout = 15 * time.Second

// Track client traffic while keeping limits on stalled streams.
type streamTunnel struct {
	net.Conn
	timeout time.Duration
	report  func(trafficStats)

	mu       sync.Mutex
	started  time.Time
	replied  bool
	closed   bool
	download downloadBurst
}

func (c *streamTunnel) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	if n > 0 && !c.replied {
		c.replied = true
		if !c.started.IsZero() {
			c.SetReadDeadline(time.Time{})
			if now.After(c.started) && !c.closed {
				c.reportSample(trafficStats{firstByteTotal: now.Sub(c.started), firstByteSamples: 1})
			}
		}
	}
	if n > 0 && c.report != nil && !c.closed {
		c.reportSample(c.download.observe(n, now))
	}
	if errors.Is(err, io.EOF) && !c.started.IsZero() && !c.replied {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

func (c *streamTunnel) Write(p []byte) (int, error) {
	c.mu.Lock()
	if c.started.IsZero() && len(p) > 0 {
		c.started = time.Now()
		if !c.replied {
			c.SetReadDeadline(c.started.Add(c.timeout))
		}
	}
	c.mu.Unlock()
	c.SetWriteDeadline(time.Now().Add(c.timeout))
	n, err := c.Conn.Write(p)
	c.SetWriteDeadline(time.Time{})
	return n, err
}

func (c *streamTunnel) reportSample(sample trafficStats) {
	if c.report != nil && sample != (trafficStats{}) {
		c.report(sample)
	}
}

func (c *streamTunnel) Close() error {
	c.mu.Lock()
	c.closed = true
	c.reportSample(c.download.flush())
	c.mu.Unlock()
	return c.Conn.Close()
}

func (c *streamTunnel) CloseWrite() error {
	return c.Conn.(interface{ CloseWrite() error }).CloseWrite()
}
