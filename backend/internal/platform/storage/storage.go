// Package storage keeps documents in S3-compatible object storage (RustFS
// locally, S3 in AWS) and hands out short-lived signed download links.
package storage

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/config"
)

type Store struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
}

// New builds the S3 clients: uploads go to S3Endpoint, signed links to S3PublicEndpoint.
// shortcut: static keys only; use the default AWS credential chain (ECS task role) in wave 3.
func New(c config.Config) (*Store, error) {
	if c.S3AccessKey == "" || c.S3SecretKey == "" {
		return nil, errors.New("S3_ACCESS_KEY and S3_SECRET_KEY are required")
	}
	cfg := aws.Config{Region: c.S3Region, Credentials: credentials.NewStaticCredentialsProvider(c.S3AccessKey, c.S3SecretKey.Reveal(), "")}
	at := func(endpoint string) func(*s3.Options) {
		return func(o *s3.Options) {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		}
	}
	return &Store{
		client:  s3.NewFromConfig(cfg, at(c.S3Endpoint)),
		presign: s3.NewPresignClient(s3.NewFromConfig(cfg, at(c.S3PublicEndpoint))),
		bucket:  c.S3Bucket,
	}, nil
}

// EnsureBucket creates the bucket when it is missing (local emulator); in AWS
// it already exists and only the HEAD request runs.
func (s *Store) EnsureBucket(ctx context.Context) error {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &s.bucket})
	var notFound *types.NotFound
	if !errors.As(err, &notFound) {
		return err
	}
	_, err = s.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &s.bucket})
	return err
}

func (s *Store) Put(ctx context.Context, key string, data []byte, contentType string) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &s.bucket, Key: &key, Body: bytes.NewReader(data), ContentType: &contentType,
	})
	return err
}

// DownloadURL is a link valid for ttl that downloads key without credentials.
func (s *Store) DownloadURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	req, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &key}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}
