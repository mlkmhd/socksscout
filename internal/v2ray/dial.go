package v2ray

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/mlkmhd/socksscout/internal/endpoint"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xtls/xray-core/app/dispatcher"
	"github.com/xtls/xray-core/app/proxyman"
	_ "github.com/xtls/xray-core/app/proxyman/inbound"
	_ "github.com/xtls/xray-core/app/proxyman/outbound"
	"github.com/xtls/xray-core/common/buf"
	xraylog "github.com/xtls/xray-core/common/log"
	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/common/session"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/features/outbound"
	"github.com/xtls/xray-core/features/routing"
	"github.com/xtls/xray-core/infra/conf"
	"github.com/xtls/xray-core/transport"
)

// One core hosts temporary outbounds. It has no listeners or direct fallback.
var getXray = sync.OnceValues(func() (*core.Instance, error) {
	xraylog.RegisterHandler(discardXrayLogs{})
	instance, err := core.New(&core.Config{App: []*serial.TypedMessage{
		serial.ToTypedMessage(&dispatcher.Config{}),
		serial.ToTypedMessage(&proxyman.InboundConfig{}),
		serial.ToTypedMessage(&proxyman.OutboundConfig{}),
	}})
	if err != nil {
		return nil, err
	}
	if err := instance.Start(); err != nil {
		instance.Close()
		return nil, err
	}
	return instance, nil
})

// Application logs report route health without the embedded core's per-stream debug output.
type discardXrayLogs struct{}

func (discardXrayLogs) Handle(xraylog.Message) {}

var xrayOutboundID atomic.Uint64

func resolveV2RayServer(ctx context.Context, host string) (netip.Addr, error) {
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return netip.Addr{}, err
	}
	for _, ip := range ips {
		if endpoint.PublicIP(ip) {
			return ip.Unmap(), nil
		}
	}
	return netip.Addr{}, errors.New("subscription server has no public address")
}

func (u Endpoint) Connect(ctx context.Context, target string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(u.Address)
	if err != nil {
		return nil, err
	}
	server, err := resolveV2RayServer(ctx, host)
	if err != nil {
		return nil, err
	}
	return u.dial(ctx, net.JoinHostPort(server.String(), port), host, target)
}

func (u Endpoint) dial(ctx context.Context, server, serverHost, target string) (net.Conn, error) {
	destination, err := xnet.ParseDestination("tcp:" + target)
	if err != nil {
		return nil, err
	}
	tag := strconv.FormatUint(xrayOutboundID.Add(1), 10)
	instance, err := getXray()
	if err != nil {
		return nil, err
	}
	config, err := u.xrayOutbound(server, serverHost, tag)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := core.AddOutboundHandler(instance, config); err != nil {
		return nil, errors.New("could not start subscription upstream")
	}
	manager := instance.GetFeature(outbound.ManagerType()).(outbound.Manager)
	handler := manager.GetHandler(tag)
	dispatch := instance.GetFeature(routing.DispatcherType()).(routing.Dispatcher)

	// Separate pipes preserve both TCP half-close and independently set deadlines.
	send, input := net.Pipe()
	receive, output := net.Pipe()
	stream, cancel := context.WithCancel(context.WithoutCancel(ctx))
	stream = session.SetForcedOutboundTagToContext(stream, tag)
	go func() {
		defer cancel()
		defer manager.RemoveHandler(context.Background(), tag)
		defer handler.Close()
		defer input.Close()
		defer output.Close()
		link := &transport.Link{
			Reader: buf.NewReader(input),
			Writer: &xrayLinkWriter{Writer: buf.NewWriter(output), Closer: output},
		}
		dispatch.DispatchLink(stream, destination, link)
	}()
	return &xrayTunnel{Conn: receive, send: send, cancel: cancel}, nil
}

type xrayLinkWriter struct {
	buf.Writer
	io.Closer
}

type xrayTunnel struct {
	net.Conn
	send   net.Conn
	cancel context.CancelFunc
}

func (c *xrayTunnel) Write(p []byte) (int, error) { return c.send.Write(p) }
func (c *xrayTunnel) CloseWrite() error           { return c.send.Close() }
func (c *xrayTunnel) SetWriteDeadline(t time.Time) error {
	return c.send.SetWriteDeadline(t)
}

func (c *xrayTunnel) SetDeadline(t time.Time) error {
	return errors.Join(c.Conn.SetReadDeadline(t), c.SetWriteDeadline(t))
}

func (c *xrayTunnel) Close() error {
	c.cancel()
	return errors.Join(c.Conn.Close(), c.CloseWrite())
}

func (u Endpoint) xrayOutbound(server, serverHost, tag string) (*core.OutboundHandlerConfig, error) {
	p := u.Profile
	host, portText, err := net.SplitHostPort(server)
	if err != nil {
		return nil, err
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return nil, err
	}
	settings := map[string]any{"address": host, "port": port}
	protocol := u.Protocol
	switch protocol {
	case "vless":
		settings["id"], settings["flow"], settings["encryption"] = p.password, p.flow, p.cipher
		if p.cipher == "" {
			settings["encryption"] = "none"
		}
	case "vmess":
		settings["id"], settings["security"] = p.password, p.cipher
	case "trojan":
		settings["password"] = p.password
	case "ss":
		protocol = "shadowsocks"
		settings["method"], settings["password"] = p.cipher, p.password
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return nil, err
	}
	message := json.RawMessage(raw)
	config := conf.OutboundDetourConfig{Protocol: protocol, Tag: tag, Settings: &message, StreamSetting: p.xrayStream(serverHost)}
	outboundConfig, err := config.Build()
	if err != nil {
		return nil, errors.New("invalid subscription upstream configuration")
	}
	return outboundConfig, nil
}

func (p Profile) xrayStream(serverHost string) *conf.StreamConfig {
	network := conf.TransportProtocol(p.transport)
	stream := &conf.StreamConfig{Network: &network, Security: p.security}
	if p.serverName == "" {
		p.serverName = serverHost
	}
	if p.host == "" {
		p.host = p.serverName
	}
	if p.security == "tls" {
		stream.TLSSettings = &conf.TLSConfig{ServerName: p.serverName, Fingerprint: p.fingerprint}
		if p.alpn != "" {
			protocols := conf.StringList(strings.Split(p.alpn, ","))
			stream.TLSSettings.ALPN = &protocols
		}
	}
	switch p.transport {
	case "ws":
		stream.WSSettings = &conf.WebSocketConfig{Host: p.host, Path: p.path}
	case "httpupgrade":
		stream.HTTPUPGRADESettings = &conf.HttpUpgradeConfig{Host: p.host, Path: p.path}
	case "tcp":
		if p.header == "http" {
			header, _ := json.Marshal(map[string]any{
				"type": "http", "request": map[string]any{
					"path": []string{p.path}, "headers": map[string][]string{"Host": {p.host}},
				},
			})
			stream.RAWSettings = &conf.TCPConfig{HeaderConfig: header}
		}
	}
	return stream
}
