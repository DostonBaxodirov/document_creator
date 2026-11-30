-- Rezyume va obyektivka anketalari:
--   sessions.form — foydalanuvchi kiritgan anketa ma'lumotlari (JSON matn,
--                   internal/cv.Form). Buyurtma yetkazilgach ham saqlanadi.
--
-- Sxema GORM AutoMigrate yaratadigan ko'rinishni aynan takrorlaydi
-- (TestMigrateMatchesAutoMigrate): yangi ustun jadval oxiriga qo'shiladi.
-- Buyruqlar IF NOT EXISTS bilan yozilgan.

-- +goose Up

ALTER TABLE sessions ADD COLUMN IF NOT EXISTS form text;

-- +goose Down

ALTER TABLE sessions DROP COLUMN IF EXISTS form;
