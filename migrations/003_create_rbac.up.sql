CREATE TABLE IF NOT EXISTS roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    description VARCHAR(255)
);

CREATE TABLE IF NOT EXISTS permissions (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    description VARCHAR(255)
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id INT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id INT NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

INSERT INTO roles (name, description) VALUES
    ('admin', 'Administrator sistem'),
    ('owner', 'Pemilik kos'),
    ('tenant', 'Penyewa kos')
ON CONFLICT (name) DO NOTHING;

INSERT INTO permissions (name, description) VALUES
    ('user:list', 'Melihat daftar user'),
    ('user:update:any', 'Mengubah status user mana saja'),
    ('role:assign', 'Mengubah role user'),
    ('room:read', 'Melihat data kamar'),
    ('room:create', 'Membuat kamar'),
    ('room:update:own', 'Mengubah kamar milik sendiri'),
    ('room:delete:own', 'Menghapus kamar milik sendiri'),
    ('rental:create', 'Mengajukan sewa'),
    ('rental:cancel:own', 'Membatalkan sewa sendiri'),
    ('rental:read:own', 'Melihat sewa sendiri'),
    ('rental:read:any', 'Melihat semua sewa'),
    ('rental:decide', 'Approve/reject/end sewa'),
    ('queue:read', 'Melihat antrean notifikasi'),
    ('review:create', 'Membuat ulasan'),
    ('review:reply', 'Membalas ulasan'),
    ('review:delete:any', 'Menghapus ulasan siapa saja')
ON CONFLICT (name) DO NOTHING;

-- admin: semua permission admin-only
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'admin' AND p.name IN (
    'user:list', 'user:update:any', 'role:assign',
    'room:read', 'rental:read:any', 'queue:read', 'review:delete:any'
)
ON CONFLICT DO NOTHING;

-- owner
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'owner' AND p.name IN (
    'room:read', 'room:create', 'room:update:own', 'room:delete:own',
    'rental:read:own', 'rental:decide', 'review:reply'
)
ON CONFLICT DO NOTHING;

-- tenant
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'tenant' AND p.name IN (
    'room:read', 'rental:create', 'rental:cancel:own', 'rental:read:own', 'review:create'
)
ON CONFLICT DO NOTHING;