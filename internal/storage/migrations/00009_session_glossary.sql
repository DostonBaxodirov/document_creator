-- Taqdimot oxiridagi izohli lug'at (atamalar va kalit so'zlar):
--   sessions.glossary — tarjima va izohlar yoziladigan til (lang.Code;
--                       bo'sh — lug'atsiz). Har bir yangi buyurtmada tozalanadi.
--
-- Sxema GORM AutoMigrate yaratadigan ko'rinishni aynan takrorlaydi
-- (TestMigrateMatchesAutoMigrate): yangi ustun jadval oxiriga qo'shiladi.
-- Buyruqlar IF NOT EXISTS bilan yozilgan.

-- +goose Up

ALTER TABLE sessions ADD COLUMN IF NOT EXISTS glossary varchar(16);

-- +goose Down

ALTER TABLE sessions DROP COLUMN IF EXISTS glossary;
