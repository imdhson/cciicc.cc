package service

import (
	"os"
	"path/filepath"
	"strings"

	"cciicc/storage"
	qrcode "github.com/skip2/go-qrcode"
)

func GenerateQRPNG(space_id string) {
	baseURL := strings.TrimSpace(os.Getenv("BASE_URL"))
	if baseURL == "" {
		return
	}

	url := strings.TrimRight(baseURL, "/") + "/" + space_id
	_ = storage.MakeDir_space_qr()

	safeID := filepath.Base(space_id)
	targetPath := filepath.Join("wwwfiles", "assets", "space_qr", safeID+".png")
	// 512px is crisp on Retina displays while ~64x smaller than 4096px
	QR_err := qrcode.WriteFile(url, qrcode.Medium, 512, targetPath)
	ErrHandler(QR_err, "QR_err")
}
