package v2ray

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/xtls/xray-core/common/uuid"
)

const testV2RayID = "8eb64332-188d-4c64-8a5e-ba5736f330dc"

func TestFingerprintPreservesExistingCSVRouteID(t *testing.T) {
	route, ok := parseLink("vless", testV2RayID+"@proxy.example:443")
	if !ok || route.Profile.Fingerprint() != "1ce1d7b35880bdb4" {
		t.Fatal("profile fingerprint differs from the pre-refactor value")
	}
}

func TestV2RayFeedParsesSupportedProfiles(t *testing.T) {
	vmess := base64.RawStdEncoding.EncodeToString([]byte(`{"add":"proxy.example","port":"443","id":"` + testV2RayID + `","aid":"0","net":"ws","tls":"tls","path":"/tunnel"}`))
	ss := base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:test-password"))
	for _, tc := range []struct {
		protocol string
		link     string
	}{
		{"vless", testV2RayID + "@proxy.example:443?type=tcp&security=none"},
		{"vmess", vmess},
		{"trojan", "test-password@proxy.example:443?type=ws&security=tls"},
		{"ss", ss + "@proxy.example:443"},
	} {
		t.Run(tc.protocol, func(t *testing.T) {
			link := tc.protocol + "://" + tc.link
			feed := "# subscription metadata\n" + link + "#one\n" + link + "#two\n"
			routes, err := ParseFeed(strings.NewReader(feed), tc.protocol)
			if err != nil || len(routes) != 1 || routes[0].Address != "proxy.example:443" || routes[0].Protocol != tc.protocol {
				t.Fatalf("expected one supported %s profile, got %d, error = %v", tc.protocol, len(routes), err)
			}
			if _, err := routes[0].xrayOutbound("1.1.1.1:443", "proxy.example", "test"); err != nil {
				t.Fatalf("constructing %s outbound: %v", tc.protocol, err)
			}
		})
	}
	private := "vless://" + testV2RayID + "@127.0.0.1:443"
	unsupported := "vless://" + testV2RayID + "@proxy.example:443?type=unknown"
	if routes, err := ParseFeed(strings.NewReader(private+"\n"+unsupported), "vless"); err != nil || len(routes) != 0 {
		t.Fatalf("parsed %d private or unsupported profiles, error = %v", len(routes), err)
	}
	if _, err := resolveV2RayServer(t.Context(), "127.0.0.1"); err == nil {
		t.Fatal("private resolved address accepted")
	}
}

func TestVLESSUpstreamCarriesTCPData(t *testing.T) {
	const target = "example.com"
	user, err := uuid.ParseString(testV2RayID)
	if err != nil {
		t.Fatal(err)
	}
	address, done := listenOnce(t, func(conn net.Conn) error {
		header := append([]byte{0}, user.Bytes()...)
		header = append(header, 0, 1, 1, 187, 2, byte(len(target)))
		header = append(header, target...)
		got := make([]byte, len(header)+4)
		if _, err := io.ReadFull(conn, got); err != nil {
			return err
		}
		if !bytes.Equal(got[:len(header)], header) || string(got[len(header):]) != "ping" {
			return fmt.Errorf("unexpected VLESS TCP request")
		}
		_, err := conn.Write([]byte("\x00\x00pong"))
		return err
	})
	route, ok := parseLink("vless", testV2RayID+"@proxy.example:443")
	if !ok {
		t.Fatal("could not parse VLESS profile")
	}
	tunnel, err := route.dial(t.Context(), address, "proxy.example", target+":443")
	if err != nil {
		t.Fatal(err)
	}
	defer tunnel.Close()
	tunnel.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(tunnel, "ping"); err != nil {
		t.Fatal(err)
	}
	if err := tunnel.(interface{ CloseWrite() error }).CloseWrite(); err != nil {
		t.Fatal(err)
	}
	var reply [4]byte
	if _, err := io.ReadFull(tunnel, reply[:]); err != nil || string(reply[:]) != "pong" {
		t.Fatalf("VLESS reply = %q, error = %v", reply, err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func listenOnce(t *testing.T, handler func(net.Conn) error) (string, <-chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(3 * time.Second))
		done <- handler(conn)
	}()
	return listener.Addr().String(), done
}
