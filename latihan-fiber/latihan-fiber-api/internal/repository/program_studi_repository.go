package repository

import (
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

type RingkasanProgramStudi struct {
	ID              uint   `json:"id"`
	Kode            string `json:"kode"`
	Nama            string `json:"nama"`
	Jenjang         string `json:"jenjang"`
	JumlahMahasiswa int64  `json:"jumlah_mahasiswa"`
}

func AmbilRingkasanProgramStudi() ([]RingkasanProgramStudi, error) {
	var daftar []model.ProgramStudi

	err := config.DB.Order("nama ASC").Find(&daftar).Error
	if err != nil {
		return nil, err
	}

	var hitungan []struct {
		ProgramStudiID uint
		Jumlah         int64
	}

	err = config.DB.Model(&model.Mahasiswa{}).
		Select("program_studi_id, COUNT(*) AS jumlah").
		Group("program_studi_id").
		Scan(&hitungan).Error
	if err != nil {
		return nil, err
	}

	peta := make(map[uint]int64)
	for i := 0; i < len(hitungan); i++ {
		peta[hitungan[i].ProgramStudiID] = hitungan[i].Jumlah
	}

	hasil := []RingkasanProgramStudi{}
	for i := 0; i < len(daftar); i++ {
		hasil = append(hasil, RingkasanProgramStudi{
			ID:              daftar[i].ID,
			Kode:            daftar[i].Kode,
			Nama:            daftar[i].Nama,
			Jenjang:         daftar[i].Jenjang,
			JumlahMahasiswa: peta[daftar[i].ID],
		})
	}

	return hasil, nil
}