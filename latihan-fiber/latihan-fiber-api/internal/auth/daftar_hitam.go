package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

func HashToken(token string) string {
	ringkasan := sha256.Sum256([]byte(token))

	return hex.EncodeToString(ringkasan[:])
}

func CabutToken(token string, kedaluwarsa time.Time) error {
	catatan := model.TokenDaftarHitam{
		HashToken:       HashToken(token),
		KedaluwarsaPada: kedaluwarsa,
	}

	return config.DB.Create(&catatan).Error
}

func TokenDicabut(token string) bool {
	var jumlah int64

	config.DB.Model(&model.TokenDaftarHitam{}).
		Where("hash_token = ?", HashToken(token)).
		Count(&jumlah)

	return jumlah > 0
}

func BersihkanDaftarHitam() {
	config.DB.Where("kedaluwarsa_pada < ?", time.Now()).Delete(&model.TokenDaftarHitam{})
}