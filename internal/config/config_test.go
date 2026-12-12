package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ReidMason/toolshed/internal/config"
	"github.com/ReidMason/toolshed/internal/tools/files"
)

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestListenAddrDefaultsToPort8080(t *testing.T) {
	cfg, err := config.Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != ":8080" {
		t.Fatalf("ListenAddr = %q", cfg.ListenAddr)
	}
}

func TestListenAddrComesFromEnvironment(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{"LISTEN_ADDR": "127.0.0.1:9000"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != "127.0.0.1:9000" {
		t.Fatalf("ListenAddr = %q", cfg.ListenAddr)
	}
}

func TestInvalidVariablesAreAllReportedTogether(t *testing.T) {
	_, err := config.Load(env(map[string]string{
		"LISTEN_ADDR": "not-an-address",
		"LOG_LEVEL":   "loud",
		"LOG_FORMAT":  "xml",
	}))
	if err == nil {
		t.Fatal("expected error")
	}
	for _, name := range []string{"LISTEN_ADDR", "LOG_LEVEL", "LOG_FORMAT"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not mention %s", err, name)
		}
	}
}

func TestLogSettingsAreOptional(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{"LOG_LEVEL": "debug", "LOG_FORMAT": "json"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel.String() != "DEBUG" || cfg.LogFormat != "json" {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestDatabaseURLIsOptionalAndComesFromEnvironment(t *testing.T) {
	cfg, err := config.Load(env(nil))
	if err != nil || cfg.DatabaseURL != "" {
		t.Fatalf("cfg = %+v, err = %v", cfg, err)
	}
	cfg, err = config.Load(env(map[string]string{"DATABASE_URL": "postgres://db/toolshed"}))
	if err != nil || cfg.DatabaseURL != "postgres://db/toolshed" {
		t.Fatalf("cfg = %+v, err = %v", cfg, err)
	}
}

func TestS3IsUnconfiguredWithoutEndpoint(t *testing.T) {
	cfg, err := config.Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.S3 != nil {
		t.Fatalf("S3 = %+v", cfg.S3)
	}
}

func TestS3ComesFromEnvironment(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{
		"S3_ENDPOINT": "rustfs:9000", "S3_BUCKET": "files", "S3_ACCESS_KEY": "a", "S3_SECRET_KEY": "s", "S3_USE_SSL": "true",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := files.S3Config{Endpoint: "rustfs:9000", Bucket: "files", AccessKey: "a", SecretKey: "s", UseSSL: true}
	if cfg.S3 == nil || *cfg.S3 != want {
		t.Fatalf("S3 = %+v", cfg.S3)
	}
}

func TestS3EndpointRequiresCredentialsAndBucket(t *testing.T) {
	_, err := config.Load(env(map[string]string{"S3_ENDPOINT": "rustfs:9000"}))
	if err == nil || !strings.Contains(err.Error(), "S3_BUCKET") {
		t.Fatalf("err = %v", err)
	}
}

func TestMediaDirIsOptional(t *testing.T) {
	cfg, err := config.Load(env(nil))
	if err != nil || cfg.MediaDir != "" {
		t.Fatalf("cfg = %+v, err = %v", cfg, err)
	}
	cfg, err = config.Load(env(map[string]string{"MEDIA_DIR": "/media"}))
	if err != nil || cfg.MediaDir != "/media" {
		t.Fatalf("cfg = %+v, err = %v", cfg, err)
	}
}

func TestDataDirIsOptional(t *testing.T) {
	cfg, err := config.Load(env(nil))
	if err != nil || cfg.DataDir != "" {
		t.Fatalf("cfg = %+v err = %v", cfg, err)
	}
}

func TestDataDirMustBeAnExistingDirectory(t *testing.T) {
	dir := t.TempDir()
	cfg, err := config.Load(env(map[string]string{"DATA_DIR": dir}))
	if err != nil || cfg.DataDir != dir {
		t.Fatalf("cfg = %+v err = %v", cfg, err)
	}

	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{filepath.Join(dir, "missing"), file} {
		_, err := config.Load(env(map[string]string{"DATA_DIR": bad}))
		if err == nil || !strings.Contains(err.Error(), "DATA_DIR") {
			t.Errorf("DATA_DIR=%q: err = %v", bad, err)
		}
	}
}

func TestCullingThresholdsDefaultAndCanBeOverridden(t *testing.T) {
	cfg, err := config.Load(env(nil))
	if err != nil || cfg.BurstGap != 2*time.Second || cfg.MergeWindow != 10*time.Second || cfg.SimilarityCutoff != 12 {
		t.Fatalf("cfg = %+v err = %v", cfg, err)
	}
	cfg, err = config.Load(env(map[string]string{"BURST_GAP": "1500ms", "MERGE_WINDOW": "30s", "SIMILARITY_CUTOFF": "0"}))
	if err != nil || cfg.BurstGap != 1500*time.Millisecond || cfg.MergeWindow != 30*time.Second || cfg.SimilarityCutoff != 0 {
		t.Fatalf("cfg = %+v err = %v", cfg, err)
	}
}

func TestInvalidCullingThresholdsAreReportedTogether(t *testing.T) {
	_, err := config.Load(env(map[string]string{"BURST_GAP": "soon", "MERGE_WINDOW": "-5s", "SIMILARITY_CUTOFF": "65"}))
	if err == nil {
		t.Fatal("want error")
	}
	for _, name := range []string{"BURST_GAP", "MERGE_WINDOW", "SIMILARITY_CUTOFF"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("err %v does not mention %s", err, name)
		}
	}
}
