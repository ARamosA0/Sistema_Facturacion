//go:build integration

package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/config"
)

// newTestStore uses a fresh bucket on the S3 server of TEST_S3_ENDPOINT
// (the local RustFS); like TEST_DATABASE_URL, a missing setting fails.
func newTestStore(t *testing.T) *Store {
	t.Helper()
	endpoint, key, secret := os.Getenv("TEST_S3_ENDPOINT"), os.Getenv("TEST_S3_ACCESS_KEY"), os.Getenv("TEST_S3_SECRET_KEY")
	if endpoint == "" || key == "" || secret == "" {
		t.Fatal("TEST_S3_ENDPOINT, TEST_S3_ACCESS_KEY and TEST_S3_SECRET_KEY are required for storage integration tests")
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	s, err := New(config.Config{S3Endpoint: endpoint, S3PublicEndpoint: endpoint, S3Region: "us-east-1",
		S3Bucket: "test-" + hex.EncodeToString(b), S3AccessKey: key, S3SecretKey: config.Secret(secret)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		out, err := s.client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: &s.bucket})
		if err == nil {
			for _, o := range out.Contents {
				_, _ = s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.bucket, Key: o.Key})
			}
		}
		_, _ = s.client.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: &s.bucket})
	})
	return s
}

func TestPutAndSignedDownload(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	for range 2 { // creating the bucket is idempotent
		if err := s.EnsureBucket(ctx); err != nil {
			t.Fatalf("EnsureBucket: %v", err)
		}
	}
	const key = "organizations/org/cash-closes/session.pdf"
	if err := s.Put(ctx, key, []byte("%PDF-1.4 test"), "application/pdf"); err != nil {
		t.Fatalf("Put: %v", err)
	}
	url, err := s.DownloadURL(ctx, key, time.Minute)
	if err != nil {
		t.Fatalf("DownloadURL: %v", err)
	}

	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(body) != "%PDF-1.4 test" || resp.Header.Get("Content-Type") != "application/pdf" {
		t.Fatalf("download: %d %q %q", resp.StatusCode, body, resp.Header.Get("Content-Type"))
	}

	// The link only works as signed: tampering with the signature is refused.
	tampered := strings.Replace(url, "X-Amz-Signature=", "X-Amz-Signature=0", 1)
	resp, err = http.Get(tampered)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("a tampered link must not download the document")
	}
}
