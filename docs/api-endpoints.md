
# SewaKos API Endpoints

## 1. Informasi API

| Informasi | Keterangan |
|---|---|
| Nama API | SewaKos API |
| Versi | 1.0 |
| Base URL | `http://localhost:8080` |
| API Prefix | `/api/v1` |
| Format Request | JSON |
| Format Response | JSON |
| Authentication | JWT Bearer Token |

Untuk endpoint yang memerlukan autentikasi, gunakan header:

```http
Authorization: Bearer {token}
```

## 2. Authentication

Base path: `/api/v1/auth`

| Method | Endpoint | Deskripsi | Authentication |
|---|---|---|---|
| POST | `/auth/register` | Registrasi pengguna baru | Tidak |
| POST | `/auth/login` | Login pengguna | Tidak |
| POST | `/auth/refresh` | Memperbarui access token | Tidak |
| POST | `/auth/logout` | Logout pengguna | Tidak |
| GET | `/auth/me` | Mendapatkan data pengguna yang sedang login | Ya |

### Request Body

- **POST `/auth/register`**: `model.RegisterRequest`
- **POST `/auth/login`**: `model.LoginRequest`
- **POST `/auth/refresh`**: `model.RefreshRequest`
- **POST `/auth/logout`**: `model.RefreshRequest`

## 3. User Management

Base path: `/api/v1/users`

Semua endpoint user menggunakan middleware autentikasi dan pemeriksaan permission.

| Method | Endpoint | Deskripsi | Permission |
|---|---|---|---|
| GET | `/users/` | Mendapatkan daftar pengguna | `user:list` |
| PATCH | `/users/:id/status` | Mengubah status aktif pengguna | `user:update:any` |
| PUT | `/users/:id/role` | Mengubah role pengguna | `role:assign` |

### Query Parameters

Endpoint `GET /users/` mendukung parameter:

| Parameter | Tipe | Default | Deskripsi |
|---|---|---|---|
| page | int | 1 | Nomor halaman |
| per_page | int | 10 | Jumlah data per halaman |
| search | string | - | Pencarian berdasarkan nama/email |
| role | string | - | Filter berdasarkan role |

### Request Body

**PATCH `/users/:id/status`**

```json
{
  "is_active": true
}
```

**PUT `/users/:id/role`**

```json
{
  "role": "owner"
}
```

## 4. Room Management

Base path: `/api/v1/rooms`

| Method | Endpoint | Deskripsi | Permission |
|---|---|---|---|
| GET | `/rooms/` | Mendapatkan daftar kamar kos | `room:read` |
| GET | `/rooms/:id` | Mendapatkan detail kamar kos | `room:read` |
| POST | `/rooms/` | Menambahkan kamar kos | `room:create` |
| DELETE | `/rooms/:id` | Menghapus kamar milik sendiri | `room:delete:own` |

### Query Parameters

Endpoint `GET /rooms/` mendukung parameter:

| Parameter | Tipe | Deskripsi |
|---|---|---|
| search | string | Pencarian kamar |
| gender_type | string | Filter tipe gender |
| facility | string | Filter fasilitas |
| sort | string | Pengurutan data |
| min_price | int | Harga minimum |
| max_price | int | Harga maksimum |
| limit | int | Batas jumlah data |

### Request Body

**POST `/rooms/`**

Menggunakan model `model.RoomCreateRequest`.

## 5. Review Management

Base path: `/api/v1/rooms/:room_id/reviews`

| Method | Endpoint | Deskripsi | Permission |
|---|---|---|---|
| GET | `/rooms/:room_id/reviews/` | Mendapatkan daftar ulasan kamar | `room:read` |
| POST | `/rooms/:room_id/reviews/` | Membuat ulasan kamar | `review:create` |

### Query Parameters

Endpoint `GET /rooms/:room_id/reviews/`:

| Parameter | Tipe | Default | Deskripsi |
|---|---|---|---|
| limit | int | 20 | Batas jumlah ulasan |

### Request Body

**POST `/rooms/:room_id/reviews/`**

```json
{
  "rating": 5,
  "comment": "Kamar nyaman dan bersih"
}
```

## 6. Rental Management

Base path: `/api/v1/rentals`

| Method | Endpoint | Deskripsi | Permission |
|---|---|---|---|
| POST | `/rentals/` | Mengajukan penyewaan kamar | `rental:create` |
| POST | `/rentals/:id/approve` | Menyetujui pengajuan penyewaan | `rental:decide` |
| POST | `/rentals/:id/reject` | Menolak pengajuan penyewaan | `rental:decide` |
| POST | `/rentals/:id/end` | Mengakhiri penyewaan | `rental:decide` |

### Request Body

**POST `/rentals/`**

Menggunakan model `service.RentalSubmitRequest`.

**POST `/rentals/:id/reject`**

Menggunakan model `service.RentalRejectRequest`.

Endpoint approve dan end tidak membaca request body.

## 7. Health Check

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/health` | Memeriksa status server dan koneksi database |

Health check memeriksa koneksi PostgreSQL dan MongoDB jika MongoDB dikonfigurasi.

## 8. Swagger Documentation

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/swagger/*` | Menampilkan dokumentasi API Swagger |

Swagger hanya tersedia jika konfigurasi `SwaggerEnabled` diaktifkan.

## 9. Response Format

API menggunakan helper response untuk mengembalikan hasil request.

Contoh response sukses secara umum:

```json
{
  "message": "data berhasil diproses",
  "data": {}
}
```

Struktur detail response mengikuti implementasi model dan helper pada aplikasi.

## 10. Notes

- Semua endpoint API menggunakan prefix `/api/v1`.
- Request dengan body menggunakan format JSON.
- Endpoint yang memiliki permission hanya dapat diakses oleh pengguna dengan hak akses yang sesuai.
- Parameter `:id` dan `:room_id` merupakan parameter dinamis.
- Access token JWT digunakan pada endpoint yang membutuhkan autentikasi.
- Endpoint notifikasi belum didaftarkan pada routing utama.
