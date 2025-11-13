package applicationservice

import (
	"context"
	"mime/multipart"

	"github.com/minio/minio-go/v7"
)

type IFileManager interface {
	Put(ctx context.Context, bucketName string, objectName string, fileBuffer multipart.File, fileSize int64, contentType string) error
	Get(ctx context.Context, bucketName string, objectName string, options minio.GetObjectOptions) (minioObj *minio.Object, err error)
}
