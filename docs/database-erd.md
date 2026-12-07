# Database Entity Relationship Diagram (ERD) SewaKos

## 1. Deskripsi

Database SewaKos menggunakan PostgreSQL untuk menyimpan data pengguna, kamar kos, transaksi penyewaan, hak akses, serta notifikasi.

ERD ini menggambarkan struktur tabel dan hubungan antarentitas berdasarkan file migration SQL.

## 2. Daftar Tabel

| No. | Nama Tabel | Fungsi |
|---|---|---|
| 1 | users | Menyimpan data pengguna |
| 2 | refresh_tokens | Menyimpan refresh token pengguna |
| 3 | roles | Menyimpan data peran pengguna |
| 4 | permissions | Menyimpan data hak akses |
| 5 | role_permissions | Menghubungkan role dan permission |
| 6 | kos_rooms | Menyimpan data kamar kos |
| 7 | rentals | Menyimpan transaksi penyewaan |
| 8 | rental_logs | Mencatat perubahan status penyewaan |
| 9 | outbox | Menyimpan antrean event notifikasi |
| 10 | notifications | Menyimpan data notifikasi pengguna |

## 3. Relasi Antar Tabel

- users dengan refresh_tokens: One-to-Many.
- users dengan kos_rooms: One-to-Many sebagai pemilik kos.
- users dengan rentals: One-to-Many sebagai penyewa.
- users dengan rental_logs: One-to-Many sebagai pelaku perubahan status.
- users dengan notifications: One-to-Many sebagai penerima notifikasi.
- kos_rooms dengan rentals: One-to-Many.
- rentals dengan rental_logs: One-to-Many.
- roles dengan permissions: Many-to-Many melalui role_permissions.
- outbox dengan notifications: One-to-Zero-or-One.

## 4. Catatan Struktur Database

Kolom `users.role` masih berupa VARCHAR dan belum memiliki foreign key ke tabel `roles`.

Tabel `reviews` tidak dimasukkan karena belum ditemukan migration pembuatan tabel tersebut pada struktur PostgreSQL yang diperiksa.

## 5. Diagram ERD

Diagram ERD menggambarkan hubungan antar tabel berdasarkan struktur database pada folder `migrations`.


```mermaid
erDiagram
    USERS ||--o{ REFRESH_TOKENS : memiliki
    USERS ||--o{ KOS_ROOMS : memiliki
    USERS ||--o{ RENTALS : mengajukan
    USERS ||--o{ RENTAL_LOGS : melakukan
    USERS ||--o{ NOTIFICATIONS : menerima

    KOS_ROOMS ||--o{ RENTALS : disewa
    RENTALS ||--o{ RENTAL_LOGS : memiliki

    ROLES ||--o{ ROLE_PERMISSIONS : memiliki
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : diberikan

    OUTBOX ||--o| NOTIFICATIONS : menghasilkan

    USERS {
        bigint id PK
        varchar name
        varchar email
        varchar phone
        varchar password
        varchar role
        boolean is_active
        timestamptz created_at
    }

    REFRESH_TOKENS {
        bigint id PK
        bigint user_id FK
        varchar token_hash
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }

    ROLES {
        int id PK
        varchar name
        varchar description
    }

    PERMISSIONS {
        int id PK
        varchar name
        varchar description
    }

    ROLE_PERMISSIONS {
        int role_id PK, FK
        int permission_id PK, FK
    }

    KOS_ROOMS {
        bigint id PK
        bigint owner_id FK
        varchar code
        varchar name
        varchar address
        varchar gender_type
        bigint price_per_month
        text facilities
        boolean is_active
        bigint version
        timestamptz created_at
    }

    RENTALS {
        bigint id PK
        bigint tenant_id FK
        bigint room_id FK
        date start_date
        int duration_months
        date end_date
        bigint total_price
        varchar status
        text note
        timestamptz created_at
    }

    RENTAL_LOGS {
        bigint id PK
        bigint rental_id FK
        bigint actor_id FK
        varchar from_status
        varchar to_status
        text note
        timestamptz created_at
    }

    OUTBOX {
        bigint id PK
        varchar event_type
        jsonb payload
        timestamptz created_at
        timestamptz relayed_at
    }

    NOTIFICATIONS {
        bigint id PK
        bigint outbox_id FK
        bigint user_id FK
        varchar channel
        text subject
        text body
        timestamptz created_at
    }
```
