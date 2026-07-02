package packages

import (
	"errors"
	"io"
	"net/http"
)

var (
	ErrStorageDisabled  = errors.New("image upload requires S3 storage to be enabled")
	ErrInvalidImageType = errors.New("invalid image type; allowed: jpeg, png, webp, gif")
	ErrImageTooLarge    = errors.New("image exceeds maximum upload size")
)

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

func validateImageUpload(contentType string, size int64, maxBytes int64) error {
	if size <= 0 || size > maxBytes {
		return ErrImageTooLarge
	}
	if _, ok := allowedImageTypes[contentType]; !ok {
		return ErrInvalidImageType
	}
	return nil
}

func imageExtForContentType(contentType string) string {
	if ext, ok := allowedImageTypes[contentType]; ok {
		return ext
	}
	return ".bin"
}

func readImageContentType(r io.Reader) (string, []byte, error) {
	buf := make([]byte, 512)
	n, err := io.ReadFull(r, buf)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", nil, err
	}
	return http.DetectContentType(buf[:n]), buf[:n], nil
}
