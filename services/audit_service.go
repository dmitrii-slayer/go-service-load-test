package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// AuditEvent это то, что попадает в бакет.
type AuditEvent struct {
	Time   time.Time `json:"time"`
	Action string    `json:"action"`
	UserID int       `json:"user_id"`
}

// AuditService кидает события аудита в S3.
type AuditService struct {
	client *minio.Client
	bucket string
}

// NewAuditService подключается к S3. Если бакета нет, создаёт его.
func NewAuditService(endpoint, accessKey, secretKey, bucket string, useSSL bool) (*AuditService, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err := client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, err
		}
	}

	return &AuditService{client: client, bucket: bucket}, nil
}

// Write кладёт JSON-объект в бакет. Ключ строится из времени и id.
func (s *AuditService) Write(action string, userID int) {
	event := AuditEvent{Time: time.Now().UTC(), Action: action, UserID: userID}
	body, err := json.Marshal(event)
	if err != nil {
		log.Printf("audit s3: marshal error: %v", err)
		return
	}

	key := fmt.Sprintf("%s/%d-%d.json", action, userID, time.Now().UnixNano())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = s.client.PutObject(ctx, s.bucket, key, bytes.NewReader(body), int64(len(body)),
		minio.PutObjectOptions{ContentType: "application/json"})
	if err != nil {
		log.Printf("audit s3: put %s failed: %v", key, err)
		return
	}

	log.Printf("audit s3: %s -> %s/%s", action, s.bucket, key)
}
