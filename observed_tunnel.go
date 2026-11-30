package main

import (
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

const streamTimeout = 15 * time.Second

type observedTunnel struct {
	net.Conn
	ready     time.Time
	setupTime time.Duration
	timeout   time.Duration
	observe   func(time.Duration, error)

	mu      sync.Mutex
	started time.Time
	timer   *time.Timer
	replied bool
	failed  bool
	closed  bool
}

func (c *observedTunnel) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	received := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	if n > 0 && !c.replied && !c.closed && !c.failed {
		c.replied = true
		c.stopTimer()
		start := c.ready
		if !c.started.IsZero() {
			start = c.started
			c.SetReadDeadline(time.Time{})
		}
		c.observe(c.setupTime+max(0, received.Sub(start)), nil)
	}
	if errors.Is(err, io.EOF) && !c.started.IsZero() && !c.replied {
		err = io.ErrUnexpectedEOF
	}
	if !errors.Is(err, io.EOF) {
		c.reportFailure(err)
	}
	return n, err
}

func (c *observedTunnel) Write(p []byte) (int, error) {
	c.mu.Lock()
	if !c.replied && c.started.IsZero() && !c.closed && !c.failed && len(p) > 0 {
		c.started = time.Now()
		c.SetReadDeadline(c.started.Add(c.timeout))
		if remaining := routeLatencyTarget - c.setupTime; remaining > 0 {
			// Update routing while the current stream can still receive its response.
			c.timer = time.AfterFunc(remaining, func() {
				c.mu.Lock()
				defer c.mu.Unlock()
				if !c.replied && !c.closed && !c.failed {
					c.observe(routeLatencyTarget, nil)
				}
			})
		}
	}
	c.mu.Unlock()
	c.SetWriteDeadline(time.Now().Add(c.timeout))
	n, err := c.Conn.Write(p)
	c.SetWriteDeadline(time.Time{})
	c.mu.Lock()
	c.reportFailure(err)
	c.mu.Unlock()
	return n, err
}

func (c *observedTunnel) stopTimer() {
	if c.timer != nil {
		c.timer.Stop()
		c.timer = nil
	}
}

func (c *observedTunnel) reportFailure(err error) {
	if err == nil || errors.Is(err, net.ErrClosed) || c.closed || c.failed {
		return
	}
	c.failed = true
	c.stopTimer()
	c.observe(0, err)
}

func (c *observedTunnel) Close() error {
	c.mu.Lock()
	c.closed = true
	c.stopTimer()
	c.mu.Unlock()
	return c.Conn.Close()
}

func (c *observedTunnel) CloseWrite() error {
	return c.Conn.(interface{ CloseWrite() error }).CloseWrite()
}
