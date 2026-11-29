package storage

// Fikr-mulohaza va adminga murojaatlar: foydalanuvchi tayyor fayl ostidagi
// tugma orqali yozgan xabarlar va adminlarning ularga javoblari. Barcha
// xabarlar (ikkala tomondan) bitta jadvalda — suhbat foydalanuvchi bo'yicha
// (UserID) va javoblar qaysi xabarga ekani (ReplyToID) bo'yicha tiklanadi.

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Xabar turlari. Qiymatlar bazada saqlanadi, shuning uchun o'zgartirmang.
const (
	FeedbackKindFeedback = "feedback" // foydalanuvchi: tayyor ish haqida fikr-mulohaza
	FeedbackKindSupport  = "support"  // foydalanuvchi: adminga murojaat (savol, muammo)
	FeedbackKindFollowup = "followup" // foydalanuvchi: admin javobiga javob
	FeedbackKindReply    = "reply"    // admin javobi
)

// FeedbackMessage — murojaatlar suhbatidagi bitta xabar.
type FeedbackMessage struct {
	ID uint `gorm:"primaryKey"`
	// UserID — murojaat egasi (foydalanuvchi) Telegram ID si; admin javobida
	// ham — javob kimga yuborilgani.
	UserID   int64  `gorm:"not null;index"`
	Username string `gorm:"size:64"`
	// Kind — FeedbackKind* qiymatlaridan biri.
	Kind string `gorm:"size:16;not null"`
	// AdminID — javob bergan adminning Telegram ID si (foydalanuvchi xabarida 0).
	AdminID int64 `gorm:"not null;default:0"`
	// ReplyToID — admin javobi qaysi xabarga (foydalanuvchi xabarida nil).
	ReplyToID *uint `gorm:"index"`
	// OrderID — xabar qaysi buyurtma (tayyor fayl) haqida (bo'lmasligi mumkin:
	// to'lov tizimi o'chirilgan bo'lsa buyurtmalar yaratilmaydi).
	OrderID *uint
	Text    string `gorm:"type:text;not null"`

	CreatedAt time.Time
	// AnsweredAt — foydalanuvchi xabariga birinchi admin javobi vaqti
	// (javob berilmagan bo'lsa va admin javobining o'zida — nil).
	AnsweredAt *time.Time
}

// FromAdmin xabar admin javobi ekanini bildiradi.
func (m *FeedbackMessage) FromAdmin() bool { return m.Kind == FeedbackKindReply }

// FeedbackRepository murojaatlarni saqlaydi.
type FeedbackRepository struct {
	db *gorm.DB
}

// NewFeedbackRepository yangi repozitoriy yaratadi.
func NewFeedbackRepository(db *gorm.DB) *FeedbackRepository {
	return &FeedbackRepository{db: db}
}

// Create foydalanuvchi xabarini saqlaydi (m.ID to'ldiriladi).
func (r *FeedbackRepository) Create(ctx context.Context, m *FeedbackMessage) error {
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("storage: murojaatni saqlab bo'lmadi: %w", err)
	}
	return nil
}

// Get xabarni ID bo'yicha qaytaradi. Topilmasa gorm.ErrRecordNotFound o'ralgan xato qaytadi.
func (r *FeedbackRepository) Get(ctx context.Context, id uint) (*FeedbackMessage, error) {
	var m FeedbackMessage
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		return nil, fmt.Errorf("storage: murojaatni o'qib bo'lmadi: %w", err)
	}
	return &m, nil
}

// AddReply admin javobini to xabariga bog'lab saqlaydi va to ga hali javob
// berilmagan bo'lsa, AnsweredAt ni qo'yadi (bitta tranzaksiyada).
func (r *FeedbackRepository) AddReply(ctx context.Context, to *FeedbackMessage, adminID int64, text string) (*FeedbackMessage, error) {
	reply := &FeedbackMessage{
		UserID: to.UserID, Username: to.Username, Kind: FeedbackKindReply,
		AdminID: adminID, ReplyToID: &to.ID, OrderID: to.OrderID, Text: text,
	}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(reply).Error; err != nil {
			return err
		}
		return tx.Model(&FeedbackMessage{}).
			Where("id = ? AND answered_at IS NULL", to.ID).
			Update("answered_at", reply.CreatedAt).Error
	})
	if err != nil {
		return nil, fmt.Errorf("storage: javobni saqlab bo'lmadi: %w", err)
	}
	return reply, nil
}
