# Aturan Bisnis Sistem SewaKos

## 1. Pendahuluan

SewaKos merupakan aplikasi backend yang digunakan untuk mendukung sistem pengelolaan dan penyewaan kos. Sistem menyediakan layanan autentikasi dan pengelolaan akun pengguna.

Dokumen ini menjelaskan aturan bisnis yang diterapkan pada sistem berdasarkan implementasi backend yang tersedia.

## 2. Aturan Pengguna

1. Setiap pengguna harus memiliki identitas akun berupa nama, email, dan password.
2. Email pengguna harus unik dan tidak boleh digunakan oleh lebih dari satu akun.
3. Pengguna dapat menyertakan nomor telepon saat melakukan registrasi.
4. Setiap akun memiliki role untuk menentukan jenis atau hak akses pengguna.
5. Pengguna baru secara otomatis mendapatkan role `tenant`.
6. Setiap akun baru secara otomatis memiliki status aktif (`is_active = true`).
7. Password pengguna wajib disimpan dalam bentuk hash.
8. Password tidak boleh ditampilkan dalam respons API.

## 3. Aturan Registrasi

1. Nama pengguna wajib memiliki minimal 3 karakter setelah spasi di awal dan akhir dihapus.
2. Email harus menggunakan format email yang valid.
3. Password wajib memiliki minimal 8 karakter.
4. Email dinormalisasi menjadi huruf kecil dan spasi di awal serta akhir dihapus.
5. Email yang sudah terdaftar tidak dapat digunakan kembali.
6. Password harus di-hash sebelum disimpan ke database.
7. Pengguna yang berhasil melakukan registrasi akan mendapatkan role `tenant`.
8. Akun yang berhasil dibuat akan memiliki status aktif.
9. Setelah registrasi berhasil, sistem menerbitkan access token dan refresh token.

## 4. Aturan Login

1. Pengguna harus memasukkan email dan password.
2. Email harus memiliki format yang valid.
3. Password wajib diisi.
4. Email dinormalisasi sebelum digunakan untuk pencarian akun.
5. Pengguna harus terdaftar di dalam sistem.
6. Akun yang tidak aktif tidak diperbolehkan melakukan login.
7. Password yang dimasukkan harus sesuai dengan password hash yang tersimpan.
8. Jika email atau password salah, sistem menolak proses login.
9. Jika autentikasi berhasil, sistem menerbitkan access token dan refresh token.

## 5. Aturan Akun Pengguna

1. Setiap pengguna memiliki ID unik.
2. Data pengguna terdiri dari ID, nama, email, nomor telepon, role, status akun, dan waktu pembuatan akun.
3. Password disimpan di database, tetapi tidak disertakan dalam respons data pengguna.
4. Nomor telepon bersifat opsional.
5. Status akun ditentukan melalui atribut `is_active`.
6. Akun tidak aktif tidak dapat melakukan login maupun memperbarui sesi menggunakan refresh token.
7. Pengguna dapat mengambil informasi profil melalui layanan profil pengguna (`Me`).

## 6. Aturan Access Token dan Refresh Token

1. Access token digunakan untuk autentikasi ketika mengakses layanan yang dilindungi.
2. Refresh token digunakan untuk mendapatkan access token dan refresh token baru.
3. Refresh token disimpan di database dalam bentuk hash.
4. Setiap refresh token memiliki waktu kedaluwarsa (`expires_at`).
5. Refresh token yang sudah dicabut tidak dapat digunakan kembali.
6. Ketika proses refresh berhasil, sistem mencabut refresh token lama dan menerbitkan token baru.
7. Refresh token yang tidak valid atau tidak ditemukan akan ditolak.
8. Refresh token milik pengguna yang tidak aktif tidak dapat digunakan.
9. Proses logout dilakukan dengan mencabut refresh token pengguna.
10. Setiap refresh token terhubung dengan akun pengguna melalui `user_id`.

## 7. Aturan Validasi dan Keamanan

1. Sistem melakukan validasi terhadap data registrasi dan login.
2. Kesalahan validasi akan dikembalikan sebagai respons kesalahan validasi.
3. Password tidak disimpan dalam bentuk teks biasa.
4. Token disimpan dalam bentuk hash untuk mengurangi risiko penyalahgunaan apabila data token di database terekspos.
5. Email pengguna diproses dalam format yang telah dinormalisasi.
6. Sistem menolak autentikasi dari akun yang tidak aktif.

## 8. Struktur Data Pengguna

Tabel `users` memiliki atribut:

| Atribut | Keterangan |
|---|---|
| id | ID unik pengguna |
| name | Nama pengguna |
| email | Email pengguna dan bersifat unik |
| phone | Nomor telepon, opsional |
| password | Password dalam bentuk hash |
| role | Role pengguna, default `tenant` |
| is_active | Status aktif akun |
| created_at | Waktu pembuatan akun |

## 9. Struktur Data Refresh Token

Tabel `refresh_tokens` memiliki atribut:

| Atribut | Keterangan |
|---|---|
| id | ID unik refresh token |
| user_id | ID pengguna pemilik token |
| token_hash | Hash refresh token |
| expires_at | Waktu kedaluwarsa token |
| revoked_at | Waktu pencabutan token |
| created_at | Waktu pembuatan token |

Relasi antara tabel `users` dan `refresh_tokens` adalah one-to-many. Satu pengguna dapat memiliki beberapa data refresh token.

Jika akun pengguna dihapus, seluruh refresh token yang terhubung dengan akun tersebut akan ikut terhapus melalui aturan `ON DELETE CASCADE`.

## 10. Catatan Pengembangan

Dokumen ini disusun berdasarkan fitur yang telah tersedia pada implementasi backend saat ini.

Aturan bisnis terkait pengelolaan data kos, kamar, pengajuan penyewaan, persetujuan penyewaan, pembayaran, dan ulasan akan ditambahkan setelah implementasi fitur terkait tersedia dan diverifikasi.

---

**Dokumen:** Aturan Bisnis SewaKos  
**Format:** Markdown  
**Status:** Dokumentasi berdasarkan implementasi backend yang tersedia.