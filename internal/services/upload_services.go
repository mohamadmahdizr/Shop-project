package services

import (
	"errors"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/mohamadmahdizr/RestAPIProject/internal/interfaces"
)

type UploadService struct {
	provider interfaces.UploadProvider
}

// nolint directives: issues
var _UploadServiceInterface = (*UploadService)(nil)

func NewUploadService(provider interfaces.UploadProvider) *UploadService {
	return &UploadService{provider: provider}
}

func (p *UploadService) UploadProductImage(file *multipart.FileHeader, productID uint) (string, error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !p.isValid(ext) {
		return "", errors.New("invalid file type")
	}

	fileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	path := fmt.Sprintf("products/%d/%s", productID, fileName)

	return p.provider.UploadFile(file, path)
}

func (p *UploadService) isValid(ext string) bool {
	valid := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"}
	for _, v := range valid {
		if v == ext {
			return true
		}
	}
	return false
}
