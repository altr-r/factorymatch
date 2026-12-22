package handlers

import (
	"context"
	"time"

	"factorymatch/internal/cloudinary"
)

// Shared file storage for 2.2 drawings, 1.2 workshop photos and 4.1 sample
// photos: one authenticated Cloudinary boundary, three features. Production
// uses Cloudinary (internal/cloudinary); tests can substitute a fake.
type fileStorage interface {
	Upload(ctx context.Context, req cloudinary.UploadRequest) (cloudinary.UploadResult, error)
	Destroy(ctx context.Context, publicID string) error
	DownloadURL(publicID, format string, expiresAt time.Time) (string, error)
	ViewURL(publicID, format string, expiresAt time.Time) (string, error)
}
