package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const testDatabaseURL = "postgres://user:secret@localhost:5432/gatelog"

func fakeEnv(vars map[string]string) func(string) string {
	return func(key string) string {
		return vars[key]
	}
}

func TestSetupLogsConfigurationAsJSON(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	_, _, err := setup(fakeEnv(map[string]string{
		"GATELOG_DATABASE_URL": testDatabaseURL,
	}), &out)

	if err != nil {
		t.Fatalf("setup returned error: %v", err)
	}

	var entry map[string]any
	if err := json.Unmarshal(out.Bytes(), &entry); err != nil {
		t.Fatalf("output is not one JSON log line: %v\n%s", err, out.String())
	}

	want := map[string]string{
		"level":      "INFO",
		"msg":        "configuration loaded",
		"http_addr":  ":8080",
		"log_level":  "INFO",
		"log_format": "json",
	}
	for key, value := range want {
		if entry[key] != value {
			t.Errorf("%s = %v, want %q", key, entry[key], value)
		}
	}
}

func TestSetupUsesTextFormat(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	_, _, err := setup(fakeEnv(map[string]string{
		"GATELOG_DATABASE_URL": testDatabaseURL,
		"GATELOG_LOG_FORMAT":   "text",
	}), &out)

	if err != nil {
		t.Fatalf("setup returned error: %v", err)
	}

	if !strings.Contains(out.String(), `msg="configuration loaded"`) {
		t.Errorf("output is not in text format:\n%s", out.String())
	}
}

func TestSetupNeverLogsTheDatabaseURL(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	_, _, err := setup(fakeEnv(map[string]string{
		"GATELOG_DATABASE_URL": testDatabaseURL,
		"GATELOG_LOG_LEVEL":    "debug",
	}), &out)

	if err != nil {
		t.Fatalf("setup returned error: %v", err)
	}

	if strings.Contains(out.String(), "secret") {
		t.Errorf("log output contains the database password:\n%s", out.String())
	}
}

func TestSetupRespectsLogLevel(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	_, _, err := setup(fakeEnv(map[string]string{
		"GATELOG_DATABASE_URL": testDatabaseURL,
		"GATELOG_LOG_LEVEL":    "warn",
	}), &out)

	if err != nil {
		t.Fatalf("setup returned error: %v", err)
	}

	if out.Len() != 0 {
		t.Errorf("info message logged at warn level:\n%s", out.String())
	}
}

func TestRunRejectsInvalidConfiguration(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	err := run(fakeEnv(map[string]string{}), &out)

	if err == nil {
		t.Fatal("run succeeded, want an error")
	}

	if !strings.Contains(err.Error(), "GATELOG_DATABASE_URL is required") {
		t.Errorf("error %q does not explain the problem", err)
	}

	if out.Len() != 0 {
		t.Errorf("something was logged before the configuration was valid:\n%s", out.String())
	}
}

func TestNewHTTPServer(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	cfg, logger, err := setup(fakeEnv(map[string]string{
		"GATELOG_DATABASE_URL": testDatabaseURL,
		"PORT":                 "10000",
	}), &out)

	if err != nil {
		t.Fatalf("setup returned error: %v", err)
	}

	srv := newHTTPServer(cfg, logger)

	if srv.Addr != ":10000" {
		t.Errorf("Addr = %q, want %q", srv.Addr, ":10000")
	}

	if srv.ReadHeaderTimeout <= 0 || srv.ReadTimeout <= 0 || srv.WriteTimeout <= 0 || srv.IdleTimeout <= 0 {
		t.Errorf("every timeout must be set: %+v", srv)
	}

	if srv.Handler == nil {
		t.Error("Handler is nil")
	}
}
