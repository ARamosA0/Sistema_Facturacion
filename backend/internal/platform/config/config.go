// Package config loads process configuration from environment variables.
// Errors name the offending variable but never include its value.
package config

import (
	"cmp"
	"errors"
	"log/slog"
	"net/url"
	"os"
	"strconv"
)

// Secret holds a sensitive value that must never be printed or logged.
type Secret string

const redacted = "[REDACTED]"

func (Secret) String() string               { return redacted }
func (Secret) GoString() string             { return redacted }
func (Secret) LogValue() slog.Value         { return slog.StringValue(redacted) }
func (Secret) MarshalText() ([]byte, error) { return []byte(redacted), nil }
func (s Secret) Reveal() string             { return string(s) }

type Config struct {
	HTTPAddr    string
	DatabaseURL Secret
	S3Endpoint  string
	// S3PublicEndpoint is the host browsers reach for signed links (default: S3Endpoint).
	S3PublicEndpoint string
	S3Region         string // default us-east-1
	S3Bucket         string // default sf-documents
	S3AccessKey      string
	S3SecretKey      Secret
}

func Load() (Config, error) {
	var errs []error

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	} else if u, err := url.Parse(dbURL); err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		errs = append(errs, errors.New("DATABASE_URL must be a postgres:// URL with a host"))
	}

	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = "8080"
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		errs = append(errs, errors.New("HTTP_PORT must be a number between 1 and 65535"))
	}

	s3 := os.Getenv("S3_ENDPOINT")
	if u, err := url.Parse(s3); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, errors.New("S3_ENDPOINT must be an http(s) URL"))
	}

	public := cmp.Or(os.Getenv("S3_PUBLIC_ENDPOINT"), s3)
	if u, err := url.Parse(public); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, errors.New("S3_PUBLIC_ENDPOINT must be an http(s) URL"))
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return Config{
		HTTPAddr: ":" + port, DatabaseURL: Secret(dbURL), S3Endpoint: s3, S3PublicEndpoint: public,
		S3Region: cmp.Or(os.Getenv("S3_REGION"), "us-east-1"), S3Bucket: cmp.Or(os.Getenv("S3_BUCKET"), "sf-documents"),
		S3AccessKey: os.Getenv("S3_ACCESS_KEY"), S3SecretKey: Secret(os.Getenv("S3_SECRET_KEY")),
	}, nil
}
