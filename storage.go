package main

import (
	"context"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var errNotFound = errors.New("not found")

type File struct {
	io.ReadSeekCloser
	Type     string
	Modified time.Time
}

// Storage is the few file operations we need. Tests use an in-memory version.
type Storage interface {
	Put(ctx context.Context, key, contentType string, r io.Reader, size int64) error
	Get(ctx context.Context, key string) (*File, error)
	Delete(ctx context.Context, key string) error
}

// b2 talks to Backblaze through its S3-compatible API.
type b2 struct {
	client *minio.Client
	bucket string
}

func newB2(endpoint, keyID, appKey, bucket string) (*b2, error) {
	if endpoint == "" || keyID == "" || appKey == "" || bucket == "" {
		return nil, errors.New("set B2_ENDPOINT, B2_KEY_ID, B2_APP_KEY and B2_BUCKET (see .env.example)")
	}
	secure := !strings.HasPrefix(endpoint, "http://") // plain http is only for local testing
	host := strings.TrimPrefix(strings.TrimPrefix(endpoint, "https://"), "http://")
	region := "us-east-1"
	if p := strings.Split(host, "."); len(p) == 4 && p[0] == "s3" { // s3.<region>.backblazeb2.com
		region = p[1]
	}
	client, err := minio.New(host, &minio.Options{
		Creds:  credentials.NewStaticV4(keyID, appKey, ""),
		Secure: secure,
		Region: region,
	})
	return &b2{client, bucket}, err
}

func (s *b2) Put(ctx context.Context, key, contentType string, r io.Reader, size int64) error {
	_, err := s.client.PutObject(ctx, s.bucket, key, r, size, minio.PutObjectOptions{ContentType: contentType, SendContentMd5: true})
	return err
}

func (s *b2) Get(ctx context.Context, key string) (*File, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	info, err := obj.Stat()
	if err != nil {
		obj.Close()
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return nil, errNotFound
		}
		return nil, err
	}
	return &File{obj, info.ContentType, info.LastModified}, nil
}

func (s *b2) Delete(ctx context.Context, key string) error {
	return s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}
