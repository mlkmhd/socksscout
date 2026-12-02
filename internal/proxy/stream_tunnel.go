package proxy

import (
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"time"
)

const streamTimeout = 15 * time.Second

// Track client traffic while keeping limits on stalled streams.
type streamTunnel struct {
	net.Conn
	timeout         time.Duration
	report          func(trafficStats)
	onFirstResponse func(bool)
	onWebFailure    func()
	trackTLS        bool

	mu               sync.Mutex
	started          time.Time
	replied          bool
	awaitingWebReply bool
	closed           bool
	download         downloadBurst
	tlsRecords       tlsRecordProgress
}

func (c *streamTunnel) Read(p []byte) (int, error) {
	for {
		n, err := c.Conn.Read(p)
		now := time.Now()
		c.mu.Lock()
		if n > 0 {
			wasWaiting := c.awaitingWebReply || c.tlsRecords.partial() || (!c.replied && !c.started.IsZero())
			if !c.replied {
				c.replied = true
				c.reportFirstResponse(true)
				if !c.started.IsZero() && now.After(c.started) && !c.closed {
					c.reportSample(trafficStats{firstByteTotal: now.Sub(c.started), firstByteSamples: 1})
				}
			}
			c.awaitingWebReply = false
			if c.trackTLS {
				c.tlsRecords.observe(p[:n])
			}
			if c.tlsRecords.partial() {
				c.Conn.SetReadDeadline(now.Add(c.timeout))
			} else if wasWaiting {
				c.Conn.SetReadDeadline(time.Time{})
			}
			if c.report != nil && !c.closed {
				c.reportSample(c.download.observe(n, now))
			}
		}
		if errors.Is(err, io.EOF) && (c.tlsRecords.partial() || (!c.started.IsZero() && !c.replied)) {
			err = io.ErrUnexpectedEOF
		}
		if n == 0 && c.awaitingWebReply && errors.Is(err, os.ErrDeadlineExceeded) {
			// Report a missing reply on an established stream without interrupting long polls.
			c.awaitingWebReply = false
			c.Conn.SetReadDeadline(time.Time{})
			c.reportFailure()
			c.mu.Unlock()
			continue
		}
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
			c.reportFailure()
		}
		c.mu.Unlock()
		return n, err
	}
}

func (c *streamTunnel) Write(p []byte) (int, error) {
	c.mu.Lock()
	now := time.Now()
	if c.started.IsZero() && len(p) > 0 {
		c.started = now
		if !c.replied {
			c.Conn.SetReadDeadline(now.Add(c.timeout))
		}
	}
	if len(p) > 0 && c.replied && c.onWebFailure != nil && !c.awaitingWebReply && !c.tlsRecords.partial() {
		c.awaitingWebReply = true
		c.Conn.SetReadDeadline(now.Add(c.timeout))
	}
	c.mu.Unlock()
	c.SetWriteDeadline(now.Add(c.timeout))
	n, err := c.Conn.Write(p)
	c.SetWriteDeadline(time.Time{})
	if err != nil && !errors.Is(err, net.ErrClosed) {
		c.mu.Lock()
		c.reportFailure()
		c.mu.Unlock()
	}
	return n, err
}

// The caller holds c.mu.
func (c *streamTunnel) reportFailure() {
	if !c.replied && !c.started.IsZero() {
		c.reportFirstResponse(false)
	}
	if c.onWebFailure != nil && !c.closed {
		c.onWebFailure()
		c.onWebFailure = nil
	}
}

// The caller holds c.mu.
func (c *streamTunnel) reportFirstResponse(responded bool) {
	if c.onFirstResponse != nil && !c.closed {
		c.onFirstResponse(responded)
		c.onFirstResponse = nil
	}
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
