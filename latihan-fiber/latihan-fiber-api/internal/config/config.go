package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Konfigurasi struct {
	NamaAplikasi string
	Port         string
	Lingkungan   string
	KunciApi     string
	DbHost       string
	DbPort       string
	DbNama       string
	DbUser       string
	DbSandi      string
	JwtSecret    string
	JwtTtlMenit  int
	CorsOrigins  []string
}

func Muat() Konfigurasi {
	godotenv.Load()

	ttl, err := strconv.Atoi(ambil("JWT_TTL_MENIT", "120"))
	if err != nil {
		ttl = 120
	}

	return Konfigurasi{
		NamaAplikasi: ambil("APP_NAME", "Fiber API"),
		Port:         ambil("APP_PORT", "3000"),
		Lingkungan:   ambil("APP_ENV", "local"),
		KunciApi:     ambil("API_KEY", ""),
		DbHost:       ambil("DB_HOST", "127.0.0.1"),
		DbPort:       ambil("DB_PORT", "3306"),
		DbNama:       ambil("DB_NAME", "pemweb2_fiber"),
		DbUser:       ambil("DB_USER", "root"),
		DbSandi:      ambil("DB_PASS", ""),
		JwtSecret:    ambil("JWT_SECRET", "rahasia-bawaan"),
		JwtTtlMenit:  ttl,
		CorsOrigins:  daftarDariTeks(ambil("CORS_ORIGINS", "http://localhost:5173")),
	}
}

func daftarDariTeks(teks string) []string {
	hasil := []string{}

	for _, bagian := range strings.Split(teks, ",") {
		bersih := strings.TrimSpace(bagian)

		if bersih != "" {
			hasil = append(hasil, bersih)
		}
	}

	return hasil
}

func ambil(kunci string, bawaan string) string {
	nilai := os.Getenv(kunci)
	if nilai == "" {
		return bawaan
	}
	return nilai
}