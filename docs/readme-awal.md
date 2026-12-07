# Dokumentasi Awal SewaKos Backend

## 1. Tentang Project

SewaKos Backend merupakan aplikasi backend yang dikembangkan untuk mendukung sistem pengelolaan penyewaan kos. Project ini menyediakan layanan API untuk menangani kebutuhan data dan proses bisnis dalam sistem SewaKos.

## 2. Tujuan Project

Project ini bertujuan untuk:
- Mengelola data pengguna.
- Mengelola informasi kamar kos.
- Mendukung proses penyewaan kamar.
- Mengelola ulasan atau review.
- Menyediakan sistem autentikasi dan otorisasi pengguna.
- Mendukung pengelolaan notifikasi.

## 3. Teknologi yang Digunakan

Teknologi utama dalam project ini meliputi:

- **Go (Golang):** Bahasa pemrograman backend.
- **Fiber:** Framework untuk membangun REST API.
- **PostgreSQL:** Database relasional.
- **MongoDB:** Database NoSQL.
- **Redis:** Layanan penyimpanan data berbasis in-memory.
- **JWT:** Digunakan untuk autentikasi pengguna.
- **Swagger:** Dokumentasi API.
- **Docker:** Mendukung konfigurasi dan menjalankan layanan melalui container.

## 4. Struktur Folder Project

Berikut gambaran struktur folder utama:

```text
sewakos-backend/
├── app/
│   ├── model/
│   ├── repository/
│   ├── service/
│   └── worker/
├── config/
├── database/
├── docs/
├── helper/
├── middleware/
├── migrations/
├── route/
├── .env.example
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── main.go
```

## 5. Fungsi Folder

| Folder/File | Fungsi |
|---|---|
| `app/model` | Menyimpan struktur data atau model aplikasi. |
| `app/repository` | Mengelola akses dan operasi data. |
| `app/service` | Menangani logika bisnis aplikasi. |
| `app/worker` | Menangani proses background worker. |
| `config` | Menyimpan konfigurasi aplikasi. |
| `database` | Mengatur koneksi database. |
| `docs` | Menyimpan dokumentasi project dan API. |
| `helper` | Menyimpan fungsi bantuan yang digunakan aplikasi. |
| `middleware` | Menangani proses middleware. |
| `migrations` | Menyimpan perubahan struktur database. |
| `route` | Mengatur endpoint API. |
| `main.go` | Menjadi titik awal aplikasi dijalankan. |

## 6. Konfigurasi Project

Project menggunakan file `.env` untuk menyimpan konfigurasi aplikasi.

File `.env.example` disediakan sebagai contoh konfigurasi yang dapat disalin dan disesuaikan sebelum menjalankan aplikasi.

**Catatan:** Jangan mengunggah file `.env` yang berisi informasi rahasia ke repository GitHub.

## 7. Pengembangan Selanjutnya

Dokumentasi ini merupakan pengenalan awal project SewaKos Backend. Informasi lebih lengkap mengenai struktur database, aturan bisnis, endpoint API, dan cara menjalankan aplikasi akan dijelaskan pada dokumentasi berikutnya.