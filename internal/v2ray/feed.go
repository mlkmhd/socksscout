package v2ray

import (
	"bufio"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/mlkmhd/socksscout/internal/endpoint"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/xtls/xray-core/common/uuid"
)

type Profile struct {
	password, cipher, flow                  string
	transport, security, header, host, path string
	serverName, fingerprint, alpn           string
}

type Endpoint struct {
	Protocol string
	Address  string
	Profile  Profile
}

// Fingerprint keeps existing CSV route identifiers stable across package moves.
func (p Profile) Fingerprint() string {
	_, fields, _ := strings.Cut(fmt.Sprintf("%#v", p), "{")
	digest := sha256.Sum256([]byte("main.v2rayProfile{" + fields))
	return fmt.Sprintf("%x", digest[:8])
}

func ParseFeed(r io.Reader, protocol string) ([]Endpoint, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 64<<10)
	seen := make(map[Endpoint]bool)
	var routes []Endpoint
	for scanner.Scan() {
		scheme, link, ok := strings.Cut(strings.TrimSpace(scanner.Text()), "://")
		if !ok || scheme != protocol || len(link) > 8192 {
			continue
		}
		route, ok := parseLink(scheme, link)
		if ok && !seen[route] {
			routes = append(routes, route)
			seen[route] = true
		}
	}
	return routes, scanner.Err()
}

func parseLink(scheme, link string) (Endpoint, bool) {
	var profile Profile
	var host, port string
	switch {
	case scheme == "ss":
		host, port, profile = parseShadowsocksLink(link)
	case scheme == "vmess" && !strings.Contains(link, "@"):
		host, port, profile = parseLegacyVMessLink(link)
	default:
		u, err := url.Parse(scheme + "://" + link)
		if err != nil || u.User == nil {
			return Endpoint{}, false
		}
		q, err := url.ParseQuery(u.RawQuery)
		if err != nil {
			return Endpoint{}, false
		}
		host, port = u.Hostname(), u.Port()
		password := u.User.Username()
		if suffix, hasPassword := u.User.Password(); hasPassword {
			if scheme != "trojan" {
				return Endpoint{}, false
			}
			password += ":" + suffix
		}
		profile = Profile{
			password: password, cipher: q.Get("encryption"), flow: q.Get("flow"),
			transport: q.Get("type"), security: q.Get("security"), header: q.Get("headerType"),
			host: q.Get("host"), path: q.Get("path"), alpn: q.Get("alpn"),
			serverName: q.Get("sni"), fingerprint: q.Get("fp"),
		}
		if scheme == "trojan" && profile.security == "" {
			profile.security = "tls"
		}
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 || !endpoint.PublicHost(host) || !profile.valid(scheme) {
		return Endpoint{}, false
	}
	return Endpoint{Protocol: scheme, Address: net.JoinHostPort(host, strconv.FormatUint(number, 10)), Profile: profile}, true
}

func (p *Profile) valid(scheme string) bool {
	if p.password == "" || strings.ContainsAny(p.host+p.path+p.serverName, "\r\n\x00") {
		return false
	}
	switch p.transport {
	case "", "raw":
		p.transport = "tcp"
	case "tcp", "ws", "httpupgrade":
	default:
		return false
	}
	if p.header != "" && p.header != "none" && (p.header != "http" || p.transport != "tcp") {
		return false
	}
	if p.path != "" && !strings.HasPrefix(p.path, "/") {
		return false
	}
	if p.path == "" {
		p.path = "/"
	}
	switch p.security {
	case "", "none", "tls":
	default:
		return false
	}
	switch scheme {
	case "ss":
		return p.cipher != ""
	case "vless", "vmess":
		_, err := uuid.ParseString(p.password)
		return err == nil
	case "trojan":
		return true
	}
	return false
}

func decodeLinkBase64(encoded string) ([]byte, error) {
	encoded = strings.TrimRight(encoded, "=")
	data, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		data, err = base64.RawURLEncoding.DecodeString(encoded)
	}
	return data, err
}

func parseLegacyVMessLink(link string) (string, string, Profile) {
	encoded, _, _ := strings.Cut(link, "#")
	data, err := decodeLinkBase64(encoded)
	if err != nil {
		return "", "", Profile{}
	}
	var v struct {
		Address     string      `json:"add"`
		Port        json.Number `json:"port"`
		ID          string      `json:"id"`
		AlterID     json.Number `json:"aid"`
		Cipher      string      `json:"scy"`
		Transport   string      `json:"net"`
		Security    string      `json:"tls"`
		Header      string      `json:"type"`
		Host        string      `json:"host"`
		Path        string      `json:"path"`
		ServerName  string      `json:"sni"`
		Fingerprint string      `json:"fp"`
		ALPN        string      `json:"alpn"`
	}
	if json.Unmarshal(data, &v) != nil || (v.AlterID != "" && v.AlterID != "0") {
		return "", "", Profile{}
	}
	return v.Address, v.Port.String(), Profile{
		password: v.ID, cipher: v.Cipher, transport: v.Transport, security: v.Security, header: v.Header,
		host: v.Host, path: v.Path, serverName: v.ServerName, fingerprint: v.Fingerprint, alpn: v.ALPN,
	}
}

func parseShadowsocksLink(link string) (string, string, Profile) {
	link, _, _ = strings.Cut(link, "#")
	authority, query, _ := strings.Cut(link, "?")
	q, err := url.ParseQuery(query)
	if err != nil || q.Has("plugin") {
		return "", "", Profile{}
	}
	i := strings.LastIndexByte(authority, '@')
	if i < 0 {
		data, err := decodeLinkBase64(authority)
		if err != nil {
			return "", "", Profile{}
		}
		authority = string(data)
		i = strings.LastIndexByte(authority, '@')
		if i < 0 {
			return "", "", Profile{}
		}
	} else {
		credentials, err := url.PathUnescape(authority[:i])
		if err != nil {
			return "", "", Profile{}
		}
		server := authority[i+1:]
		authority = credentials + "@" + server
		i = len(credentials)
	}
	credentials := authority[:i]
	if !strings.Contains(credentials, ":") {
		data, err := decodeLinkBase64(credentials)
		if err != nil {
			return "", "", Profile{}
		}
		credentials = string(data)
	}
	cipher, password, _ := strings.Cut(credentials, ":")
	host, port, _ := net.SplitHostPort(strings.TrimSuffix(authority[i+1:], "/"))
	return host, port, Profile{password: password, cipher: cipher}
}
