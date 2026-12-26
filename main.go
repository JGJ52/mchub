package main

import (
	"log/slog"
	"net"
	"strconv"
	"sync"
)

type Config struct {
	Host   string           `yaml:"host"`
	Port   uint16           `yaml:"port"`
	Routes map[string]Route `yaml:"routes"`
}

type Route struct {
	Destination   string `yaml:"dest"`
	ProxyProtocol int    `yaml:"ppv"`
	Priority      int    `yaml:"priority"`
}

var config Config
var keys []string
var configMu sync.RWMutex

func main() {
	if err := loadConfig(); err != nil {
		panic(err)
	}

	go watchConfig()

	configMu.RLock()
	host := config.Host
	port := config.Port
	configMu.RUnlock()

	addr := net.JoinHostPort(
		orElse(host, "::"),
		strconv.Itoa(int(orElse(port, 25565))),
	)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer ln.Close()
	slog.Info("mchub bound on " + addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}

		go listen(conn)
	}
}

func orElse[T comparable](value, fallback T) T {
	var zero T
	if value == zero {
		return fallback
	}
	return value
}
