package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
)

type Config struct {
	ListenAddr string
	LogLevel   slog.Level
	LogFormat  string
	// DatabaseURL is a Postgres connection string; empty means in-memory storage.
	DatabaseURL string
}

const defaultListenAddr = ":8080"

// Load reads configuration through getenv and reports every invalid variable in one error.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{ListenAddr: defaultListenAddr, LogFormat: "text"}
	var errs []error

	if v := getenv("LISTEN_ADDR"); v != "" {
		if _, _, err := net.SplitHostPort(v); err != nil {
			errs = append(errs, fmt.Errorf("LISTEN_ADDR must be host:port such as :8080 (see README): %w", err))
		}
		cfg.ListenAddr = v
	}
	if v := getenv("LOG_LEVEL"); v != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error (see README): %w", err))
		}
	}
	if v := getenv("LOG_FORMAT"); v != "" {
		if v != "text" && v != "json" {
			errs = append(errs, fmt.Errorf("LOG_FORMAT must be text or json (see README)"))
		}
		cfg.LogFormat = v
	}
	cfg.DatabaseURL = getenv("DATABASE_URL")
	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
