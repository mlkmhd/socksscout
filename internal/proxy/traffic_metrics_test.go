package proxy

import (
	"fmt"
	"io"
	"net"
	"testing"
	"time"
)

func TestDownloadRateWeightsBytesAndActiveTime(t *testing.T) {
	var burst downloadBurst
	var stats trafficStats
	start := time.Now()
	stats.add(burst.observe(1024, start))
	stats.add(burst.observe(64<<10, start.Add(100*time.Millisecond)))
	stats.add(burst.observe(1024, start.Add(4*time.Second)))
	stats.add(burst.observe(128<<10, start.Add(4400*time.Millisecond)))
	stats.add(burst.flush())
	if stats.downloadBytes != 192<<10 || stats.downloadTime != 500*time.Millisecond || stats.downloadRate() != 384 {
		t.Fatalf("wrong weighted rate or idle time counted: %+v", stats)
	}
}

func TestStreamReportsSampledDownloadOnClose(t *testing.T) {
	receiver, sender := net.Pipe()
	defer sender.Close()
	defer receiver.Close()
	samples := make(chan trafficStats, 1)
	tunnel := &streamTunnel{
		Conn: receiver, timeout: streamTimeout,
		report: func(sample trafficStats) { samples <- sample },
	}
	payload := make([]byte, minDownloadBytes)
	send := make(chan error, 1)
	go func() {
		if _, err := sender.Write([]byte{0}); err != nil {
			send <- err
			return
		}
		<-time.After(2 * minDownloadTime)
		_, err := sender.Write(payload)
		send <- err
	}()
	tunnel.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := io.ReadFull(tunnel, make([]byte, len(payload)+1)); err != nil {
		t.Fatal(err)
	}
	if err := <-send; err != nil {
		t.Fatal(err)
	}
	if err := tunnel.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case sample := <-samples:
		if sample.downloadBytes != minDownloadBytes || sample.downloadTime < minDownloadTime || sample.downloadRate() <= 0 {
			t.Fatalf("invalid sample from a real stream: %+v", sample)
		}
	default:
		t.Fatal("tunnel did not report its completed transfer")
	}
}

func TestClientTunnelRecordsDownloadForUpstream(t *testing.T) {
	firstByteReceived := make(chan struct{})
	address, done := listenOnce(t, func(conn net.Conn) error {
		if _, err := readConnect(conn); err != nil {
			return err
		}
		if _, err := io.WriteString(conn, "HTTP/1.1 200 OK\r\n\r\n"); err != nil {
			return err
		}
		var request [1]byte
		if _, err := io.ReadFull(conn, request[:]); err != nil {
			return err
		}
		if request[0] != 'q' {
			return fmt.Errorf("unexpected client byte: %q", request)
		}
		if _, err := io.WriteString(conn, "r"); err != nil {
			return err
		}
		select {
		case <-firstByteReceived:
		case <-t.Context().Done():
			return t.Context().Err()
		}
		time.Sleep(2 * minDownloadTime)
		_, err := conn.Write(make([]byte, minDownloadBytes))
		return err
	})
	route := upstream{protocol: "http", address: address}
	pool := &proxyPool{}
	setTestRoutes(pool, []upstream{route})
	client, err := pool.connectForClient(t.Context(), "1.1.1.1:443")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.SetDeadline(time.Now().Add(time.Second))
	if _, err := io.WriteString(client, "q"); err != nil {
		t.Fatal(err)
	}
	var response [1]byte
	if _, err := io.ReadFull(client, response[:]); err != nil || response[0] != 'r' {
		t.Fatalf("unexpected response %q, error = %v", response, err)
	}
	close(firstByteReceived)
	if _, err := io.CopyN(io.Discard, client, minDownloadBytes); err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	rows := pool.evaluateSpeeds(time.Now())
	if len(rows) != 1 || rows[0].route != route || rows[0].window.firstByteSamples != 1 ||
		rows[0].measured.downloadBytes != minDownloadBytes || rows[0].measured.downloadRate() <= 0 {
		t.Fatalf("wrong live measurement: %+v", rows)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
