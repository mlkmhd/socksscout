package proxy

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"github.com/mlkmhd/socksscout/internal/endpoint"
	"io"
	"net"
	"net/netip"
	"strconv"
	"time"
)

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
	if err != nil || port == 0 || !endpoint.PublicHost(host) {
		writeSocksReply(client, 2)
		return
	}
	setupCtx, cancel := context.WithTimeout(ctx, clientSetupTimeout)
	defer cancel()
	client.SetDeadline(time.Now().Add(clientSetupTimeout + 2*time.Second))
	remote, err := pool.connectForClient(setupCtx, net.JoinHostPort(host, strconv.Itoa(int(port))))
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
	pipe(client, remote)
}
