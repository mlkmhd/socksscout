package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"
)

type httpProxyConfig struct {
	listen    string
	checkAddr string
	fallback  string
	target    string
}

func loadHTTPProxyConfig(probe probeConfig) (httpProxyConfig, error) {
	listen := os.Getenv("HTTP_PROXY_LISTEN")
	if listen == "" {
		if probe.direct {
			return httpProxyConfig{}, fmt.Errorf("PROBE_DIRECT_FIRST requires HTTP proxy mode")
		}
		return httpProxyConfig{}, nil
	}
	host, port, err := net.SplitHostPort(listen)
	if err != nil || port == "" || port == "0" {
		return httpProxyConfig{}, fmt.Errorf("HTTP_PROXY_LISTEN needs a host and nonzero port, e.g. :4750")
	}
	if host == "" || host == "0.0.0.0" {
		host = "127.0.0.1"
	} else if host == "::" {
		host = "::1"
	}
	if probe.target == "" {
		return httpProxyConfig{}, fmt.Errorf("HTTP proxy mode requires PROBE_URL to set its CONNECT destination")
	}
	fallback := os.Getenv("HTTP_PROXY_FALLBACK")
	if fallback != "" {
		if host, port, err := net.SplitHostPort(fallback); err != nil || host == "" || port == "" || port == "0" {
			return httpProxyConfig{}, fmt.Errorf("HTTP_PROXY_FALLBACK needs a host and nonzero port")
		}
	}
	return httpProxyConfig{listen: listen, checkAddr: net.JoinHostPort(host, port), fallback: fallback, target: probe.target}, nil
}

func (config httpProxyConfig) serve(ctx context.Context, client net.Conn, pool *proxyPool) {
	defer client.Close()
	client.SetDeadline(time.Now().Add(8 * time.Second))
	reader := bufio.NewReaderSize(client, 8192)
	line, err := reader.ReadSlice('\n')
	if err != nil {
		return
	}
	fields := bytes.Fields(line)
	if len(fields) != 3 || !(bytes.Equal(fields[2], []byte("HTTP/1.0")) || bytes.Equal(fields[2], []byte("HTTP/1.1"))) {
		writeHTTPStatus(client, "400 Bad Request")
		return
	}
	buffered := bufferedConn{Conn: client, reader: reader}
	if string(fields[0]) != "CONNECT" || !strings.EqualFold(string(fields[1]), config.target) {
		config.forwardToFallback(ctx, buffered, line)
		return
	}
	remaining := 16384 - len(line)
	for {
		line, err = reader.ReadSlice('\n')
		remaining -= len(line)
		if err != nil || remaining < 0 {
			writeHTTPStatus(client, "400 Bad Request")
			return
		}
		if bytes.Equal(line, []byte("\r\n")) || bytes.Equal(line, []byte("\n")) {
			break
		}
	}
	setupTimeout := poolSize * tunnelTimeout
	client.SetDeadline(time.Now().Add(setupTimeout + 2*time.Second))
	setup, cancel := context.WithTimeout(ctx, setupTimeout)
	remote, route, err := pool.connect(setup, config.target)
	cancel()
	if err != nil {
		writeHTTPStatus(client, "502 Bad Gateway")
		return
	}
	defer remote.Close()
	if _, err := io.WriteString(client, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	client.SetDeadline(time.Time{})
	pipe(buffered, watchUpstream(pool, route, remote))
}

func (config httpProxyConfig) forwardToFallback(ctx context.Context, client net.Conn, firstLine []byte) {
	if config.fallback == "" {
		writeHTTPStatus(client, "403 Forbidden")
		return
	}
	dialer := net.Dialer{Timeout: tunnelTimeout}
	remote, err := dialer.DialContext(ctx, "tcp", config.fallback)
	if err != nil {
		writeHTTPStatus(client, "502 Bad Gateway")
		return
	}
	defer remote.Close()
	remote.SetWriteDeadline(time.Now().Add(tunnelTimeout))
	if _, err := remote.Write(firstLine); err != nil {
		writeHTTPStatus(client, "502 Bad Gateway")
		return
	}
	remote.SetWriteDeadline(time.Time{})
	client.SetDeadline(time.Time{})
	pipe(client, remote)
}

func writeHTTPStatus(client net.Conn, status string) {
	fmt.Fprintf(client, "HTTP/1.1 %s\r\nConnection: close\r\nContent-Length: 0\r\n\r\n", status)
}
