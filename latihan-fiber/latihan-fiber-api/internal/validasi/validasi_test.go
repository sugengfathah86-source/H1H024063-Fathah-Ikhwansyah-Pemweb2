package validasi

import "testing"

type contohData struct {
	Nim   string `json:"nim" validate:"required,nim"`
	Email string `json:"email" validate:"required,email"`
}

func TestPeriksaDataValid(t *testing.T) {
	galat := Periksa(contohData{Nim: "H125001", Email: "a@example.com"})

	if galat != nil {
		t.Errorf("tidak diharapkan ada galat, diperoleh %v", galat)
	}
}

func TestPeriksaNimTidakValid(t *testing.T) {
	galat := Periksa(contohData{Nim: "A12345", Email: "a@example.com"})

	if len(galat) != 1 {
		t.Fatalf("diharapkan 1 galat, diperoleh %d", len(galat))
	}

	if galat[0].Field != "nim" {
		t.Errorf("field yang diharapkan nim, diperoleh %s", galat[0].Field)
	}
}