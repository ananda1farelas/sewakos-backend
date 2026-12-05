INSERT INTO permissions (name, description) VALUES
    ('rental:create', 'Mengajukan sewa'),
    ('rental:cancel:own', 'Membatalkan sewa sendiri'),
    ('rental:read:own', 'Melihat sewa sendiri'),
    ('rental:read:any', 'Melihat semua sewa'),
    ('rental:decide', 'Approve/reject/end sewa')
ON CONFLICT (name) DO NOTHING;

-- admin
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'admin' AND p.name IN (
    'rental:read:any'
)
ON CONFLICT DO NOTHING;

-- owner
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'owner' AND p.name IN (
    'rental:read:own', 'rental:decide'
)
ON CONFLICT DO NOTHING;

-- tenant
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'tenant' AND p.name IN (
    'rental:create', 'rental:cancel:own', 'rental:read:own'
)
ON CONFLICT DO NOTHING;
