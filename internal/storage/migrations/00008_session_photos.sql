-- Taqdimot rejimi (rasmli yoki rasmsiz):
--   sessions.with_photos — foydalanuvchi rasmli taqdimot tanlagani
--                          (har bir yangi buyurtmada tozalanadi).
--
-- Sxema GORM AutoMigrate yaratadigan ko'rinishni aynan takrorlaydi
-- (TestMigrateMatchesAutoMigrate): yangi ustun jadval oxiriga qo'shiladi.
--
-- Avval rejim alohida so'ralmas edi — rasmli dizayn (yoki maxsus dizayn)
-- tanlangan sessiyalar rasmli rejimda deb belgilanadi: yo'lda turgan va
-- to'langan buyurtmalar rasmlarini yo'qotmaydi. Dizayn tanlash bosqichidagi
-- taqdimotlar esa rejim savoliga qaytariladi (eski tugmalarda barcha
-- dizaynlar bor edi).

-- +goose Up

ALTER TABLE sessions ADD COLUMN IF NOT EXISTS with_photos boolean NOT NULL DEFAULT false;

UPDATE sessions SET with_photos = true
 WHERE work_type = 'presentation'
   AND design IN ('jurnal', 'tabiat', 'okean', 'shom', 'panorama', 'custom');

UPDATE sessions SET state = 'await_photos'
 WHERE state = 'await_design' AND work_type = 'presentation';

-- +goose Down

UPDATE sessions SET state = 'await_design' WHERE state = 'await_photos';

ALTER TABLE sessions DROP COLUMN IF EXISTS with_photos;
