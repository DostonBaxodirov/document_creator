package storage

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestFeedbackRepository(t *testing.T) {
	ctx := context.Background()
	r := NewFeedbackRepository(testDB(t))

	order := uint(45)
	m := &FeedbackMessage{UserID: 7, Username: "vali", Kind: FeedbackKindSupport, OrderID: &order, Text: "Fayl ochilmayapti\nyordam bering"}
	if err := r.Create(ctx, m); err != nil || m.ID == 0 {
		t.Fatalf("Create: %+v %v", m, err)
	}
	got, err := r.Get(ctx, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != m.Text || got.Kind != FeedbackKindSupport || *got.OrderID != order || got.AnsweredAt != nil || got.FromAdmin() {
		t.Errorf("o'qilgan xabar: %+v", got)
	}

	reply, err := r.AddReply(ctx, got, 99, "Qayta yuboramiz")
	if err != nil {
		t.Fatal(err)
	}
	if !reply.FromAdmin() || reply.UserID != 7 || reply.AdminID != 99 || *reply.ReplyToID != m.ID || *reply.OrderID != order {
		t.Errorf("javob: %+v", reply)
	}
	answered, _ := r.Get(ctx, m.ID)
	if answered.AnsweredAt == nil {
		t.Fatal("javobdan keyin AnsweredAt qo'yilishi kerak")
	}
	// Ikkinchi javob birinchi javob vaqtini o'zgartirmaydi.
	first := *answered.AnsweredAt
	if _, err := r.AddReply(ctx, answered, 100, "Yana bir javob"); err != nil {
		t.Fatal(err)
	}
	if again, _ := r.Get(ctx, m.ID); !again.AnsweredAt.Equal(first) {
		t.Errorf("AnsweredAt o'zgardi: %v → %v", first, again.AnsweredAt)
	}

	if _, err := r.Get(ctx, 999999); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("yo'q xabar: err = %v", err)
	}
}
