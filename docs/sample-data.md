# Sample Data SewaKos

## 1. Pendahuluan

Dokumen ini menjelaskan data awal (sample data) yang tersedia pada database proyek SewaKos.

Data awal digunakan untuk menyiapkan kebutuhan dasar aplikasi, terutama role dan permission untuk sistem Role-Based Access Control (RBAC).

## 2. Data Role

Data role dibuat secara otomatis melalui migration `003_create_rbac.up.sql`.

| Role | Deskripsi |
|---|---|
| admin | Administrator sistem |
| owner | Pemilik kos |
| tenant | Penyewa kos |

## 3. Data Permission

Permission digunakan untuk mengatur hak akses setiap role.

| Permission | Deskripsi |
|---|---|
| user:list | Melihat daftar user |
| user:update:any | Mengubah status user |
| role:assign | Mengubah role user |
| room:read | Melihat data kamar |
| room:create | Membuat kamar |
| room:update:own | Mengubah kamar milik sendiri |
| room:delete:own | Menghapus kamar milik sendiri |
| rental:create | Mengajukan sewa |
| rental:cancel:own | Membatalkan sewa sendiri |
| rental:read:own | Melihat sewa sendiri |
| rental:read:any | Melihat semua sewa |
| rental:decide | Menyetujui, menolak, atau mengakhiri sewa |
| queue:read | Melihat antrean notifikasi |
| review:create | Membuat ulasan |
| review:reply | Membalas ulasan |
| review:delete:any | Menghapus ulasan |

## 4. Pembagian Permission Berdasarkan Role

| Role | Hak Akses |
|---|---|
| admin | Mengelola user, role, melihat kamar, melihat semua penyewaan, antrean notifikasi, dan menghapus ulasan |
| owner | Mengelola kamar milik sendiri, melihat penyewaan sendiri, memutuskan pengajuan sewa, dan membalas ulasan |
| tenant | Melihat kamar, mengajukan dan membatalkan penyewaan sendiri, melihat penyewaan sendiri, dan membuat ulasan |

## 5. Migration Data Awal

Data RBAC disiapkan melalui migration berikut:

- `003_create_rbac.up.sql`
- `008_rental_permissions.up.sql`
- `010_review_permissions.up.sql`

Migration menggunakan `ON CONFLICT DO NOTHING` untuk mencegah data duplikat ketika dijalankan kembali.

## 6. Catatan

Saat ini migration menyediakan data awal untuk role dan permission.

Data contoh untuk akun pengguna, kamar kos, dan transaksi penyewaan belum disediakan melalui file seed khusus.