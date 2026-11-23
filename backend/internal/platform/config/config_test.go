package config

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

const secretURL = "postgres://app:s3cr3t-pass@db:5432/facturacion?sslmode=disable"

func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", secretURL)
	t.Setenv("HTTP_PORT", "")
	t.Setenv("S3_ENDPOINT", "http://storage:9000")
}

func TestLoadRejectsMissingDatabaseURL(t *testing.T) {
	setValidEnv(t)
	t.Setenv("DATABASE_URL", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error for missing DATABASE_URL")
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("error must name DATABASE_URL, got %q", err)
	}
	for _, other := range []string{"HTTP_PORT", "S3_ENDPOINT"} {
		if strings.Contains(err.Error(), other) {
			t.Fatalf("error must mention DATABASE_URL only, got %q", err)
		}
	}
}

func TestLoadRejectsInvalidDatabaseURLWithoutLeakingIt(t *testing.T) {
	setValidEnv(t)
	t.Setenv("DATABASE_URL", "mysql://app:s3cr3t-pass@db/facturacion")

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error for a non-PostgreSQL URL")
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") || strings.Contains(err.Error(), "s3cr3t-pass") {
		t.Fatalf("error must name the variable and hide its value, got %q", err)
	}
}

func TestLoadRejectsInvalidHTTPPort(t *testing.T) {
	for _, port := range []string{"0", "70000", "abc"} {
		setValidEnv(t)
		t.Setenv("HTTP_PORT", port)
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "HTTP_PORT") {
			t.Fatalf("HTTP_PORT=%q: want HTTP_PORT error, got %v", port, err)
		}
	}
}

func TestLoadRejectsInvalidS3Endpoint(t *testing.T) {
	setValidEnv(t)
	t.Setenv("S3_ENDPOINT", "storage:9000")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "S3_ENDPOINT") {
		t.Fatalf("want S3_ENDPOINT error, got %v", err)
	}
}

func TestLoadAppliesDefaultsAndKeepsDatabaseURL(t *testing.T) {
	setValidEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q, want :8080", cfg.HTTPAddr)
	}
	if cfg.DatabaseURL.Reveal() != secretURL {
		t.Fatal("DatabaseURL must keep the configured value for the database driver")
	}
}

func TestConfigNeverPrintsDatabaseURL(t *testing.T) {
	setValidEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var logs bytes.Buffer
	slog.New(slog.NewJSONHandler(&logs, nil)).Info("config", "config", cfg, "db", cfg.DatabaseURL)
	outputs := []string{
		fmt.Sprintf("%v", cfg), fmt.Sprintf("%+v", cfg), fmt.Sprintf("%#v", cfg),
		fmt.Sprint(cfg.DatabaseURL), logs.String(),
	}
	for _, out := range outputs {
		if strings.Contains(out, "s3cr3t-pass") {
			t.Fatalf("secret leaked in %q", out)
		}
	}
}
