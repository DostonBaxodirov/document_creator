package storage

// Tayyorlanmay qolgan buyurtmalar: generatsiya xato bilan tugaganda (yoki bot
// qayta ishga tushib, ish uzilib qolganda) foydalanuvchiga «Qayta urinish»
// tugmasi yuboriladi, buyurtmaning o'zida esa xato qayd etiladi — admin
// bunday buyurtmalarni /xatolar bilan ko'radi.

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"telegram-presentation-bot/internal/textutil"
)

// maxLastErrorRunes — orders.last_error ustuni uzunligi (varchar(512)).
const maxLastErrorRunes = 512

// MarkOrderFailed to'langan (hali yetkazilmagan) buyurtmada urinishlar
// sonini oshiradi va oxirgi xato sababi hamda vaqtini yozadi. Buyurtma
// "paid" holatida bo'lmasa (yetkazilgan, bekor qilingan) hech narsa
// o'zgarmaydi va false qaytadi.
func (r *BillingRepository) MarkOrderFailed(ctx context.Context, id uint, reason string) (bool, error) {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Exec(`UPDATE orders
		SET fail_count = fail_count + 1, last_error = ?, failed_at = ?, updated_at = ?
		WHERE id = ? AND status = ?`,
		textutil.TruncateHard(reason, maxLastErrorRunes), now, now, id, OrderPaid)
	if res.Error != nil {
		return false, fmt.Errorf("storage: buyurtma xatosini yozib bo'lmadi: %w", res.Error)
	}
	return res.RowsAffected == 1, nil
}

// RetryOrder — tayyorlanmay qolgan buyurtma: to'langan (yoki bonus hisobidan
// rasmiylashtirilgan), lekin fayl hali yetkazilmagan.
type RetryOrder struct {
	Order
	// Username — buyurtma egasining Telegram username'i (users jadvalidan).
	Username string
	// SessionState — egasining sessiyasi shu buyurtmada turgan bo'lsa, uning
	// holati (masalan, «Qayta urinish» kutilmoqda yoki qayta tayyorlanmoqda);
	// bo'sh — foydalanuvchi boshqa ish boshlagan (to'lov keyingi buyurtmasida
	// FindCredit orqali ishlatiladi).
	SessionState string
}

// ListRetryOrders tayyorlanmay qolgan buyurtmalarni (oxirgi xatosi yangilari
// birinchi) qaytaradi: "paid" holatidagi va kamida bir marta xato bilan
// tugagan buyurtmalar hamda egasining sessiyasi waitingState holatida shu
// buyurtmada turganlari (foydalanuvchiga «Qayta urinish» tugmasi yuborilgan —
// masalan, to'lov tasdiqlangan, lekin generatsiya boshlanmay qolgan).
// limit > 0 bo'lsa, ko'pi bilan shuncha yozuv; total — jami soni.
func (r *BillingRepository) ListRetryOrders(ctx context.Context, waitingState string, limit int) (list []RetryOrder, total int, err error) {
	base := func() *gorm.DB {
		return r.db.WithContext(ctx).Table("orders").
			Joins("LEFT JOIN sessions ON sessions.user_id = orders.telegram_user_id AND sessions.order_id = orders.id").
			Where("orders.status = ? AND (orders.fail_count > 0 OR sessions.state = ?)", OrderPaid, waitingState)
	}
	var n int64
	if err := base().Count(&n).Error; err != nil {
		return nil, 0, fmt.Errorf("storage: tayyorlanmagan buyurtmalarni sanab bo'lmadi: %w", err)
	}
	q := base().
		Select("orders.*, COALESCE(users.username, '') AS username, COALESCE(sessions.state, '') AS session_state").
		Joins("LEFT JOIN users ON users.id = orders.user_id").
		Order("COALESCE(orders.failed_at, orders.updated_at) DESC, orders.id DESC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	if err := q.Scan(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("storage: tayyorlanmagan buyurtmalarni o'qib bo'lmadi: %w", err)
	}
	return list, int(n), nil
}
