package config

import (
	"log/slog"
	"strings"
	"testing"
)

const testDatabaseURL = "postgres://localhost:5432/gatelog"

func fakeEnv(vars map[string]string) func (string) string {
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
		t.Fatalf("Load returns error: %q", err)
	}

	if cfg.DatabaseURL != testDatabaseURL {
		t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, testDatabaseURL)
	}

	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HttpAddr = %q, want %q", cfg.HTTPAddr, ":8080")
	}

	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, want %v", cfg.LogLevel, slog.LevelInfo)
	}

	if cfg.LogFormat != "json" {
		t.Errorf("LogInfo = %q, want %q", cfg.LogFormat, "json")
	}
}

func TestLoadHttpAdrr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		httpAdrr string
		port    string
		want     string
	} {
		{name: "default when nothing is set", want: ":8080"},
		{name: "PORT from the hoting pltform", port: "10000", want: ":10000"},
		{name: "explicit address", httpAdrr: "127.0.0.1:9000", want: "127.0.0.1:9000"},
		{name: "explicit address wins over PORT", httpAdrr: "127.0.0.1:9000", port: "10000", want: "127.0.0.1:9000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg, err := Load(fakeEnv(map[string]string{
				"GATELOG_DATABASE_URL": testDatabaseURL,
				"GATELOG_HTTP_ADDR"   : tt.httpAdrr,
				"GATELOG_PORT"        : tt.port,
			}))

			if  err != nil {
				t.Fatalf("Load returned error: %v", err)
			}

			if cfg.HTTPAddr != tt.httpAdrr {
				t.Errorf("HttpAddr = %q, want %q", cfg.HTTPAddr, tt.want)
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
		{name: "lowercase", level: "debug", format: "text", wantLevel: slog.LevelDebug, wantFormat: "text"},
		{name: "mixed case and spaces", level: " WARN ", format: " Text ", wantLevel: slog.LevelWarn, wantFormat: "text"},
		{name: "error level, json format", level: "error", format: "json", wantLevel: slog.LevelError, wantFormat: "json"},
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
			name:     "blank database URL",
			vars:     map[string]string{"GATELOG_DATABASE_URL": "   "},
			wantErrs: []string{"GATELOG_DATABASE_URL is required"},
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
				"GATELOG_LOG_LEVEL":  "loud",
				"GATELOG_LOG_FORMAT": "xml",
			},
			wantErrs: []string{
				"GATELOG_DATABASE_URL is required",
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
				t.Errorf("Load returned %+v with an error, want the zero Config", cfg)
			}
			for _, want := range tt.wantErrs {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
		})
	}
}