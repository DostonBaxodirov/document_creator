-- Admin yozgan istalgan xabarni hammaga yuborish (/elon):
--   broadcasts.source_message_id — e'lon qilinayotgan xabar (admin chatidagi
--                                  xabar ID si; oluvchilarga nusxasi boradi);
--   idx_broadcasts_running       — endi turidan qat'i nazar bir vaqtda faqat
--                                  bitta e'lon yuboriladi (avval — har bir
--                                  turdan bittadan): ikkita parallel e'lon
--                                  Telegram tezlik cheklovidan oshib ketadi.
--
-- Sxema GORM AutoMigrate yaratadigan ko'rinishni aynan takrorlaydi
-- (TestMigrateMatchesAutoMigrate): yangi ustun jadval oxiriga qo'shiladi.
-- Avval faqat taklif e'loni bo'lgani uchun "running" yozuv ko'pi bilan
-- bitta — yangi unique indeks xatosiz yaratiladi.

-- +goose Up

ALTER TABLE broadcasts ADD COLUMN IF NOT EXISTS source_message_id bigint NOT NULL DEFAULT 0;

DROP INDEX IF EXISTS idx_broadcasts_running;
CREATE UNIQUE INDEX IF NOT EXISTS idx_broadcasts_running ON broadcasts (status) WHERE status = 'running';

-- +goose Down

DROP INDEX IF EXISTS idx_broadcasts_running;
CREATE UNIQUE INDEX IF NOT EXISTS idx_broadcasts_running ON broadcasts (kind) WHERE status = 'running';
ALTER TABLE broadcasts DROP COLUMN IF EXISTS source_message_id;
