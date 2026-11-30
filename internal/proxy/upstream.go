package proxy

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/mlkmhd/socksscout/internal/v2ray"
	"net"
	"time"
)

const tunnelTimeout = 4 * time.Second

var (
	errConnectRejected = errors.New("upstream rejected the destination")
	errUpstreamDial    = errors.New("could not connect to upstream")
)

type upstream struct {
	protocol string
	address  string
	profile  v2ray.Profile
}

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c bufferedConn) Read(p []byte) (int, error) { return c.reader.Read(p) }
func (c bufferedConn) CloseWrite() error          { return c.Conn.(*net.TCPConn).CloseWrite() }

func (u upstream) connect(ctx context.Context, target string) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, tunnelTimeout)
	defer cancel()
	dialer := net.Dialer{KeepAliveConfig: net.KeepAliveConfig{
		Enable: true, Idle: 20 * time.Second, Interval: 5 * time.Second, Count: 3,
	}}
	if u.protocol == "direct" {
		return dialer.DialContext(ctx, "tcp", target)
	}
	if u.profile != (v2ray.Profile{}) {
		return (v2ray.Endpoint{Protocol: u.protocol, Address: u.address, Profile: u.profile}).Connect(ctx, target)
	}
	conn, err := dialer.DialContext(ctx, "tcp", u.address)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errUpstreamDial, err)
	}
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline)
	var tunnel net.Conn = conn
	switch u.protocol {
	case "socks5":
		err = socksConnect(conn, target)
	case "http":
		tunnel, err = httpConnect(conn, target)
	default:
		err = errors.New("unknown upstream protocol")
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	conn.SetDeadline(time.Time{})
	return tunnel, nil
}

func httpConnect(conn net.Conn, target string) (net.Conn, error) {
	if _, err := fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", target, target); err != nil {
		return nil, err
	}
	reader := bufio.NewReaderSize(conn, 8192)
	line, err := reader.ReadSlice('\n')
	if err != nil {
		return nil, err
	}
	status := bytes.Fields(line)
	if len(status) < 2 || !(bytes.Equal(status[0], []byte("HTTP/1.0")) || bytes.Equal(status[0], []byte("HTTP/1.1"))) {
		return nil, errors.New("invalid HTTP CONNECT status")
	}
	if !bytes.Equal(status[1], []byte("200")) {
		return nil, errConnectRejected
	}
	remaining := 16384 - len(line)
	for {
		line, err = reader.ReadSlice('\n')
		remaining -= len(line)
		if err != nil {
			return nil, err
		}
		if remaining < 0 {
			return nil, errors.New("invalid CONNECT response headers")
		}
		if bytes.Equal(line, []byte("\r\n")) || bytes.Equal(line, []byte("\n")) {
			return bufferedConn{Conn: conn, reader: reader}, nil
		}
	}
}
