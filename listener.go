package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"time"
)

func listen(conn net.Conn) {
	defer conn.Close()

	configMu.RLock()
	cfg := config
	routeKeys := keys
	configMu.RUnlock()

	var sizeBytes [5]byte

	if err := conn.SetReadDeadline(time.Now().Add(30 * time.Second)); err != nil {
		return
	}

	n, err := io.ReadFull(conn, sizeBytes[:1])
	if handleError(err) {
		return
	}

	for sizeBytes[n-1]&0b10000000 != 0 && n < 5 {
		_, err = io.ReadFull(conn, sizeBytes[n:n+1])
		if handleError(err) {
			return
		}
		n++
	}

	offset := 0
	size, _, err := readVarInt(sizeBytes[:n], &offset)
	if handleError(err) || size < 0 || size > 2*1024*1024 {
		return
	}

	packet := make([]byte, int(size))
	_, err = io.ReadFull(conn, packet)
	if handleError(err) {
		return
	}

	offset = 0
	_, _, err = readVarInt(packet, &offset)
	if handleError(err) {
		return
	}

	_, _, err = readVarInt(packet, &offset)
	if handleError(err) {
		return
	}

	addrLen, _, err := readVarInt(packet, &offset)
	if handleError(err) {
		return
	}
	if addrLen < 0 || int(addrLen) > len(packet)-offset {
		return
	}
	host, _, _ := strings.Cut(strings.ToLower(string(packet[offset:offset+int(addrLen)])), "?")
	offset += int(addrLen)

	if offset+2 > len(packet) {
		return
	}
	port := binary.BigEndian.Uint16(packet[offset : offset+2])
	offset += 2

	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		return
	}

	for _, src := range routeKeys {
		dst := cfg.Routes[src]
		jHost, jPort, err := net.SplitHostPort(src)
		if err != nil {
			jHost, jPort, err = net.SplitHostPort(fmt.Sprintf("%s:%d", src, cfg.Port))
		}
		jHost = strings.ToLower(jHost)

		var match bool
		if after, ok := strings.CutPrefix(jHost, "."); ok {
			match = host == after
		} else {
			match = host == jHost || strings.HasSuffix(host, "."+jHost)
		}
		if match && (jPort == "pass" || fmt.Sprintf("%d", port) == jPort) {
			if jPort == "pass" {
				if err := forward(conn, net.JoinHostPort(dst.Destination, fmt.Sprintf("%d", port)), dst.ProxyProtocol, append(sizeBytes[:n], packet...)); err != nil {
					return
				}
			} else {
				if err := forward(conn, dst.Destination, dst.ProxyProtocol, append(sizeBytes[:n], packet...)); err != nil {
					return
				}
			}
			return
		}
	}
}

func handleError(err error) bool {
	if err != nil {
		slog.Debug(err.Error())
		return true
	}
	return false
}
