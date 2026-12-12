package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"

	"github.com/ReidMason/toolshed/internal/tools/files"
)

type Config struct {
	ListenAddr string
	LogLevel   slog.Level
	LogFormat  string
	// DatabaseURL is a Postgres connection string; empty means in-memory storage.
	DatabaseURL string
	// S3 is nil when S3_ENDPOINT is unset, in which case Files are kept in memory.
	S3 *files.S3Config
	// MediaDir empty means Media is kept in memory.
	MediaDir string
	// DataDir is the volume mount for Tools that need disk, each owning a subdirectory; empty disables them.
	DataDir string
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
	cfg.MediaDir = getenv("MEDIA_DIR")
	if v := getenv("DATA_DIR"); v != "" {
		if info, err := os.Stat(v); err != nil || !info.IsDir() {
			errs = append(errs, fmt.Errorf("DATA_DIR must be an existing directory (see README): %q", v))
		}
		cfg.DataDir = v
	}
	if v := getenv("S3_ENDPOINT"); v != "" {
		s3 := files.S3Config{Endpoint: v, Bucket: getenv("S3_BUCKET"), AccessKey: getenv("S3_ACCESS_KEY"),
			SecretKey: getenv("S3_SECRET_KEY"), Region: getenv("S3_REGION")}
		if s3.Bucket == "" || s3.AccessKey == "" || s3.SecretKey == "" {
			errs = append(errs, errors.New("S3_BUCKET, S3_ACCESS_KEY and S3_SECRET_KEY are required when S3_ENDPOINT is set (see README)"))
		}
		if u := getenv("S3_USE_SSL"); u != "" {
			b, err := strconv.ParseBool(u)
			if err != nil {
				errs = append(errs, fmt.Errorf("S3_USE_SSL must be true or false (see README): %w", err))
			}
			s3.UseSSL = b
		}
		cfg.S3 = &s3
	}
	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
