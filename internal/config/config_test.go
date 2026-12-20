package config

import (
	"log/slog"
	"strings"
	"testing"
)

const testDatabaseURL = "postgres://localhost:5432/gatelog"

func fakeEnv(vars map[string]string) func(string) string {
	return func(key string) string {
		return vars[key]
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := Load(fakeEnv(map[string]string{
		"GATELOG_DATABASE_URL": testDatabaseURL,
	}))

	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.DatabaseURL != testDatabaseURL {
		t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, testDatabaseURL)
	}

	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, ":8080")
	}

	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, want %v", cfg.LogLevel, slog.LevelInfo)
	}

	if cfg.LogFormat != "json" {
		t.Errorf("LogFormat = %q, want %q", cfg.LogFormat, "json")
	}
}

func TestLoadHTTPAddr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		httpAddr string
		port     string
		want     string
	}{
		{
			name: "default when nothing is set",
			want: ":8080",
		},
		{
			name: "PORT from hosting platform",
			port: "10000",
			want: ":10000",
		},
		{
			name:     "explicit address",
			httpAddr: "127.0.0.1:9000",
			want:     "127.0.0.1:9000",
		},
		{
			name:     "explicit address with hostname",
			httpAddr: "localhost:9000",
			want:     "localhost:9000",
		},
		{
			name:     "explicit IPv6 address",
			httpAddr: "[::1]:9000",
			want:     "[::1]:9000",
		},
		{
			name:     "explicit address on all interfaces",
			httpAddr: ":9000",
			want:     ":9000",
		},
		{
			name:     "explicit address wins over PORT",
			httpAddr: "127.0.0.1:9000",
			port:     "10000",
			want:     "127.0.0.1:9000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg, err := Load(fakeEnv(map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"GATELOG_HTTP_ADDR":    tt.httpAddr,
				"PORT":                 tt.port,
			}))

			if err != nil {
				t.Fatalf("Load returned error: %v", err)
			}

			if cfg.HTTPAddr != tt.want {
				t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, tt.want)
			}
		})
	}
}

func TestLoadLogSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		level      string
		format     string
		wantLevel  slog.Level
		wantFormat string
	}{
		{
			name:       "lowercase",
			level:      "debug",
			format:     "text",
			wantLevel:  slog.LevelDebug,
			wantFormat: "text",
		},
		{
			name:       "mixed case and spaces",
			level:      " WARN ",
			format:     " Text ",
			wantLevel:  slog.LevelWarn,
			wantFormat: "text",
		},
		{
			name:       "explicit info level",
			level:      "INFO",
			format:     "json",
			wantLevel:  slog.LevelInfo,
			wantFormat: "json",
		},
		{
			name:       "error level and json format",
			level:      "error",
			format:     "json",
			wantLevel:  slog.LevelError,
			wantFormat: "json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg, err := Load(fakeEnv(map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"GATELOG_LOG_LEVEL":    tt.level,
				"GATELOG_LOG_FORMAT":   tt.format,
			}))

			if err != nil {
				t.Fatalf("Load returned error: %v", err)
			}

			if cfg.LogLevel != tt.wantLevel {
				t.Errorf("LogLevel = %v, want %v", cfg.LogLevel, tt.wantLevel)
			}

			if cfg.LogFormat != tt.wantFormat {
				t.Errorf("LogFormat = %q, want %q", cfg.LogFormat, tt.wantFormat)
			}
		})
	}
}

func TestLoadRejectsInvalidSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		vars     map[string]string
		wantErrs []string
	}{
		{
			name:     "missing database URL",
			vars:     map[string]string{},
			wantErrs: []string{"GATELOG_DATABASE_URL is required"},
		},
		{
			name: "blank database URL",
			vars: map[string]string{
				"GATELOG_DATABASE_URL": "   ",
			},
			wantErrs: []string{"GATELOG_DATABASE_URL is required"},
		},
		{
			name: "HTTP address without a port",
			vars: map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"GATELOG_HTTP_ADDR":    "8080",
			},
			wantErrs: []string{`GATELOG_HTTP_ADDR: "8080"`},
		},
		{
			name: "HTTP address with a port out of range",
			vars: map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"GATELOG_HTTP_ADDR":    "127.0.0.1:65536",
			},
			wantErrs: []string{`GATELOG_HTTP_ADDR: "127.0.0.1:65536"`},
		},
		{
			name: "HTTP address with a named port",
			vars: map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"GATELOG_HTTP_ADDR":    "localhost:http",
			},
			wantErrs: []string{`GATELOG_HTTP_ADDR: "localhost:http"`},
		},
		{
			name: "non-numeric PORT",
			vars: map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"PORT":                 "invalid",
			},
			wantErrs: []string{`PORT: "invalid"`},
		},
		{
			name: "PORT out of range",
			vars: map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"PORT":                 "65536",
			},
			wantErrs: []string{`PORT: "65536"`},
		},
		{
			name: "zero PORT",
			vars: map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"PORT":                 "0",
			},
			wantErrs: []string{`PORT: "0"`},
		},
		{
			name: "unknown log level",
			vars: map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"GATELOG_LOG_LEVEL":    "loud",
			},
			wantErrs: []string{`GATELOG_LOG_LEVEL: "loud"`},
		},
		{
			name: "log level with an offset",
			vars: map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"GATELOG_LOG_LEVEL":    "info+2",
			},
			wantErrs: []string{`GATELOG_LOG_LEVEL: "info+2"`},
		},
		{
			name: "unknown log format",
			vars: map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"GATELOG_LOG_FORMAT":   "xml",
			},
			wantErrs: []string{`GATELOG_LOG_FORMAT: "xml"`},
		},
		{
			name: "every problem reported at once",
			vars: map[string]string{
				"PORT":               "invalid",
				"GATELOG_LOG_LEVEL":  "loud",
				"GATELOG_LOG_FORMAT": "xml",
			},
			wantErrs: []string{
				"GATELOG_DATABASE_URL is required",
				`PORT: "invalid"`,
				`GATELOG_LOG_LEVEL: "loud"`,
				`GATELOG_LOG_FORMAT: "xml"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg, err := Load(fakeEnv(tt.vars))

			if err == nil {
				t.Fatal("Load succeeded, want an error")
			}

			if cfg != (Config{}) {
				t.Errorf("Load returned %+v with an error, want zero Config", cfg)
			}

			for _, want := range tt.wantErrs {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
		})
	}
}
