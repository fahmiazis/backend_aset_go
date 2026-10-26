-- +goose Up

-- +goose StatementBegin
-- Rilis APK aplikasi mobile. build_number = versionCode Android (angka di
-- belakang "+" pada pubspec version) — itu yang dibandingkan app untuk
-- menentukan ada versi baru atau tidak.
CREATE TABLE IF NOT EXISTS app_releases (
    id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    version_name   VARCHAR(50)     NOT NULL,
    build_number   INT UNSIGNED    NOT NULL,
    release_notes  TEXT            NULL,
    file_name      VARCHAR(255)    NOT NULL,
    file_path      VARCHAR(500)    NOT NULL,
    file_size      BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_by     VARCHAR(100)    NULL,
    created_at     DATETIME(3)     NULL,
    updated_at     DATETIME(3)     NULL,
    UNIQUE KEY uq_app_releases_build_number (build_number)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
-- +goose StatementEnd

-- +goose StatementBegin
-- Menu Release APK di bawah grup Settings. Tulis dijaga RequireRole("admin"),
-- permission di bawah hanya menentukan tampil tidaknya menu di sidebar.
INSERT INTO menus (id, parent_id, name, menu_type, path, route_path, icon_name, order_index, status, created_at, updated_at)
SELECT UUID(),
       (SELECT id FROM (SELECT id FROM menus WHERE name = 'Settings' AND menu_type = 'group' AND deleted_at IS NULL LIMIT 1) g),
       'Release APK', 'page',
       '/dashboard/app-release', '/app-releases',
       'lucide:smartphone', 2, 'active', NOW(), NOW()
WHERE NOT EXISTS (
    SELECT 1 FROM (SELECT * FROM menus) m
    WHERE m.route_path = '/app-releases' AND m.deleted_at IS NULL
);
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO menu_permissions (id, menu_id, permission_id, created_at, updated_at)
SELECT UUID(), m.id, p.id, NOW(), NOW()
FROM menus m
JOIN permissions p ON p.value IN ('read', 'write', 'delete')
WHERE m.route_path = '/app-releases'
  AND m.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM (SELECT * FROM menu_permissions) mp
      WHERE mp.menu_id = m.id AND mp.permission_id = p.id
  );
-- +goose StatementEnd

-- +goose StatementBegin
-- Langsung tampil di sidebar admin, supaya tidak perlu assign manual dulu.
INSERT INTO role_menus (id, role_id, menu_id, permissions, created_at, updated_at)
SELECT UUID(), r.id, m.id, '["read","write","delete"]', NOW(), NOW()
FROM roles r
JOIN menus m ON m.route_path = '/app-releases' AND m.deleted_at IS NULL
WHERE r.name = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM (SELECT * FROM role_menus) rm
      WHERE rm.role_id = r.id AND rm.menu_id = m.id
  );
-- +goose StatementEnd

-- +goose Down

-- +goose StatementBegin
DELETE rm FROM role_menus rm
JOIN menus m ON m.id = rm.menu_id
WHERE m.route_path = '/app-releases';
-- +goose StatementEnd

-- +goose StatementBegin
DELETE mp FROM menu_permissions mp
JOIN menus m ON m.id = mp.menu_id
WHERE m.route_path = '/app-releases';
-- +goose StatementEnd

-- +goose StatementBegin
DELETE FROM menus WHERE route_path = '/app-releases';
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS app_releases;
-- +goose StatementEnd
