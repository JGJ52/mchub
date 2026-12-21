package main

import (
	"io"
	"net"
)

func forward(clientConn net.Conn, serverAddr string, version int, handshake []byte) error {
	defer func() { _ = clientConn.Close() }()

	network := "tcp6"
	if clientConn.RemoteAddr().(*net.TCPAddr).IP.To4() != nil {
		network = "tcp4"
	}

	serverConn, err := net.Dial(network, serverAddr)
	if err != nil {
		return err
	}
	defer func() { _ = serverConn.Close() }()

	clientTCP := clientConn.RemoteAddr().(*net.TCPAddr)
	serverTCP := serverConn.LocalAddr().(*net.TCPAddr)

	header, err := createProxyHeader(version, clientTCP, serverTCP)
	if err != nil {
		return err
	}

	n, err := serverConn.Write(header)
	if err != nil {
		return err
	}
	if n != len(header) {
		return io.ErrShortWrite
	}
	if _, err := serverConn.Write(handshake); err != nil {
		return err
	}

	errCh := make(chan error, 2)

	go func() {
		_, err := io.Copy(serverConn, clientConn)
		_ = serverConn.(*net.TCPConn).CloseWrite()
		errCh <- err
	}()

	go func() {
		_, err := io.Copy(clientConn, serverConn)
		_ = clientConn.(*net.TCPConn).CloseWrite()
		errCh <- err
	}()

	err = <-errCh
	if err != nil {
		_ = clientConn.Close()
		_ = serverConn.Close()
	}

	err2 := <-errCh
	if err != nil {
		return err
	}

	return err2
}
