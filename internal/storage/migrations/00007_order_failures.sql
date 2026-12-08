-- Tayyorlanmay qolgan buyurtmalar (admin /xatolar bilan ko'radi):
--   orders.fail_count — generatsiya necha marta xato bilan tugagani
--                       (bot qayta ishga tushib uzilganlari ham);
--   orders.last_error — oxirgi xato sababi (admin uchun);
--   orders.failed_at  — oxirgi xato vaqti.
--
-- Sxema GORM AutoMigrate yaratadigan ko'rinishni aynan takrorlaydi
-- (TestMigrateMatchesAutoMigrate): yangi ustunlar jadval oxiriga qo'shiladi.

-- +goose Up

ALTER TABLE orders ADD COLUMN IF NOT EXISTS fail_count bigint NOT NULL DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS last_error varchar(512);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS failed_at timestamptz;

-- +goose Down

ALTER TABLE orders DROP COLUMN IF EXISTS failed_at;
ALTER TABLE orders DROP COLUMN IF EXISTS last_error;
ALTER TABLE orders DROP COLUMN IF EXISTS fail_count;
