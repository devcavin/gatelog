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
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			errs = append(errs, fmt.Errorf(
				"%s: %q is not one of debug, info, warn, error",
				envLogLevel,
				v,
			))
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
		return v, nil
	}

	if v := strings.TrimSpace(getenv(envPort)); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil || port < 1 || port > 65535 {
			return "", fmt.Errorf("%s must be a valid TCP port", envPort)
		}

		return net.JoinHostPort("", strconv.Itoa(port)), nil
	}

	return defaultHTTPAddr, nil
}
