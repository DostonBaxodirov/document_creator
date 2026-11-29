-- Taqdimotdagi "Foydalanilgan adabiyotlar" slaydi:
--   sessions.with_references — foydalanuvchi adabiyotlar kerakligini tanlagani
--                              (har bir yangi buyurtmada tozalanadi).
--
-- Sxema GORM AutoMigrate yaratadigan ko'rinishni aynan takrorlaydi
-- (TestMigrateMatchesAutoMigrate): yangi ustun jadval oxiriga qo'shiladi.
-- Buyruqlar IF NOT EXISTS bilan yozilgan.

-- +goose Up

ALTER TABLE sessions ADD COLUMN IF NOT EXISTS with_references boolean NOT NULL DEFAULT false;

-- +goose Down

ALTER TABLE sessions DROP COLUMN IF EXISTS with_references;
