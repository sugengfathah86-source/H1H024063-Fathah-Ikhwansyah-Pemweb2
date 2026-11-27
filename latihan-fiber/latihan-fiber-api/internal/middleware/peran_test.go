package middleware_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/middleware"
)

func buatAplikasi(peran string) *fiber.App {
	app := fiber.New()

	app.Get("/uji",
		func(c fiber.Ctx) error {
			c.Locals("peran", peran)
			return c.Next()
		},
		middleware.HanyaPeran("admin"),
		func(c fiber.Ctx) error {
			return c.SendString("ok")
		},
	)

	return app
}

func TestHanyaPeranMenolakMahasiswa(t *testing.T) {
	respons, err := buatAplikasi("mahasiswa").Test(httptest.NewRequest("GET", "/uji", nil))
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != 403 {
		t.Errorf("status yang diharapkan 403, diperoleh %d", respons.StatusCode)
	}
}

func TestHanyaPeranMengizinkanAdmin(t *testing.T) {
	respons, err := buatAplikasi("admin").Test(httptest.NewRequest("GET", "/uji", nil))
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != 200 {
		t.Errorf("status yang diharapkan 200, diperoleh %d", respons.StatusCode)
	}
}