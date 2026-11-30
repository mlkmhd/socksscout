package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	listenerAddr  = ":1080"
	tunnelTimeout = 4 * time.Second
	streamTimeout = 15 * time.Second
	routeCooldown = time.Minute
)

var errConnectRejected = errors.New("upstream rejected the destination")

type upstream struct {
	protocol string
	address  string
}

type proxyPool struct {
	mu          sync.RWMutex
	routes      []upstream
	unavailable map[upstream]time.Time
	retry       chan struct{}
}

func (p *proxyPool) snapshot() []upstream {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return append([]upstream(nil), p.routes...)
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
}

func (p *proxyPool) fail(route upstream, err error) {
	p.mu.Lock()
	for i, candidate := range p.routes {
		if candidate != route {
			continue
		}
		p.routes = append(p.routes[:i], p.routes[i+1:]...)
		if p.unavailable == nil {
			p.unavailable = make(map[upstream]time.Time)
		}
		p.unavailable[route] = time.Now().Add(routeCooldown)
		log.Printf("upstream %s %s failed: %v; %d routes left", route.protocol, route.address, err, len(p.routes))
		break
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

func (p *proxyPool) connect(ctx context.Context, target string) (net.Conn, upstream, error) {
	for i, route := range p.snapshot() {
		if ctx.Err() != nil {
			break
		}
		conn, err := route.connect(ctx, target)
		if err == nil {
			if i > 0 {
				p.rescan()
			}
			return conn, route, nil
		}
		// An explicit rejection can be specific to this destination.
		if ctx.Err() == nil && !errors.Is(err, errConnectRejected) {
			p.fail(route, err)
		}
	}
	p.rescan()
	return nil, upstream{}, errors.New("no upstream accepted the connection")
}

var blocked = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001:db8::/32"),
}

func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" {
		return false
	}
	for _, prefix := range blocked {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

// Keep hostnames intact so resolution of application traffic happens upstream.
func publicHost(host string) bool {
	if ip, err := netip.ParseAddr(host); err == nil {
		return publicIP(ip)
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if len(host) > 253 || !strings.Contains(host, ".") {
		return false
	}
	for _, suffix := range []string{".localhost", ".local", ".internal", ".home.arpa"} {
		if strings.HasSuffix(host, suffix) {
			return false
		}
	}
	labels := strings.Split(host, ".")
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	// Reject abbreviated or noncanonical numeric IP spellings.
	return strings.ContainsAny(labels[len(labels)-1], "abcdefghijklmnopqrstuvwxyz")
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
	conn, err := dialer.DialContext(ctx, "tcp", u.address)
	if err != nil {
		return nil, err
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

func socksAddress(host string, port uint16) []byte {
	var address []byte
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		if ip.Is4() {
			address = append([]byte{1}, ip.AsSlice()...)
		} else {
			address = append([]byte{4}, ip.AsSlice()...)
		}
	} else {
		address = append([]byte{3, byte(len(host))}, host...)
	}
	return binary.BigEndian.AppendUint16(address, port)
}

func readSocksAddress(r io.Reader, kind byte) (string, uint16, error) {
	var length int
	switch kind {
	case 1:
		length = 4
	case 4:
		length = 16
	case 3:
		var size [1]byte
		if _, err := io.ReadFull(r, size[:]); err != nil {
			return "", 0, err
		}
		length = int(size[0])
		if length == 0 {
			return "", 0, errors.New("empty SOCKS hostname")
		}
	default:
		return "", 0, errors.New("unsupported SOCKS address type")
	}
	data := make([]byte, length+2)
	if _, err := io.ReadFull(r, data); err != nil {
		return "", 0, err
	}
	host := string(data[:length])
	if kind != 3 {
		ip, _ := netip.AddrFromSlice(data[:length])
		host = ip.Unmap().String()
	}
	return host, binary.BigEndian.Uint16(data[length:]), nil
}

func socksConnect(conn net.Conn, target string) error {
	host, portString, err := net.SplitHostPort(target)
	if err != nil {
		return err
	}
	port, err := strconv.ParseUint(portString, 10, 16)
	if err != nil || port == 0 || len(host) > 255 {
		return errors.New("invalid destination")
	}
	if _, err := conn.Write([]byte{5, 1, 0}); err != nil {
		return err
	}
	var reply [4]byte
	if _, err := io.ReadFull(conn, reply[:2]); err != nil {
		return err
	}
	if reply[0] != 5 || reply[1] != 0 {
		return errors.New("SOCKS upstream requires authentication or is unavailable")
	}
	request := append([]byte{5, 1, 0}, socksAddress(host, uint16(port))...)
	if _, err := conn.Write(request); err != nil {
		return err
	}
	if _, err := io.ReadFull(conn, reply[:]); err != nil {
		return err
	}
	if reply[0] != 5 || reply[2] != 0 {
		return errors.New("invalid SOCKS CONNECT reply")
	}
	if reply[1] != 0 {
		return errConnectRejected
	}
	_, _, err = readSocksAddress(conn, reply[3])
	return err
}

func writeSocksReply(conn net.Conn, status byte) error {
	_, err := conn.Write([]byte{5, status, 0, 1, 0, 0, 0, 0, 0, 0})
	return err
}

func serveClient(ctx context.Context, client net.Conn, pool *proxyPool) {
	defer client.Close()
	client.SetDeadline(time.Now().Add(8 * time.Second))
	var request [4]byte
	if _, err := io.ReadFull(client, request[:2]); err != nil || request[0] != 5 || request[1] == 0 {
		return
	}
	methods := make([]byte, request[1])
	if _, err := io.ReadFull(client, methods); err != nil {
		return
	}
	if bytes.IndexByte(methods, 0) < 0 {
		client.Write([]byte{5, 255})
		return
	}
	if _, err := client.Write([]byte{5, 0}); err != nil {
		return
	}
	if _, err := io.ReadFull(client, request[:]); err != nil || request[0] != 5 || request[2] != 0 {
		return
	}
	if request[1] != 1 {
		writeSocksReply(client, 7)
		return
	}
	host, port, err := readSocksAddress(client, request[3])
	if err != nil || port == 0 || !publicHost(host) {
		writeSocksReply(client, 2)
		return
	}
	setupTimeout := poolSize * tunnelTimeout
	setupCtx, cancel := context.WithTimeout(ctx, setupTimeout)
	defer cancel()
	client.SetDeadline(time.Now().Add(setupTimeout + 2*time.Second))
	remote, route, err := pool.connect(setupCtx, net.JoinHostPort(host, strconv.Itoa(int(port))))
	cancel()
	if err != nil {
		writeSocksReply(client, 4)
		return
	}
	defer remote.Close()
	if writeSocksReply(client, 0) != nil {
		return
	}
	client.SetDeadline(time.Time{})
	pipe(client, watchUpstream(pool, route, remote))
}

func watchUpstream(pool *proxyPool, route upstream, remote net.Conn) net.Conn {
	return &observedTunnel{Conn: remote, timeout: streamTimeout, fail: func(err error) {
		pool.fail(route, err)
	}}
}

type observedTunnel struct {
	net.Conn
	mu               sync.Mutex
	started, replied bool
	timeout          time.Duration
	fail             func(error)
}

func (c *observedTunnel) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.mu.Lock()
	if n > 0 && !c.replied {
		c.replied = true
		c.SetReadDeadline(time.Time{})
	}
	if errors.Is(err, io.EOF) && c.started && !c.replied {
		err = io.ErrUnexpectedEOF
	}
	c.mu.Unlock()
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
		c.fail(err)
	}
	return n, err
}

func (c *observedTunnel) Write(p []byte) (int, error) {
	c.mu.Lock()
	if !c.started && len(p) > 0 {
		c.started = true
		if !c.replied {
			c.SetReadDeadline(time.Now().Add(c.timeout))
		}
	}
	c.mu.Unlock()
	c.SetWriteDeadline(time.Now().Add(c.timeout))
	n, err := c.Conn.Write(p)
	c.SetWriteDeadline(time.Time{})
	if err != nil && !errors.Is(err, net.ErrClosed) {
		c.fail(err)
	}
	return n, err
}

func (c *observedTunnel) CloseWrite() error {
	return c.Conn.(interface{ CloseWrite() error }).CloseWrite()
}

func pipe(client, remote net.Conn) {
	done := make(chan struct{})
	copyStream := func(dst, src net.Conn) {
		if _, err := io.Copy(dst, src); err != nil {
			client.Close()
			remote.Close()
			return
		}
		if half, ok := dst.(interface{ CloseWrite() error }); ok {
			half.CloseWrite()
		}
	}
	go func() {
		defer close(done)
		copyStream(remote, client)
	}()
	copyStream(client, remote)
	<-done
}

func main() {
	probe, err := loadProbeConfig()
	if err != nil {
		log.Fatal(err)
	}
	httpProxy, err := loadHTTPProxyConfig(probe)
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) > 1 {
		if len(os.Args) != 2 || os.Args[1] != "check" || httpProxy.listen == "" {
			log.Fatal("usage: local-proxy [check] (check requires HTTP mode)")
		}
		if err = probe.verify(context.Background(), upstream{protocol: "http", address: httpProxy.checkAddr}); err != nil {
			log.Fatal(err)
		}
		return
	}
	refresh := time.Hour
	if raw := os.Getenv("REFRESH_INTERVAL"); raw != "" {
		value, err := time.ParseDuration(raw)
		if err != nil || value < 5*time.Minute {
			log.Fatal("REFRESH_INTERVAL must be at least 5m")
		}
		refresh = value
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	address, serve, protocol := listenerAddr, serveClient, "SOCKS5"
	if httpProxy.listen != "" {
		address, serve, protocol = httpProxy.listen, httpProxy.serve, "HTTP proxy"
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	go func() { <-ctx.Done(); listener.Close() }()
	pool := &proxyPool{retry: make(chan struct{}, 1)}
	go probe.runDiscovery(ctx, pool, refresh)
	limit := make(chan struct{}, 128)
	log.Printf("%s listening on %s, listing refresh every %s", protocol, address, refresh)
	for {
		client, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Fatal(err)
		}
		select {
		case limit <- struct{}{}:
			go func() {
				defer func() { <-limit }()
				serve(ctx, client, pool)
			}()
		default:
			client.Close()
		}
	}
}

// Refuse redirects so probes and feeds stay on the configured public endpoints.
func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
