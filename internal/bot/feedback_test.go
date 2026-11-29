package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	tele "gopkg.in/telebot.v3"
	"gorm.io/gorm"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/storage"
)

// memFeedback — xotiradagi murojaatlar ombori.
type memFeedback struct {
	mu   sync.Mutex
	rows []storage.FeedbackMessage
}

func (f *memFeedback) Create(_ context.Context, m *storage.FeedbackMessage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	m.ID, m.CreatedAt = uint(len(f.rows)+1), time.Now()
	f.rows = append(f.rows, *m)
	return nil
}

func (f *memFeedback) Get(_ context.Context, id uint) (*storage.FeedbackMessage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if id == 0 || int(id) > len(f.rows) {
		return nil, fmt.Errorf("murojaat topilmadi: %w", gorm.ErrRecordNotFound)
	}
	m := f.rows[id-1]
	return &m, nil
}

func (f *memFeedback) AddReply(_ context.Context, to *storage.FeedbackMessage, adminID int64, text string) (*storage.FeedbackMessage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r := storage.FeedbackMessage{ID: uint(len(f.rows) + 1), UserID: to.UserID, Kind: storage.FeedbackKindReply,
		AdminID: adminID, ReplyToID: &to.ID, OrderID: to.OrderID, Text: text, CreatedAt: time.Now()}
	f.rows = append(f.rows, r)
	if orig := &f.rows[to.ID-1]; orig.AnsweredAt == nil {
		orig.AnsweredAt = &r.CreatedAt
	}
	return &r, nil
}

func (f *memFeedback) all() []storage.FeedbackMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]storage.FeedbackMessage(nil), f.rows...)
}

// fbBilling — bitta admin va bitta buyurtmasi bor ombor.
type fbBilling struct {
	BillingStore
	admins []storage.User
	order  *storage.Order
}

func (b *fbBilling) ListAdmins(context.Context) ([]storage.User, error) { return b.admins, nil }

func (b *fbBilling) GetOrder(_ context.Context, id uint) (*storage.Order, error) {
	if b.order != nil && b.order.ID == id {
		return b.order, nil
	}
	return nil, errors.New("buyurtma topilmadi")
}

const (
	fbUser  = 7
	fbAdmin = 500
	fbBot   = 999
)

func feedbackHandler(t *testing.T, sessions SessionStore, fb FeedbackStore) (*Handler, func() []apiCall) {
	t.Helper()
	b, calls := fakeTelegram(t, "")
	b.Me = &tele.User{ID: fbBot, Username: "testbot", IsBot: true}
	billing := &fbBilling{
		admins: []storage.User{{ID: 2, TelegramUserID: fbAdmin, IsAdmin: true}},
		order:  &storage.Order{ID: 45, WorkType: string(ai.WorkPresentation), Topic: "Ipak yo'li", Volume: 10, Kind: storage.KindPlain},
	}
	opts := refOptions(billing)
	opts.Feedback = fb
	h := NewHandler(context.Background(), sessions, &fakeDocAI{}, Builders{Papers: stubPapers{dir: t.TempDir()}}, zap.NewNop(), opts)
	h.bot = b
	return h, calls
}

func fbCallback(h *Handler, userID int64, unique, data string) tele.Context {
	user := &tele.User{ID: userID, Username: fmt.Sprintf("u%d", userID)}
	chat := &tele.Chat{ID: userID, Type: tele.ChatPrivate}
	return h.bot.NewContext(tele.Update{Callback: &tele.Callback{ID: "cb", Sender: user, Unique: unique, Data: data,
		Message: &tele.Message{ID: 50, Chat: chat, Text: "Tayyor!"}}})
}

func fbText(h *Handler, userID int64, text string, replyTo *tele.Message) tele.Context {
	user := &tele.User{ID: userID, Username: fmt.Sprintf("u%d", userID)}
	chat := &tele.Chat{ID: userID, Type: tele.ChatPrivate}
	return h.bot.NewContext(tele.Update{Message: &tele.Message{ID: 1, Sender: user, Chat: chat, Text: text, ReplyTo: replyTo}})
}

// botMessage — bot yuborgan xabar (reply qilish uchun).
func botMessage(text string) *tele.Message {
	return &tele.Message{ID: 70, Sender: &tele.User{ID: fbBot, IsBot: true}, Text: text}
}

// lastTo berilgan chatga oxirgi sendMessage so'rovi.
func lastTo(t *testing.T, calls []apiCall, chatID int64) apiCall {
	t.Helper()
	for i := len(calls) - 1; i >= 0; i-- {
		if calls[i].method == "sendMessage" && fmt.Sprint(calls[i].params["chat_id"]) == fmt.Sprint(chatID) {
			return calls[i]
		}
	}
	t.Fatalf("%d chatiga xabar yuborilmagan", chatID)
	return apiCall{}
}

func TestDoneKeyboard(t *testing.T) {
	h, _ := feedbackHandler(t, newMemSessions(), &memFeedback{})
	order := uint(45)
	kb := h.doneKeyboard(&order)
	if kb == nil || len(kb.InlineKeyboard) != 2 {
		t.Fatalf("fikr va taklif tugmalari kutilgan: %+v", kb)
	}
	row := kb.InlineKeyboard[0]
	if len(row) != 2 || row[0].Text != btnFeedback || !strings.HasSuffix(row[0].Data, "feedback|45") ||
		row[1].Text != btnSupport || !strings.HasSuffix(row[1].Data, "support|45") {
		t.Errorf("fikr tugmalari: %+v", row)
	}
	if kb := h.doneKeyboard(nil); !strings.HasSuffix(kb.InlineKeyboard[0][0].Data, "feedback|0") {
		t.Errorf("buyurtmasiz: %+v", kb.InlineKeyboard[0][0])
	}

	h.feedback = nil
	h.opts.Referral.Enabled = false
	if kb := h.doneKeyboard(&order); kb != nil {
		t.Errorf("murojaatlar va taklif o'chirilganda tugmalar bo'lmasligi kerak: %+v", kb)
	}
}

func TestParseFeedbackData(t *testing.T) {
	for data, want := range map[string]struct {
		kind  string
		order uint
		ok    bool
	}{
		"feedback|45": {storage.FeedbackKindFeedback, 45, true},
		"support|0":   {storage.FeedbackKindSupport, 0, true},
		"followup|3":  {storage.FeedbackKindFollowup, 3, true},
		"reply|3":     {ok: false}, // admin javobi foydalanuvchi tugmasida bo'lmaydi
		"support":     {ok: false},
		"support|x":   {ok: false},
		"":            {ok: false},
	} {
		kind, order, ok := parseFeedbackData(data)
		if ok != want.ok || kind != want.kind || (order == nil) != (want.order == 0) || order != nil && *order != want.order {
			t.Errorf("%q: %q %v %v", data, kind, order, ok)
		}
	}
}

func TestFeedbackRef(t *testing.T) {
	me := &tele.User{ID: fbBot}
	if id, ok := feedbackRef(botMessage("✉️ Murojaat #12 · Adminga murojaat\n<Murojaat #3>"), me); !ok || id != 12 {
		t.Errorf("birinchi raqam olinishi kerak: %d %v", id, ok)
	}
	if id, ok := feedbackRef(&tele.Message{Sender: me, Caption: "Murojaat #5"}, me); !ok || id != 5 {
		t.Errorf("izohdagi raqam: %d %v", id, ok)
	}
	for name, rt := range map[string]*tele.Message{
		"reply yo'q":        nil,
		"raqamsiz":          botMessage("Tayyor!"),
		"bot xabari emas":   {Sender: &tele.User{ID: 1}, Text: "Murojaat #12"},
		"nol":               botMessage("Murojaat #0"),
		"kichik harf bilan": botMessage("murojaat #12"),
	} {
		if _, ok := feedbackRef(rt, me); ok {
			t.Errorf("%s: murojaat deb topilmasligi kerak", name)
		}
	}
}

func TestFeedbackNoticeText(t *testing.T) {
	order := uint(45)
	m := &storage.FeedbackMessage{ID: 12, UserID: fbUser, Username: "vali", Kind: storage.FeedbackKindFeedback, OrderID: &order, Text: "<b>zo'r</b> & tez"}
	o := &storage.Order{ID: 45, WorkType: string(ai.WorkPresentation), Topic: "Ipak yo'li", Volume: 10, Kind: storage.KindPlain}
	got := feedbackNoticeText(m, o, time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC))
	for _, want := range []string{"⭐ <b>Murojaat #12</b> · Fikr-mulohaza", "@vali", "Buyurtma #45", "10 slayd", "Ipak yo&#39;li",
		"29.11.2026 20:00", "<blockquote>&lt;b&gt;zo&#39;r&lt;/b&gt; &amp; tez</blockquote>"} {
		if !strings.Contains(got, want) {
			t.Errorf("admin xabarida %q yo'q:\n%s", want, got)
		}
	}
	// Buyurtma o'qilmasa ham raqami ko'rsatiladi.
	if got := feedbackNoticeText(m, nil, time.Now()); !strings.Contains(got, "Buyurtma #45") {
		t.Errorf("buyurtma raqami yo'q:\n%s", got)
	}
}

// TestFeedbackConversation — to'liq suhbat: foydalanuvchi tugma orqali
// yozadi, admin tugma va reply orqali javob beradi, foydalanuvchi admin
// javobiga reply qiladi. Hammasi bazaga yoziladi, adminning o'z sessiyasi
// o'zgarmaydi.
func TestFeedbackConversation(t *testing.T) {
	sessions := newMemSessions(
		storage.Session{UserID: fbUser, ChatID: fbUser, State: string(StateIdle)},
		storage.Session{UserID: fbAdmin, ChatID: fbAdmin, State: string(StateTopic), WorkType: string(ai.WorkPresentation)},
	)
	fb := &memFeedback{}
	h, calls := feedbackHandler(t, sessions, fb)

	// 1. Foydalanuvchi «✉️ Adminga yozish» ni bosadi.
	if err := h.onFeedback(fbCallback(h, fbUser, cbFeedback, "support|45")); err != nil {
		t.Fatal(err)
	}
	s, _ := sessions.Get(context.Background(), fbUser)
	if s.State != string(StateFeedback) || s.FeedbackKind != storage.FeedbackKindSupport || s.FeedbackOrderID == nil || *s.FeedbackOrderID != 45 {
		t.Fatalf("tugmadan keyin sessiya: %+v", s)
	}
	if got := fmt.Sprint(lastTo(t, calls(), fbUser).params["text"]); !strings.Contains(got, "Adminga xabaringizni yozing") {
		t.Errorf("so'rov matni: %s", got)
	}

	// 2. Xabar yozadi — bazaga tushadi va adminga boradi.
	if err := h.onText(fbText(h, fbUser, "  Fayl ochilmayapti\nyordam bering  ", nil)); err != nil {
		t.Fatal(err)
	}
	rows := fb.all()
	if len(rows) != 1 || rows[0].UserID != fbUser || rows[0].Username != "u7" || rows[0].Kind != storage.FeedbackKindSupport ||
		*rows[0].OrderID != 45 || rows[0].Text != "Fayl ochilmayapti\nyordam bering" {
		t.Fatalf("saqlangan xabar: %+v", rows)
	}
	s, _ = sessions.Get(context.Background(), fbUser)
	if s.State != string(StateIdle) || s.FeedbackKind != "" || s.FeedbackOrderID != nil {
		t.Errorf("yuborilgach sessiya tozalanishi kerak: %+v", s)
	}
	notice := lastTo(t, calls(), fbAdmin)
	if text := fmt.Sprint(notice.params["text"]); !strings.Contains(text, "Murojaat #1") || !strings.Contains(text, "Buyurtma #45") ||
		!strings.Contains(text, "Fayl ochilmayapti") || !strings.Contains(fmt.Sprint(notice.params["reply_markup"]), cbFbReply) {
		t.Errorf("admin xabari: %v", notice.params)
	}
	if got := fmt.Sprint(lastTo(t, calls(), fbUser).params["text"]); !strings.Contains(got, "Murojaat #1") {
		t.Errorf("foydalanuvchiga tasdiq: %s", got)
	}

	// 3. Admin «↩️ Javob berish» ni bosadi — ForceReply bilan so'rov.
	if err := h.onFeedbackReply(fbCallback(h, fbAdmin, cbFbReply, "1")); err != nil {
		t.Fatal(err)
	}
	prompt := lastTo(t, calls(), fbAdmin)
	if !strings.Contains(fmt.Sprint(prompt.params["text"]), "Murojaat #1") || !strings.Contains(fmt.Sprint(prompt.params["reply_markup"]), "force_reply") {
		t.Errorf("javob so'rovi: %v", prompt.params)
	}

	// 4. Admin so'rovga reply qilib javob yozadi.
	if err := h.onText(fbText(h, fbAdmin, "Faylni qayta yubordik", botMessage("↩️ Murojaat #1 ga javobingizni yozing"))); err != nil {
		t.Fatal(err)
	}
	answer := lastTo(t, calls(), fbUser)
	if text := fmt.Sprint(answer.params["text"]); !strings.Contains(text, "Admin javobi") || !strings.Contains(text, "Murojaat #1") ||
		!strings.Contains(text, "Faylni qayta yubordik") || !strings.Contains(fmt.Sprint(answer.params["reply_markup"]), "followup|45") {
		t.Errorf("foydalanuvchiga javob: %v", answer.params)
	}
	rows = fb.all()
	if len(rows) != 2 || rows[1].Kind != storage.FeedbackKindReply || rows[1].AdminID != fbAdmin || *rows[1].ReplyToID != 1 || rows[0].AnsweredAt == nil {
		t.Fatalf("javob saqlanmadi: %+v", rows)
	}
	if got := fmt.Sprint(lastTo(t, calls(), fbAdmin).params["text"]); !strings.Contains(got, "✅ Javob @u7 ga yuborildi") {
		t.Errorf("adminga tasdiq: %s", got)
	}
	if st := sessions.state(fbAdmin); st != string(StateTopic) {
		t.Errorf("adminning o'z sessiyasi o'zgarmasligi kerak: %q", st)
	}

	// 5. Foydalanuvchi admin javobiga reply qiladi — adminlarga yangi xabar.
	if err := h.onText(fbText(h, fbUser, "Rahmat, ochildi", botMessage("📩 Admin javobi · Murojaat #1"))); err != nil {
		t.Fatal(err)
	}
	rows = fb.all()
	if len(rows) != 3 || rows[2].Kind != storage.FeedbackKindFollowup || rows[2].UserID != fbUser || *rows[2].OrderID != 45 {
		t.Fatalf("davom xabari: %+v", rows)
	}
	if text := fmt.Sprint(lastTo(t, calls(), fbAdmin).params["text"]); !strings.Contains(text, "Murojaat #3") || !strings.Contains(text, "Admin javobiga javob") {
		t.Errorf("davom xabari adminga: %s", text)
	}
	if st := sessions.state(fbUser); st != string(StateIdle) {
		t.Errorf("reply orqali yozganda holat o'zgarmasligi kerak: %q", st)
	}

	// 6. Boshqa foydalanuvchi birovning murojaatiga yozolmaydi.
	if err := h.onText(fbText(h, 8, "salom", botMessage("Murojaat #1"))); err != nil {
		t.Fatal(err)
	}
	if n := len(fb.all()); n != 3 {
		t.Errorf("begona murojaatga xabar saqlandi: %d ta", n)
	}
}

// TestFeedbackGuards — buyurtma o'rtasida tugma ishlamaydi, juda uzun xabar
// rad etiladi (holat saqlanadi), /cancel holatni tiklaydi.
func TestFeedbackGuards(t *testing.T) {
	sessions := newMemSessions(storage.Session{UserID: fbUser, ChatID: fbUser, State: string(StateTopic), WorkType: string(ai.WorkPresentation)})
	fb := &memFeedback{}
	h, calls := feedbackHandler(t, sessions, fb)

	if err := h.onFeedback(fbCallback(h, fbUser, cbFeedback, "feedback|45")); err != nil {
		t.Fatal(err)
	}
	if st := sessions.state(fbUser); st != string(StateTopic) {
		t.Errorf("buyurtma o'rtasida holat o'zgarmasligi kerak: %q", st)
	}
	var alerted bool
	for _, c := range calls() {
		if c.method == "answerCallbackQuery" && strings.Contains(fmt.Sprint(c.params["text"]), "joriy buyurtmani yakunlang") {
			alerted = true
		}
	}
	if !alerted {
		t.Error("foydalanuvchi ogohlantirilmadi")
	}

	sessions = newMemSessions(storage.Session{UserID: fbUser, ChatID: fbUser, State: string(StateIdle)})
	h, _ = feedbackHandler(t, sessions, fb)
	if err := h.onFeedback(fbCallback(h, fbUser, cbFeedback, "feedback|0")); err != nil {
		t.Fatal(err)
	}
	if err := h.onText(fbText(h, fbUser, strings.Repeat("a", maxFeedbackRunes+1), nil)); err != nil {
		t.Fatal(err)
	}
	if n := len(fb.all()); n != 0 || sessions.state(fbUser) != string(StateFeedback) {
		t.Errorf("uzun xabar: %d ta saqlandi, holat %q", n, sessions.state(fbUser))
	}
	if got := h.cancelFlow(fbText(h, fbUser, "/cancel", nil)); got != msgCancelled || sessions.state(fbUser) != string(StateIdle) {
		t.Errorf("/cancel: %q, holat %q", got, sessions.state(fbUser))
	}
}

// TestDoneMessageHasFeedbackButtons — ish yetkazilgach «Tayyor!» xabarida
// yetkazilgan buyurtma raqami bilan fikr va murojaat tugmalari bor.
func TestDoneMessageHasFeedbackButtons(t *testing.T) {
	const userID = 7
	fb := &refBilling{credits: 1}
	sessions := newMemSessions(paperSession(userID, StateConfirm))
	h, calls := refHandler(t, sessions, fb)
	h.feedback = &memFeedback{}

	if err := h.onConfirmBonus(confirmCtx(h, userID, cbConfirmBonus)); err != nil {
		t.Fatal(err)
	}
	h.wg.Wait()

	done := lastTo(t, calls(), userID)
	if !strings.Contains(fmt.Sprint(done.params["text"]), "Tayyor!") {
		t.Fatalf("oxirgi xabar «Tayyor!» emas: %v", done.params["text"])
	}
	markup := fmt.Sprint(done.params["reply_markup"])
	for _, want := range []string{"feedback|1", "support|1", cbReferral} {
		if !strings.Contains(markup, want) {
			t.Errorf("«Tayyor!» tugmalarida %q yo'q: %s", want, markup)
		}
	}
}
