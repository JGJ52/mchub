package main

import (
	"log/slog"
	"os"
	"sort"

	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"
)

func loadConfig() error {
	data, err := os.ReadFile("config.yml")
	if err != nil {
		return err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return err
	}

	newKeys := make([]string, 0, len(cfg.Routes))
	for src := range cfg.Routes {
		newKeys = append(newKeys, src)
	}

	sort.Slice(newKeys, func(i, j int) bool {
		return cfg.Routes[newKeys[i]].Priority < cfg.Routes[newKeys[j]].Priority
	})

	configMu.Lock()
	config = cfg
	keys = newKeys
	configMu.Unlock()

	return nil
}

func watchConfig() {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		panic(err)
	}
	defer watcher.Close()

	if err := watcher.Add("./config.yml"); err != nil {
		panic(err)
	}

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}

			if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) || event.Has(fsnotify.Rename) {
				if err := loadConfig(); err != nil {
					slog.Error("failed to reload config", "error", err)
					continue
				}

				slog.Info("configuration reloaded")
			}

		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			slog.Error("config watcher error", "error", err)
		}
	}
}
