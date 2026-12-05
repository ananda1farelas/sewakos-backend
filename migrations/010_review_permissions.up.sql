-- Tambahkan permission review.
-- ON CONFLICT mencegah duplikasi jika permission
-- ternyata sudah dimasukkan oleh migration sebelumnya.

INSERT INTO permissions (name, description)
VALUES
    ('review:create', 'Membuat ulasan kamar'),
    ('review:reply', 'Membalas ulasan kamar'),
    ('review:delete:any', 'Menghapus ulasan kamar')
ON CONFLICT (name) DO NOTHING;

-- Hubungkan permission dengan role yang sesuai.
INSERT INTO role_permissions (role_id, permission_id)
SELECT
    r.id,
    p.id
FROM (
    VALUES
        ('tenant', 'review:create'),
        ('owner', 'review:reply'),
        ('admin', 'review:delete:any')
) AS permission_map(role_name, permission_name)
JOIN roles r
    ON r.name = permission_map.role_name
JOIN permissions p
    ON p.name = permission_map.permission_name
ON CONFLICT (role_id, permission_id) DO NOTHING;