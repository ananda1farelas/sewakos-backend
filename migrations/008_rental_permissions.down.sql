@'
-- No-op intentionally.
-- Rental permissions are also seeded by migration 003_create_rbac.
-- Do not delete them here because they are still owned by migration 003.
'@ | Set-Content migrations/008_rental_permissions.down.sql