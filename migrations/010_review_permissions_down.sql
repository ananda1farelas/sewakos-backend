
-- Rollback Migration 

DELETE FROM role_permissions rp
USING roles r, permissions p
WHERE rp.role_id = r.id
  AND rp.permission_id = p.id
  AND (
      (r.name = 'tenant' AND p.name = 'review:create')
      OR
      (r.name = 'owner' AND p.name = 'review:reply')
      OR
      (r.name = 'admin' AND p.name = 'review:delete:any')
  );

DELETE FROM permissions
WHERE name IN (
    'review:create',
    'review:reply',
    'review:delete:any'
)
AND NOT EXISTS (
    SELECT 1
    FROM role_permissions rp
    WHERE rp.permission_id = permissions.id
);
