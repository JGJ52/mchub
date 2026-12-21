package main

import (
	"log/slog"
	"net"
	"os"
	"sort"
	"strconv"

	"gopkg.in/yaml.v3"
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

func main() {
	data, err := os.ReadFile("config.yml")
	if err != nil {
		panic(err)
	}
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		panic(err)
	}

	for src := range config.Routes {
		keys = append(keys, src)
	}

	sort.Slice(keys, func(i, j int) bool {
		return config.Routes[keys[i]].Priority < config.Routes[keys[j]].Priority
	})

	addr := net.JoinHostPort(
		orElse(config.Host, "::"),
		strconv.Itoa(int(orElse(config.Port, 25565))),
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
