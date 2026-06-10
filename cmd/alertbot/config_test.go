package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "alertbot-*.toml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return f.Name()
}

func TestLoadConfig_Valid(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "check"
type = "http"
schedule = "0 * * * *"
url = "https://example.com"

[[triggers]]
name = "backup-fresh"
type = "file"
schedule = "0 0 * * *"
path = "/var/backups/db.dump"
max_age = "48h"
`)
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Triggers) != 2 {
		t.Errorf("expected 2 triggers, got %d", len(cfg.Triggers))
	}
}

func TestLoadConfig_DuplicateName(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "x"
type = "http"
schedule = "0 * * * *"
url = "https://a.com"

[[triggers]]
name = "x"
type = "http"
schedule = "0 * * * *"
url = "https://b.com"
`)
	_, err := loadConfig(path)
	if err == nil {
		t.Fatal("expected error for duplicate trigger name")
	}
}

func TestLoadConfig_MissingSchedule(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "x"
type = "http"
url = "https://example.com"
`)
	_, err := loadConfig(path)
	if err == nil {
		t.Fatal("expected error for trigger without schedule")
	}
}

func TestLoadConfig_UnknownType(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "x"
type = "webhook"
schedule = "0 * * * *"
`)
	_, err := loadConfig(path)
	if err == nil {
		t.Fatal("expected error for unknown trigger type")
	}
}

func TestLoadConfig_CronTypeRemoved(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "x"
type = "cron"
schedule = "0 * * * *"
`)
	_, err := loadConfig(path)
	if err == nil {
		t.Fatal("expected error for removed cron trigger type")
	}
}

func TestLoadConfig_FileNotFound(t *testing.T) {
	_, err := loadConfig(filepath.Join(t.TempDir(), "missing.toml"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestBuildRules(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "endpoint"
type = "http"
schedule = "*/5 * * * *"
url = "https://example.com"

[[triggers]]
name = "backup-fresh"
type = "file"
schedule = "0 6 * * *"
path = "/var/backups/db.dump"
max_age = "48h"
`)
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	rules, err := buildRules(cfg)
	if err != nil {
		t.Fatalf("buildRules: %v", err)
	}
	if len(rules) != 2 {
		t.Errorf("expected 2 rules, got %d", len(rules))
	}
}

func TestBuildRules_InvalidSchedule(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "x"
type = "http"
schedule = "every now and then"
url = "https://example.com"
`)
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if _, err := buildRules(cfg); err == nil {
		t.Fatal("expected error for invalid schedule")
	}
}

func TestBuildRules_S3File(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "backup-fresh"
type = "file"
schedule = "0 0 * * *"
path = "s3://my-bucket/backups/db.dump"
max_age = "48h"
`)
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if _, err := buildRules(cfg); err != nil {
		t.Fatalf("buildRules: %v", err)
	}
}

func TestBuildRules_S3FileWithOptions(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "backup-fresh"
type = "file"
schedule = "0 0 * * *"
path = "s3://my-bucket/backups/db.dump"
max_age = "48h"

[triggers.s3]
access_key = "minioadmin"
secret_key = "minioadmin"
endpoint = "http://localhost:9000"
`)
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if _, err := buildRules(cfg); err != nil {
		t.Fatalf("buildRules: %v", err)
	}
}

func TestBuildRules_S3FilePartialCredentials(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "backup-fresh"
type = "file"
schedule = "0 0 * * *"
path = "s3://my-bucket/backups/db.dump"
max_age = "48h"

[triggers.s3]
access_key = "key-without-secret"
`)
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if _, err := buildRules(cfg); err == nil {
		t.Fatal("expected error for access_key without secret_key")
	}
}

func TestBuildRules_S3FileInvalidPath(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "backup-fresh"
type = "file"
schedule = "0 0 * * *"
path = "s3://only-a-bucket"
max_age = "48h"
`)
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if _, err := buildRules(cfg); err == nil {
		t.Fatal("expected error for s3 path without key")
	}
}

func TestBuildRules_FileMissingMaxAge(t *testing.T) {
	path := writeConfig(t, `
[channels.stdout]
enabled = true

[[triggers]]
name = "backup-fresh"
type = "file"
schedule = "0 0 * * *"
path = "/var/backups/db.dump"
`)
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if _, err := buildRules(cfg); err == nil {
		t.Fatal("expected error for file trigger without max_age")
	}
}
