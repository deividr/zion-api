package services

import "context"

type PresignedURLResponse struct {
	SignedURL string `json:"signedUrl"`
	PublicURL string `json:"publicUrl"`
}

type UploadRepository interface {
	GetPresignedURL(ctx context.Context, objectKey string) (*PresignedURLResponse, error)
}
