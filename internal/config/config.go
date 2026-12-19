package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"
)

type Config struct {
	DatabaseURL string
	HTTPAddr    string
	LogLevel    slog.Level
	LogFormat   string
}

const (
	envDatabaseURL = "GATELOG_DATABASE_URL"
	envHTTPAddr    = "GATELOG_HTTP_ADDR"
	envPort        = "PORT"
	envLogLevel    = "GATELOG_LOG_LEVEL"
	envLogFormat   = "GATELOG_LOG_FORMAT"

	defaultHTTPAddr = ":8080"
)

func Load(getenv func(string) string) (Config, error) {
	var errs []error

	cfg := Config{
		DatabaseURL: strings.TrimSpace(getenv(envDatabaseURL)),
		LogFormat:   "json",
	}

	if cfg.DatabaseURL == "" {
		errs = append(errs, fmt.Errorf("%s is required", envDatabaseURL))
	}

	addr, err := httpAddr(getenv)
	if err != nil {
		errs = append(errs, err)
	} else {
		cfg.HTTPAddr = addr
	}

	if v := strings.TrimSpace(getenv(envLogLevel)); v != "" {
		level, ok := parseLogLevel(v)
		if !ok {
			errs = append(errs, fmt.Errorf(
				"%s: %q is not one of debug, info, warn, error",
				envLogLevel,
				v,
			))
		} else {
			cfg.LogLevel = level
		}
	}

	if v := strings.ToLower(strings.TrimSpace(getenv(envLogFormat))); v != "" {
		if v != "json" && v != "text" {
			errs = append(errs, fmt.Errorf(
				"%s: %q is not one of json, text",
				envLogFormat,
				v,
			))
		} else {
			cfg.LogFormat = v
		}
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}

	return cfg, nil
}

func httpAddr(getenv func(string) string) (string, error) {
	if v := strings.TrimSpace(getenv(envHTTPAddr)); v != "" {
		host, portText, err := net.SplitHostPort(v)
		if err != nil {
			return "", fmt.Errorf("%s: %q is not a valid host:port address", envHTTPAddr, v)
		}

		port, ok := parsePort(portText)
		if !ok {
			return "", fmt.Errorf("%s: %q does not have a valid TCP port (1-65535)", envHTTPAddr, v)
		}

		return net.JoinHostPort(host, strconv.Itoa(port)), nil
	}

	if v := strings.TrimSpace(getenv(envPort)); v != "" {
		port, ok := parsePort(v)
		if !ok {
			return "", fmt.Errorf("%s: %q is not a valid TCP port (1-65535)", envPort, v)
		}

		return net.JoinHostPort("", strconv.Itoa(port)), nil
	}

	return defaultHTTPAddr, nil
}

func parsePort(s string) (int, bool) {
	port, err := strconv.Atoi(s)
	if err != nil || port < 1 || port > 65535 {
		return 0, false
	}

	return port, true
}

func parseLogLevel(s string) (slog.Level, bool) {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug, true
	case "info":
		return slog.LevelInfo, true
	case "warn":
		return slog.LevelWarn, true
	case "error":
		return slog.LevelError, true
	default:
		return 0, false
	}
}
