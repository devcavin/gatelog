package config

import (
	"fmt"
	"log/slog"
	"strings"
)

type Config struct {
	DatabaseURL string
	HTTPAddr    string
	LogLevel    slog.Level
	LogFormat   string
}

const (
	envDatabaseURL  = "GATELOG_DATABASE_URL"
	envHTTPAddr	    = "GATELOG_HTTP_ADDR"
	envPort		    = "PORT"
	envLogLevel     = "GATELOG_LOG_LEVEL"
	envLogFormat    = "GATELOG_LOG_FORMAT"

	defaultHttpAddr = ":8080"
)

func Load(getenv func(string) string) (Config, error) {
	var errs []error

	cfg := Config{
		DatabaseURL: strings.TrimSpace(getenv(envDatabaseURL)),
		HTTPAddr:    httpAddr(getenv),
		LogFormat: "json",
	}

	if cfg.DatabaseURL == "" {
		errs = append(errs, fmt.Errorf("%s is required", envDatabaseURL))
	}

	if v := strings.TrimSpace(getenv(envLogLevel)); v != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			errs = append(errs, fmt.Errorf("%s: %q is not one of debug, info, warn, error", envLogLevel, v))
		}
	}

	if v := strings.ToLower(getenv(strings.TrimSpace(envLogFormat))); v != "" {
		if v != "json" && v != "text" {
			errs = append(errs, fmt.Errorf("%s: %q is not one of json, text", envLogLevel, v))
		} else {
			cfg.LogFormat = v
		}
	}

	return cfg, nil
}

func httpAddr(getenv func (string) string) string {
	if v := strings.TrimSpace(getenv(envHTTPAddr)); v != "" {
		return v
	}

	if v := strings.TrimSpace(getenv(envPort)); v != "" {
		return v
	}

	return defaultHttpAddr
}