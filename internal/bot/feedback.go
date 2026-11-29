package bot

// feedback.go — fikr-mulohaza va adminga murojaat.
//
// Tayyor fayldan keyingi «Tayyor!» xabarida ikkita tugma bor: «⭐ Fikr
// bildirish» va «✉️ Adminga yozish». Tugma bosilgach bot foydalanuvchi
// xabarini kutadi (holat await_feedback); xabar bazaga (feedback_messages)
// yoziladi va barcha adminlarga «↩️ Javob berish» tugmasi bilan yuboriladi.
//
// Javoblar holatsiz: bot yuboradigan har bir murojaat xabarida "Murojaat #N"
// yozuvi bor. Admin shunday xabarga reply qilib yozsa — javob foydalanuvchiga
// boradi; foydalanuvchi admin javobiga reply qilsa — adminlarga yangi xabar
// boradi. «↩️ Javob berish» tugmasi shu yozuvli xabarni ForceReply bilan
// yuboradi (javob maydoni o'zi ochiladi). Shu tufayli adminning o'z buyurtma
// jarayoni buzilmaydi, bir nechta admin bir vaqtda javob bera oladi va bot
// qayta ishga tushsa ham hech narsa yo'qolmaydi.

import (
	"context"
	"errors"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.uber.org/zap"
	tele "gopkg.in/telebot.v3"
	"gorm.io/gorm"

	"telegram-presentation-bot/internal/storage"
	"telegram-presentation-bot/internal/textutil"
	"telegram-presentation-bot/internal/tz"
)

const (
	cbFeedback = "fb"    // foydalanuvchi: fikr yoki murojaat yozish (data — tur|buyurtma ID, 0 — buyurtmasiz)
	cbFbReply  = "fb_re" // admin: murojaatga javob berish (data — xabar ID)

	btnFeedback = "⭐ Fikr bildirish"
	btnSupport  = "✉️ Adminga yozish"
	btnFollowup = "✍️ Javob yozish"

	// maxFeedbackRunes — foydalanuvchi xabari uzunligi: admin xabari
	// sarlavhasi bilan birga Telegram chegarasiga (4096) sig'ishi kerak.
	maxFeedbackRunes = 3000
	// maxReplyRunes — admin javobi uzunligi (foydalanuvchiga iqtibos bilan boradi).
	maxReplyRunes = 3500
	// feedbackQuoteRunes — admin javobida foydalanuvchi xabaridan iqtibos.
	feedbackQuoteRunes = 300
)

// feedbackRefRe — bot xabaridagi murojaat raqami ("Murojaat #12").
var feedbackRefRe = regexp.MustCompile(`Murojaat #(\d+)`)

// feedbackOn murojaatlar yoqilganini bildiradi (ombor va adminlar ro'yxati kerak).
func (h *Handler) feedbackOn() bool { return h.feedback != nil && h.billing != nil }

// feedbackKinds — foydalanuvchi yozadigan xabar turlari: belgi, admin uchun
// nomi, so'rov va tasdiq matnlari.
var feedbackKinds = map[string]struct {
	icon, title, prompt, thanks string
}{
	storage.FeedbackKindFeedback: {
		icon: "⭐", title: "Fikr-mulohaza",
		prompt: "⭐ <b>Fikr-mulohazangizni yozing</b>\n\n" +
			"Ish sizga yoqdimi? Nimani yaxshilashimiz mumkin? Xabaringiz adminga yuboriladi.",
		thanks: "🙏 Fikringiz uchun rahmat! Xabaringiz adminga yetkazildi (Murojaat #%d).",
	},
	storage.FeedbackKindSupport: {
		icon: "✉️", title: "Adminga murojaat",
		prompt: "✉️ <b>Adminga xabaringizni yozing</b>\n\n" +
			"Savol, muammo yoki taklifingizni bitta xabarda yozing — admin javobi shu chatga keladi.",
		thanks: "✅ Xabaringiz adminga yuborildi (Murojaat #%d). Javob shu chatga keladi.",
	},
	storage.FeedbackKindFollowup: {
		icon: "↪️", title: "Admin javobiga javob",
		prompt: "✍️ <b>Javobingizni yozing</b> — u adminga yuboriladi.",
		thanks: "✅ Xabaringiz adminga yuborildi (Murojaat #%d). Javob shu chatga keladi.",
	},
}

// ---------------------------------------------------------------------------
// Tugmalar
// ---------------------------------------------------------------------------

// doneKeyboard «Tayyor!» xabari tugmalari: fikr bildirish va adminga yozish
// (orderID — yetkazilgan buyurtma, nil bo'lishi mumkin) hamda do'stlarni
// taklif qilish. Birorta ham tugma bo'lmasa — nil.
func (h *Handler) doneKeyboard(orderID *uint) *tele.ReplyMarkup {
	m := &tele.ReplyMarkup{}
	var rows []tele.Row
	if h.feedbackOn() {
		ref := orderRef(orderID)
		rows = append(rows, m.Row(
			m.Data(btnFeedback, cbFeedback, storage.FeedbackKindFeedback, ref),
			m.Data(btnSupport, cbFeedback, storage.FeedbackKindSupport, ref)))
	}
	if h.referralOn() {
		rows = append(rows, m.Row(m.Data(referralButton, cbReferral)))
	}
	if len(rows) == 0 {
		return nil
	}
	m.Inline(rows...)
	return m
}

// followupKeyboard admin javobi ostidagi «✍️ Javob yozish» tugmasi.
func followupKeyboard(about *storage.FeedbackMessage) *tele.ReplyMarkup {
	m := &tele.ReplyMarkup{}
	m.Inline(m.Row(m.Data(btnFollowup, cbFeedback, storage.FeedbackKindFollowup, orderRef(about.OrderID))))
	return m
}

// feedbackReplyKeyboard admin xabari ostidagi «↩️ Javob berish» tugmasi.
func feedbackReplyKeyboard(id uint) *tele.ReplyMarkup {
	m := &tele.ReplyMarkup{}
	m.Inline(m.Row(m.Data("↩️ Javob berish", cbFbReply, strconv.FormatUint(uint64(id), 10))))
	return m
}

// orderRef buyurtma ID sining tugmadagi ko'rinishi (nil — "0").
func orderRef(id *uint) string {
	if id == nil {
		return "0"
	}
	return strconv.FormatUint(uint64(*id), 10)
}

// parseFeedbackData «tur|buyurtma ID» ni o'qiydi (buyurtma 0 — nil).
func parseFeedbackData(data string) (kind string, orderID *uint, ok bool) {
	kind, ref, _ := strings.Cut(data, "|")
	if _, known := feedbackKinds[kind]; !known {
		return "", nil, false
	}
	n, err := strconv.ParseUint(ref, 10, 32)
	if err != nil {
		return "", nil, false
	}
	if n > 0 {
		id := uint(n)
		orderID = &id
	}
	return kind, orderID, true
}

// ---------------------------------------------------------------------------
// Foydalanuvchi
// ---------------------------------------------------------------------------

// onFeedback «⭐ Fikr bildirish», «✉️ Adminga yozish» va «✍️ Javob yozish»
// tugmalari: bot foydalanuvchi xabarini kutadi. Buyurtma jarayoni o'rtasida
// ishlamaydi — avval uni yakunlash yoki bekor qilish kerak.
func (h *Handler) onFeedback(c tele.Context) error {
	kind, orderID, ok := parseFeedbackData(c.Data())
	if !ok || !h.feedbackOn() {
		return c.Respond(&tele.CallbackResponse{Text: msgStaleButton})
	}
	defer h.lock(c.Sender().ID)()
	ctx, cancel := requestContext()
	defer cancel()

	s, err := h.loadSession(ctx, c)
	if err != nil {
		return err
	}
	switch State(s.State) {
	case StateIdle, "", StateFeedback:
	default:
		return c.Respond(&tele.CallbackResponse{Text: msgFeedbackBusy, ShowAlert: true})
	}
	s.State, s.FeedbackKind, s.FeedbackOrderID = string(StateFeedback), kind, orderID
	if err := h.sessions.Save(ctx, s); err != nil {
		return err
	}
	_ = c.Respond()
	return c.Send(feedbackKinds[kind].prompt, cancelKeyboard())
}

// submitFeedback await_feedback holatidagi matn: xabar adminlarga yuboriladi
// va sessiya "idle" ga qaytadi. Foydalanuvchi qulfi ostida chaqiriladi.
func (h *Handler) submitFeedback(ctx context.Context, c tele.Context, s *storage.Session, text string) error {
	kind := s.FeedbackKind
	if _, ok := feedbackKinds[kind]; !ok {
		kind = storage.FeedbackKindSupport
	}
	sent, err := h.sendFeedback(ctx, c, kind, s.FeedbackOrderID, text)
	if err != nil || !sent {
		return err
	}
	if err := h.resetToIdle(ctx, s); err != nil {
		h.log.Error("feedback: failed to reset session", zap.Int64("user_id", s.UserID), zap.Error(err))
	}
	return nil
}

// sendFeedback foydalanuvchi xabarini saqlaydi, adminlarga yuboradi va
// foydalanuvchiga tasdiq beradi. sent=false — xabar qabul qilinmadi
// (sababi foydalanuvchiga yuborilgan).
func (h *Handler) sendFeedback(ctx context.Context, c tele.Context, kind string, orderID *uint, text string) (sent bool, err error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return false, c.Send(msgTextOnly)
	}
	if n := utf8.RuneCountInString(text); n > maxFeedbackRunes {
		return false, c.Send(fmt.Sprintf("⚠️ Xabar juda uzun (%d belgi). Iltimos, %d belgigacha qisqartirib yuboring.", n, maxFeedbackRunes))
	}
	m := &storage.FeedbackMessage{UserID: c.Sender().ID, Username: c.Sender().Username, Kind: kind, OrderID: orderID, Text: text}
	if err := h.feedback.Create(ctx, m); err != nil {
		return false, err
	}
	h.log.Info("feedback received", append(userFields(c), zap.Uint("feedback_id", m.ID), zap.String("kind", kind))...)
	if h.toAdmins(h.feedbackNotice(ctx, m), feedbackReplyKeyboard(m.ID)) == 0 {
		h.log.Warn("no admin received feedback", zap.Uint("feedback_id", m.ID))
	}
	return true, c.Send(fmt.Sprintf(feedbackKinds[kind].thanks, m.ID))
}

// ---------------------------------------------------------------------------
// Reply orqali javoblar (admin va foydalanuvchi)
// ---------------------------------------------------------------------------

// tryFeedbackReply xabar botning murojaat xabariga ("Murojaat #N") reply
// bo'lsa, uni qayta ishlaydi: admin yozsa — foydalanuvchiga javob,
// murojaat egasi yozsa — adminlarga yangi xabar. Boshqa holatlarda false
// (xabar odatdagi FSM bo'yicha qayta ishlanadi).
func (h *Handler) tryFeedbackReply(c tele.Context, text string) (bool, error) {
	if !h.feedbackOn() {
		return false, nil
	}
	id, ok := feedbackRef(c.Message().ReplyTo, h.bot.Me)
	if !ok {
		return false, nil
	}
	ctx, cancel := requestContext()
	defer cancel()
	m, err := h.feedback.Get(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return true, err
	}
	admin, err := h.billing.IsAdmin(ctx, c.Sender().ID)
	if err != nil {
		return true, err
	}
	if admin {
		return true, h.answerFeedback(ctx, c, m, text)
	}
	if m.UserID != c.Sender().ID {
		return false, nil // boshqa foydalanuvchining murojaati
	}
	_, err = h.sendFeedback(ctx, c, storage.FeedbackKindFollowup, m.OrderID, text)
	return true, err
}

// feedbackRef reply qilingan bot xabaridagi murojaat raqami. Xabar botniki
// bo'lmasa (me — bot akkaunti) yoki raqam bo'lmasa — false.
func feedbackRef(rt *tele.Message, me *tele.User) (uint, bool) {
	if rt == nil {
		return 0, false
	}
	if me != nil && rt.Sender != nil && rt.Sender.ID != me.ID {
		return 0, false
	}
	src := rt.Text
	if src == "" {
		src = rt.Caption
	}
	mm := feedbackRefRe.FindStringSubmatch(src)
	if mm == nil {
		return 0, false
	}
	id, err := strconv.ParseUint(mm[1], 10, 32)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

// ---------------------------------------------------------------------------
// Admin
// ---------------------------------------------------------------------------

// onFeedbackReply «↩️ Javob berish» tugmasi: murojaat raqami yozilgan
// xabarni ForceReply bilan yuboradi — admin javobini unga reply qilib yozadi.
func (h *Handler) onFeedbackReply(c tele.Context) error {
	if ok, err := h.requireAdmin(c); !ok {
		return err
	}
	id, err := strconv.ParseUint(c.Data(), 10, 32)
	if err != nil || !h.feedbackOn() {
		return c.Respond(&tele.CallbackResponse{Text: msgStaleButton})
	}
	ctx, cancel := requestContext()
	defer cancel()
	m, err := h.feedback.Get(ctx, uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Respond(&tele.CallbackResponse{Text: "Murojaat topilmadi."})
	}
	if err != nil {
		return err
	}
	_ = c.Respond()
	text := fmt.Sprintf("↩️ <b>Murojaat #%d</b> ga javobingizni shu xabarga reply qilib yozing — u %s ga yuboriladi.",
		m.ID, userName(m.UserID, m.Username))
	if m.AnsweredAt != nil {
		text += "\nℹ️ Bu murojaatga allaqachon javob berilgan."
	}
	return c.Send(text, &tele.ReplyMarkup{ForceReply: true, Placeholder: "Javob matni"})
}

// answerFeedback admin javobini foydalanuvchiga yuboradi va saqlaydi.
func (h *Handler) answerFeedback(ctx context.Context, c tele.Context, m *storage.FeedbackMessage, text string) error {
	text = strings.TrimSpace(text)
	if n := utf8.RuneCountInString(text); n > maxReplyRunes {
		return c.Send(fmt.Sprintf("⚠️ Javob juda uzun (%d belgi). %d belgigacha qisqartiring.", n, maxReplyRunes))
	}
	if text == "" {
		return c.Send(msgTextOnly)
	}
	if _, err := h.bot.Send(&tele.Chat{ID: m.UserID}, userReplyText(m, text), followupKeyboard(m)); err != nil {
		h.log.Warn("feedback: failed to deliver reply", zap.Uint("feedback_id", m.ID), zap.Error(err))
		return c.Send(fmt.Sprintf("❌ Javobni yetkazib bo'lmadi (Murojaat #%d): foydalanuvchi botni bloklagan bo'lishi mumkin.", m.ID))
	}
	if _, err := h.feedback.AddReply(ctx, m, c.Sender().ID, text); err != nil {
		h.log.Error("feedback: failed to save reply", zap.Uint("feedback_id", m.ID), zap.Error(err))
		return c.Send(fmt.Sprintf("✅ Javob yuborildi (Murojaat #%d), lekin bazaga saqlanmadi.", m.ID))
	}
	h.log.Info("feedback answered", append(userFields(c), zap.Uint("feedback_id", m.ID))...)
	return c.Send(fmt.Sprintf("✅ Javob %s ga yuborildi (Murojaat #%d).", userName(m.UserID, m.Username), m.ID))
}

// ---------------------------------------------------------------------------
// Matnlar
// ---------------------------------------------------------------------------

// feedbackNotice yangi murojaat haqida admin xabari (buyurtma ma'lumoti bilan).
func (h *Handler) feedbackNotice(ctx context.Context, m *storage.FeedbackMessage) string {
	var order *storage.Order
	if m.OrderID != nil {
		o, err := h.billing.GetOrder(ctx, *m.OrderID)
		if err != nil {
			h.log.Warn("feedback: failed to load order", zap.Uint("order_id", *m.OrderID), zap.Error(err))
		} else {
			order = o
		}
	}
	return feedbackNoticeText(m, order, time.Now())
}

// feedbackNoticeText: murojaat raqami va turi, mijoz, buyurtma, vaqt va xabar.
func feedbackNoticeText(m *storage.FeedbackMessage, o *storage.Order, now time.Time) string {
	e := html.EscapeString
	k := feedbackKinds[m.Kind]
	var b strings.Builder
	fmt.Fprintf(&b, "%s <b>Murojaat #%d</b> · %s\n", k.icon, m.ID, k.title)
	b.WriteString(customerLine(m.UserID, m.Username) + "\n")
	switch {
	case o != nil:
		fmt.Fprintf(&b, "📄 <b>Buyurtma #%d:</b> %s%s\n📝 %s\n", o.ID, e(orderLabel(o.WorkType, o.Kind)),
			volumeSuffix(o.WorkType, o.Volume), e(textutil.TruncateHard(o.Topic, 200)))
	case m.OrderID != nil:
		fmt.Fprintf(&b, "📄 <b>Buyurtma #%d</b>\n", *m.OrderID)
	}
	fmt.Fprintf(&b, "🕒 %s\n\n", now.In(tz.Tashkent).Format(dateTimeLayout))
	b.WriteString("<blockquote>" + e(m.Text) + "</blockquote>\n\n")
	b.WriteString("<i>Javob berish uchun tugmani bosing yoki shu xabarga reply qiling.</i>")
	return b.String()
}

// userReplyText foydalanuvchiga boradigan admin javobi: xabaridan iqtibos va javob.
func userReplyText(m *storage.FeedbackMessage, reply string) string {
	e := html.EscapeString
	return fmt.Sprintf("📩 <b>Admin javobi</b> · Murojaat #%d\n\n<blockquote>%s</blockquote>\n%s",
		m.ID, e(textutil.TruncateHard(m.Text, feedbackQuoteRunes)), e(reply))
}

// userName foydalanuvchining qisqa ko'rinishi: "@user" yoki "ID 123".
func userName(id int64, username string) string {
	if username != "" {
		return "@" + html.EscapeString(username)
	}
	return fmt.Sprintf("ID %d", id)
}
