package config

import (
	"fmt"
	"strings"
	"testing"
)

func TestS3SettingsDefaultAndKeepTheSecretKeyHidden(t *testing.T) {
	setValidEnv(t)
	for _, k := range []string{"S3_PUBLIC_ENDPOINT", "S3_REGION", "S3_BUCKET"} {
		t.Setenv(k, "")
	}
	t.Setenv("S3_ACCESS_KEY", "local-access-key")
	t.Setenv("S3_SECRET_KEY", "s3cr3t-key")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.S3PublicEndpoint != cfg.S3Endpoint || cfg.S3Region != "us-east-1" || cfg.S3Bucket != "sf-documents" ||
		cfg.S3AccessKey != "local-access-key" || cfg.S3SecretKey.Reveal() != "s3cr3t-key" {
		t.Fatalf("unexpected S3 settings: %+v", cfg)
	}
	if strings.Contains(fmt.Sprintf("%+v %#v", cfg, cfg), "s3cr3t-key") {
		t.Fatal("S3_SECRET_KEY leaked when printing the config")
	}

	t.Setenv("S3_PUBLIC_ENDPOINT", "localhost:9000")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "S3_PUBLIC_ENDPOINT") {
		t.Fatalf("want S3_PUBLIC_ENDPOINT error, got %v", err)
	}
}
