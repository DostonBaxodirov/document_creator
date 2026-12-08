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

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/storage"
)

// failBilling — xatolarni qayd etadigan va adminlar ro'yxatini beradigan ombor.
type failBilling struct {
	BillingStore
	mu     sync.Mutex
	orders map[uint]*storage.Order
	marks  map[uint][]string // buyurtma → yozilgan xato sabablari
}

func newFailBilling(orders ...*storage.Order) *failBilling {
	f := &failBilling{orders: map[uint]*storage.Order{}, marks: map[uint][]string{}}
	for _, o := range orders {
		f.orders[o.ID] = o
	}
	return f
}

func (f *failBilling) ListAdmins(context.Context) ([]storage.User, error) {
	return []storage.User{{TelegramUserID: 900}}, nil
}

func (f *failBilling) MarkOrderFailed(_ context.Context, id uint, reason string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.marks[id] = append(f.marks[id], reason)
	if o := f.orders[id]; o != nil {
		o.FailCount++
		o.LastError = reason
	}
	return true, nil
}

func (f *failBilling) GetOrder(_ context.Context, id uint) (*storage.Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.orders[id]
	if !ok {
		return nil, errors.New("buyurtma topilmadi")
	}
	cp := *o
	return &cp, nil
}

func (f *failBilling) OrderPayment(context.Context, uint) (*storage.Payment, error) { return nil, nil }

func (f *failBilling) reasons(id uint) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.marks[id]...)
}

// adminTexts — admin chatiga (900) yuborilgan xabarlar.
func adminTexts(calls []apiCall) []string {
	var out []string
	for _, c := range calls {
		if c.method == "sendMessage" && fmt.Sprint(c.params["chat_id"]) == "900" {
			out = append(out, fmt.Sprint(c.params["text"]))
		}
	}
	return out
}

// TestFailureReportedDuringShutdown — bot to'xtatilayotganda uzilgan ish ham
// buyurtmaga yoziladi va adminlarga xabar qilinadi (qayta ishga tushgach
// sessiya "generating" holatida bo'lmaydi va boshqa tiklanmaydi).
func TestFailureReportedDuringShutdown(t *testing.T) {
	const userID = 7
	b, calls := fakeTelegram(t, "")
	orderID := uint(31)
	s := paperSession(userID, StateGenerating)
	s.OrderID = &orderID
	sessions := newMemSessions(s)
	billing := newFailBilling(&storage.Order{ID: orderID, UserID: 1, TelegramUserID: userID,
		WorkType: string(ai.WorkIndependent), Kind: storage.KindPlain, Price: 7000, Status: storage.OrderPaid})
	jobsCtx, stop := context.WithCancel(context.Background())
	h := NewHandler(jobsCtx, sessions, &fakeDocAI{}, Builders{}, zap.NewNop(), Options{Billing: billing})
	h.bot = b
	stop() // bot to'xtatilmoqda

	h.finishWithError(&s, &tele.Chat{ID: userID}, zap.NewNop(), context.Canceled, false)

	if st := sessions.state(userID); st != string(StateConfirm) {
		t.Errorf("holat %q, kutilgan %q", st, StateConfirm)
	}
	if r := billing.reasons(orderID); len(r) != 1 || !strings.Contains(r[0], "qayta ishga tushirilayotgani") {
		t.Errorf("buyurtmaga yozilgan sabab: %q", r)
	}
	admin := adminTexts(calls())
	if len(admin) != 1 || !strings.Contains(admin[0], "Buyurtma #31 tayyorlanmadi") || !strings.Contains(admin[0], "/xatolar") {
		t.Errorf("adminga xabar: %q", admin)
	}
}

// TestRecoverInterruptedReportsFailure — bot to'satdan to'xtab qolgan paytda
// uzilgan buyurtma ishga tushganda qayd etiladi va adminlarga xabar qilinadi.
func TestRecoverInterruptedReportsFailure(t *testing.T) {
	const userID = 8
	b, calls := fakeTelegram(t, "")
	orderID := uint(44)
	s := paperSession(userID, StateGenerating)
	s.OrderID = &orderID
	sessions := newMemSessions(s)
	billing := newFailBilling(&storage.Order{ID: orderID, UserID: 1, TelegramUserID: userID, FailCount: 1,
		WorkType: string(ai.WorkIndependent), Kind: storage.KindPlain, Price: 7000, Status: storage.OrderPaid})
	h := NewHandler(context.Background(), sessions, &fakeDocAI{}, Builders{}, zap.NewNop(), Options{Billing: billing})
	h.bot = b

	h.RecoverInterrupted(context.Background())

	if st := sessions.state(userID); st != string(StateConfirm) {
		t.Errorf("holat %q, kutilgan %q", st, StateConfirm)
	}
	if r := billing.reasons(orderID); len(r) != 1 || r[0] != errInterrupted.Error() {
		t.Errorf("buyurtmaga yozilgan sabab: %q", r)
	}
	admin := adminTexts(calls())
	if len(admin) != 1 || !strings.Contains(admin[0], "Buyurtma #44 tayyorlanmadi") ||
		!strings.Contains(admin[0], "2 marta tayyorlanmadi") {
		t.Errorf("adminga xabar: %q", admin)
	}
	if user := sentTexts(calls()); !strings.Contains(strings.Join(user, "\n"), msgInterrupted) {
		t.Errorf("foydalanuvchiga «Qayta urinish» yuborilishi kerak: %q", user)
	}
}

func TestRetryOrdersText(t *testing.T) {
	if got := retryOrdersText(nil, 0, time.Now()); got != msgNoFailedOrders {
		t.Errorf("bo'sh ro'yxat: %q", got)
	}

	failed := time.Date(2026, 12, 8, 9, 30, 0, 0, time.UTC)
	now := failed.Add(time.Hour)
	list := []storage.RetryOrder{
		{Order: storage.Order{ID: 12, TelegramUserID: 222, WorkType: string(ai.WorkPresentation), Kind: storage.KindPhoto,
			Volume: 10, Topic: "Ipak <yo'li>", Price: 10000, FailCount: 2, LastError: `ai: <timeout> & "retry"`, FailedAt: &failed},
			Username: "ali", SessionState: string(StateConfirm)},
		{Order: storage.Order{ID: 9, TelegramUserID: 333, WorkType: string(ai.WorkIndependent), Kind: storage.KindPlain,
			Volume: 5, Price: 0, Discount: 7000, UpdatedAt: failed}, SessionState: string(StateGenerating)},
		{Order: storage.Order{ID: 7, TelegramUserID: 444, WorkType: string(ai.WorkIndependent), Kind: storage.KindPlain,
			Price: 5000, Discount: 2000, FailCount: 1, LastError: "x", FailedAt: &failed}},
	}
	got := retryOrdersText(list, 5, now)
	for _, w := range []string{
		"Tayyorlanmay qolgan buyurtmalar: 5 ta", "08.12.2026 15:30",
		"<b>#12</b> · ⏳", "@ali", "ID <code>222</code>", "rasmli dizayn · 10 slayd", "Ipak &lt;yo&#39;li&gt;",
		"10 000 so'm · 🔁 2 marta · 🕒 08.12.2026 14:30", "&lt;timeout&gt; &amp; &#34;retry&#34;",
		"<b>#9</b> · 🔄", "taklif bonusi hisobidan (7 000 so'm)", "xato sababi qayd etilmagan",
		"<b>#7</b> · 💳", "5 000 so'm + 🎁 bonus 2 000 so'm", "yana 2 ta",
	} {
		if !strings.Contains(got, w) {
			t.Errorf("matnda %q yo'q:\n%s", w, got)
		}
	}

	// Ko'p va uzun yozuvlar Telegram chegarasiga sig'diriladi.
	var many []storage.RetryOrder
	for i := range maxRetryOrders {
		many = append(many, storage.RetryOrder{Order: storage.Order{ID: uint(i + 1), TelegramUserID: 1,
			WorkType: string(ai.WorkPresentation), Kind: storage.KindPlain, Topic: strings.Repeat("т", 500),
			FailCount: 1, LastError: strings.Repeat("e", 500), FailedAt: &failed}})
	}
	long := retryOrdersText(many, 40, now)
	if n := visibleLen(long); n > 4096 {
		t.Errorf("matn %d belgi (chegara 4096)", n)
	}
	if !strings.Contains(long, "… yana ") {
		t.Error("sig'magan yozuvlar soni ko'rsatilishi kerak")
	}
}
