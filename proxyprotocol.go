package main

import (
	"encoding/binary"
	"fmt"
	"net"
)

func createProxyHeader(version int, clientAddr, serverAddr *net.TCPAddr) ([]byte, error) {
	srcIP := clientAddr.IP
	dstIP := serverAddr.IP

	src4 := srcIP.To4()
	dst4 := dstIP.To4()

	if (src4 == nil) != (dst4 == nil) {
		return nil, fmt.Errorf("PROXY protocol requires matching address families")
	}

	if version == 1 {
		protocol := "TCP6"
		if src4 != nil {
			protocol = "TCP4"
		}

		header := fmt.Sprintf(
			"PROXY %s %s %s %d %d\r\n",
			protocol,
			srcIP,
			dstIP,
			clientAddr.Port,
			serverAddr.Port,
		)

		return []byte(header), nil
	}

	if version == 2 {
		clientPort := clientAddr.Port
		serverPort := serverAddr.Port
		if clientPort < 0 || clientPort > 65535 || serverPort < 0 || serverPort > 65535 {
			return nil, fmt.Errorf("port out of range")
		}

		header := []byte{
			0x0d, 0x0a, 0x0d, 0x0a,
			0x00, 0x0d, 0x0a, 0x51,
			0x55, 0x49, 0x54, 0x0a,
			0x21,
		}

		if src4 != nil {
			header = append(header, 0x11, 0x00, 0x0c)
			header = append(header, src4...)
			header = append(header, dst4...)
		} else {
			src16 := srcIP.To16()
			dst16 := dstIP.To16()

			header = append(header, 0x21, 0x00, 0x24)
			header = append(header, src16...)
			header = append(header, dst16...)
		}

		var ports [4]byte
		binary.BigEndian.PutUint16(ports[0:2], uint16(clientPort))
		binary.BigEndian.PutUint16(ports[2:4], uint16(serverPort))

		header = append(header, ports[:]...)

		return header, nil
	}

	return make([]byte, 0), nil
}
