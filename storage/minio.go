package storage

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"net/http"
	"strings"

	"github.com/SINAU-Team/sinau/libs/config"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/rs/zerolog/log"
)

type MinioStorage struct {
	client *minio.Client
	bucket string
}

func NewMinioStorage(cfg *config.Config) (*MinioStorage, error) {
	minioCfg := cfg.Minio
	client, err := minio.New(minioCfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(minioCfg.AccessKey, minioCfg.SecretKey, ""),
		Secure: minioCfg.SSL,
	})
	if err != nil {
		return nil, fmt.Errorf("create minio client: %w", err)
	}

	ctx := context.Background()
	exists, err := client.BucketExists(ctx, minioCfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("check bucket %s: %w", minioCfg.Bucket, err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, minioCfg.Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("create bucket: %w", err)
		}
		log.Info().Str("bucket", minioCfg.Bucket).Msg("created minio bucket")
	}

	return &MinioStorage{client: client, bucket: minioCfg.Bucket}, nil
}

func (s *MinioStorage) UploadBase64(ctx context.Context, folder string, b64Data string) (string, error) {
	data, contentType, err := parseBase64(b64Data)
	if err != nil {
		return "", err
	}

	ext := ""
	if exts, err := mime.ExtensionsByType(contentType); err == nil && len(exts) > 0 {
		ext = exts[0]
	}

	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	objectName := filename
	if folder != "" {
		objectName = fmt.Sprintf("%s/%s", strings.Trim(folder, "/"), filename)
	}

	_, err = s.client.PutObject(ctx, s.bucket, objectName, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("upload object: %w", err)
	}
	return objectName, nil
}

func (s *MinioStorage) GetURL(objectName string) string {
	return objectName
}

func parseBase64(b64Data string) ([]byte, string, error) {
	if strings.Contains(b64Data, ";base64,") {
		parts := strings.Split(b64Data, ";base64,")
		if len(parts) != 2 {
			return nil, "", fmt.Errorf("invalid base64 format")
		}
		contentType := strings.TrimPrefix(parts[0], "data:")
		data, err := base64.StdEncoding.DecodeString(parts[1])
		if err != nil {
			return nil, "", fmt.Errorf("decode base64: %w", err)
		}
		return data, contentType, nil
	}

	data, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		return nil, "", fmt.Errorf("decode base64: %w", err)
	}
	return data, http.DetectContentType(data), nil
}
