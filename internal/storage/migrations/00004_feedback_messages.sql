-- Fikr-mulohaza va adminga murojaatlar:
--   feedback_messages          — foydalanuvchi xabarlari va adminlarning
--                                ularga javoblari (bitta jadvalda);
--   sessions.feedback_kind     — foydalanuvchi yozayotgan xabar turi;
--   sessions.feedback_order_id — xabar qaysi buyurtma haqida.
--
-- Sxema GORM AutoMigrate yaratadigan ko'rinishni aynan takrorlaydi
-- (TestMigrateMatchesAutoMigrate): yangi ustunlar jadval oxiriga qo'shiladi,
-- indeks nomlari GORM nomlari bilan. Buyruqlar IF NOT EXISTS bilan yozilgan.

-- +goose Up

ALTER TABLE sessions ADD COLUMN IF NOT EXISTS feedback_kind varchar(16);
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS feedback_order_id bigint;

CREATE TABLE IF NOT EXISTS feedback_messages (
    id bigserial,
    user_id bigint NOT NULL,
    username varchar(64),
    kind varchar(16) NOT NULL,
    admin_id bigint NOT NULL DEFAULT 0,
    reply_to_id bigint,
    order_id bigint,
    text text NOT NULL,
    created_at timestamptz,
    answered_at timestamptz,
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS idx_feedback_messages_user_id ON feedback_messages (user_id);
CREATE INDEX IF NOT EXISTS idx_feedback_messages_reply_to_id ON feedback_messages (reply_to_id);

-- +goose Down

DROP TABLE IF EXISTS feedback_messages;
ALTER TABLE sessions DROP COLUMN IF EXISTS feedback_order_id;
ALTER TABLE sessions DROP COLUMN IF EXISTS feedback_kind;
