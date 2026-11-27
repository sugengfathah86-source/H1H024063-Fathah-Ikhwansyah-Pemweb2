package auth

import "testing"

func TestTokenBolakBalik(t *testing.T) {
	token, err := TerbitkanToken(7, "admin", "rahasia-uji", 5)
	if err != nil {
		t.Fatal(err)
	}

	klaim, err := PeriksaToken(token, "rahasia-uji")
	if err != nil {
		t.Fatal(err)
	}

	if klaim.Subject != "7" {
		t.Errorf("subject yang diharapkan 7, diperoleh %s", klaim.Subject)
	}

	if klaim.Peran != "admin" {
		t.Errorf("peran yang diharapkan admin, diperoleh %s", klaim.Peran)
	}
}

func TestTokenRahasiaSalahDitolak(t *testing.T) {
	token, err := TerbitkanToken(1, "mahasiswa", "rahasia-uji", 5)
	if err != nil {
		t.Fatal(err)
	}

	_, err = PeriksaToken(token, "rahasia-lain")
	if err == nil {
		t.Error("token dengan rahasia berbeda seharusnya ditolak")
	}
}

func TestTokenKedaluwarsaDitolak(t *testing.T) {
	token, err := TerbitkanToken(1, "mahasiswa", "rahasia-uji", -1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = PeriksaToken(token, "rahasia-uji")
	if err == nil {
		t.Error("token kedaluwarsa seharusnya ditolak")
	}
}