# Sistem Informasi Pengelolaan Data Akademik Mahasiswa

Proyek Akhir Praktikum **Pemrograman Web II** (Program Studi Teknik Komputer, Universitas Jenderal Soedirman).  
Aplikasi ini mengintegrasikan dua layanan backend RESTful API (**Laravel 13** dan **Fiber v3**) serta satu frontend (**React + Vite**) yang berjalan di belakang reverse proxy **Nginx**.

---

## Arsitektur & Komponen

| Direktori | Teknologi | Port Default | Peran |
|---|---|---|---|
| `latihan-laravel/` | Laravel 13 (PHP 8+, Sanctum) | `8000` | Backend RESTful API utama, autentikasi Sanctum, manajemen Mahasiswa, Matakuliah, & Program Studi |
| `latihan-fiber/latihan-fiber-api/` | Go + Fiber v3 + GORM | `3000` | Layanan API tambahan performa tinggi (JWT Auth, CRUD Mahasiswa, Matakuliah, Program Studi, Soft Delete & Restore) |
| `frontend-pemweb2/` | React + Vite | `5173` (dev) / `80` (prod) | Aplikasi frontend yang mengonsumsi kedua layanan backend |
| `openapi.yaml` | OpenAPI 3.0.3 | — | Spesifikasi kontrak API seluruh endpoint |
| `postman_collection.json` | Postman Collection v2.1 | — | Koleksi pengujian endpoint siap impor |
| `nginx-pemweb2.conf` | Nginx 1.22+ | `80` | Reverse proxy (`/laravel/`, `/fiber/`, dan statis `/`) |

---

## Entitas & Relasi Basis Data

1. **Users / Penggunas** — menyimpan akun pengguna beserta peran (`admin`, `dosen`, `mahasiswa`).
2. **ProgramStudis** — memiliki banyak `Mahasiswa` dan `Matakuliah` (`1:N`).
3. **Mahasiswas** — berelasi ke `ProgramStudi` (`N:1`), mendukung *soft delete* dan pemulihan data.
4. **Matakuliahs** — berelasi ke `ProgramStudi` (`N:1`).

---

## Cara Menjalankan (Pengembangan Lokal)

### 1. Backend Laravel (`latihan-laravel`)
```bash
cd latihan-laravel
cp .env.example .env
composer install
php artisan key:generate
php artisan migrate --seed
php artisan serve --host=127.0.0.1 --port=8000
```

### 2. Layanan Fiber (`latihan-fiber/latihan-fiber-api`)
```bash
cd latihan-fiber/latihan-fiber-api
go mod download
go run ./cmd/api
```
Atau jalankan binary hasil kompilasi:
```bash
./bin/api        # Linux
.\bin\api.exe    # Windows
```

### 3. Frontend (`frontend-pemweb2`)
```bash
cd frontend-pemweb2
npm install
npm run dev      # pengembangan
npm run build    # build produksi ke folder dist/
```

---

## Pengujian Otomatis

- **Laravel:**
  ```bash
  cd latihan-laravel
  php artisan test
  ```
- **Fiber (Go):**
  ```bash
  cd latihan-fiber/latihan-fiber-api
  go test ./... -cover
  ```

---

## Dokumentasi API & Koleksi Postman
- Impor berkas `openapi.yaml` ke [Swagger Editor](https://editor.swagger.io) atau ekstensi OpenAPI di VS Code.
- Impor berkas `postman_collection.json` ke Postman, atur variabel `baseUrl` (`http://127.0.0.1:8000/api` untuk Laravel atau `http://localhost:3000/api` untuk Fiber), lalu jalankan request **Login** agar `token` terisi otomatis.
