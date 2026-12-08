package bot

// /xatolar — tayyorlanmay qolgan buyurtmalar: to'langan (yoki bonus hisobidan
// rasmiylashtirilgan), lekin generatsiya xato bilan tugagani yoki bot qayta
// ishga tushib uzilib qolgani uchun foydalanuvchiga «Qayta urinish» tugmasi
// yuborilgan buyurtmalar. Har bir xato paytida adminlarga alohida xabar ham
// keladi (notify.go); bu buyruq ularning joriy ro'yxatini ko'rsatadi —
// yetkazilgan buyurtma ro'yxatdan chiqadi.

import (
	"context"
	"fmt"
	"html"
	"strings"
	"time"
	"unicode/utf8"

	tele "gopkg.in/telebot.v3"

	"telegram-presentation-bot/internal/storage"
	"telegram-presentation-bot/internal/textutil"
	"telegram-presentation-bot/internal/tz"
)

const (
	// maxRetryOrders — /xatolar bir martada o'qiydigan buyurtmalar soni
	// (sig'maganlari baribir "yana N ta" deb ko'rsatiladi).
	maxRetryOrders = 30
	// maxRetryErrRunes — ro'yxatdagi xato matni uzunligi.
	maxRetryErrRunes = 200
	// maxRetryTopicRunes — ro'yxatdagi mavzu uzunligi.
	maxRetryTopicRunes = 120
)

const msgNoFailedOrders = "✅ Tayyorlanmay qolgan buyurtma yo'q."

// onFailedOrders /xatolar — tayyorlanmay qolgan buyurtmalar ro'yxati.
func (h *Handler) onFailedOrders(c tele.Context) error {
	if ok, err := h.requireAdmin(c); !ok {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	list, total, err := h.billing.ListRetryOrders(ctx, string(StateConfirm), maxRetryOrders)
	if err != nil {
		return err
	}
	return c.Send(retryOrdersText(list, total, time.Now()))
}

// retryOrdersText ro'yxat matni (oxirgi xatosi yangilari birinchi);
// Telegram chegarasiga sig'maganlari "yana N ta" deb qirqiladi.
func retryOrdersText(list []storage.RetryOrder, total int, now time.Time) string {
	if total == 0 {
		return msgNoFailedOrders
	}
	var b strings.Builder
	fmt.Fprintf(&b, "⚠️ <b>Tayyorlanmay qolgan buyurtmalar: %d ta</b>\n", total)
	fmt.Fprintf(&b, "🕒 %s holatiga (Toshkent vaqti), oxirgi xatosi yangilari birinchi.\n",
		now.In(tz.Tashkent).Format(dateTimeLayout))
	b.WriteString("Foydalanuvchiga yozish — «profil» havolasi orqali.\n")
	for i := range list {
		entry := "\n" + retryOrderEntry(&list[i])
		if utf8.RuneCountInString(b.String())+utf8.RuneCountInString(entry) > maxReportRunes {
			fmt.Fprintf(&b, "\n… yana %d ta (eskiroqlari).", total-i)
			return b.String()
		}
		b.WriteString(entry)
	}
	if rest := total - len(list); rest > 0 {
		fmt.Fprintf(&b, "\n… yana %d ta (eskiroqlari).", rest)
	}
	return strings.TrimRight(b.String(), "\n")
}

// retryOrderEntry bitta buyurtma: holati, mijoz, ish, narx, urinishlar va xato.
func retryOrderEntry(o *storage.RetryOrder) string {
	e := html.EscapeString
	var b strings.Builder
	fmt.Fprintf(&b, "<b>#%d</b> · %s\n", o.ID, retryStateLabel(o.SessionState))
	b.WriteString(customerLine(o.TelegramUserID, o.Username) + "\n")
	fmt.Fprintf(&b, "📌 %s%s\n", e(orderLabel(o.WorkType, o.Kind)), volumeSuffix(o.WorkType, o.Volume))
	if o.Topic != "" {
		fmt.Fprintf(&b, "📝 %s\n", e(textutil.TruncateHard(o.Topic, maxRetryTopicRunes)))
	}
	b.WriteString("💰 " + orderPriceText(&o.Order))
	if o.FailCount > 0 {
		fmt.Fprintf(&b, " · 🔁 %d marta", o.FailCount)
	}
	at := o.UpdatedAt
	if o.FailedAt != nil {
		at = *o.FailedAt
	}
	fmt.Fprintf(&b, " · 🕒 %s\n", at.In(tz.Tashkent).Format(dateTimeLayout))
	if o.LastError != "" {
		fmt.Fprintf(&b, "❗ <code>%s</code>\n", e(textutil.TruncateHard(o.LastError, maxRetryErrRunes)))
	} else {
		b.WriteString("❗ xato sababi qayd etilmagan\n")
	}
	return b.String()
}

// retryStateLabel foydalanuvchi sessiyasining holatiga qarab buyurtma qayerda turgani.
func retryStateLabel(state string) string {
	switch State(state) {
	case StateConfirm:
		return "⏳ foydalanuvchi «Qayta urinish» ni hali bosmagan"
	case StateGenerating:
		return "🔄 hozir qayta tayyorlanmoqda"
	case "":
		return "💳 foydalanuvchi boshqa ish boshlagan — to'lovi keyingi buyurtmasida ishlatiladi"
	}
	return "holat: " + html.EscapeString(state)
}

// orderPriceText buyurtma narxi: "10 000 so'm", bonus bilan yoki bepul.
func orderPriceText(o *storage.Order) string {
	switch {
	case o.IsFree:
		return "🎁 bepul sinov"
	case o.Bonus() && o.Price == 0:
		return "🎁 taklif bonusi hisobidan (" + formatSum(o.Discount) + ")"
	}
	return formatSum(o.Price) + bonusSuffix(o)
}
