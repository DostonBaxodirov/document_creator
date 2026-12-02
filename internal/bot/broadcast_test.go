package bot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	tele "gopkg.in/telebot.v3"

	"telegram-presentation-bot/internal/storage"
)

// memBroadcasts — xotiradagi e'lonlar ombori.
type memBroadcasts struct {
	mu         sync.Mutex
	list       []*storage.Broadcast
	recipients []int64 // sessiyalar (user_id = chat_id)
}

// Start — bir vaqtda faqat bitta e'lon (turidan qat'i nazar), bazadagi kabi.
func (m *memBroadcasts) Start(_ context.Context, b *storage.Broadcast) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.list {
		if r.Status == storage.BroadcastRunning {
			return storage.ErrConflict
		}
	}
	b.ID, b.Status = uint(len(m.list)+1), storage.BroadcastRunning
	c := *b
	m.list = append(m.list, &c)
	return nil
}

// startBC bcAdmin nomidan e'lon boshlaydi.
func startBC(t *testing.T, store *memBroadcasts, kind string, total int) *storage.Broadcast {
	t.Helper()
	b := &storage.Broadcast{Kind: kind, StartedBy: bcAdmin, Total: total}
	if err := store.Start(context.Background(), b); err != nil {
		t.Fatal(err)
	}
	return b
}

func (m *memBroadcasts) get(id uint) *storage.Broadcast { return m.list[id-1] }

func (m *memBroadcasts) SetMessage(_ context.Context, id uint, msgID int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.get(id).MessageID = msgID
	return nil
}

func (m *memBroadcasts) SaveProgress(_ context.Context, b *storage.Broadcast) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s := m.get(b.ID); s.Status == storage.BroadcastRunning {
		s.Sent, s.Blocked, s.Failed, s.LastUserID = b.Sent, b.Blocked, b.Failed, b.LastUserID
	}
	return nil
}

func (m *memBroadcasts) Finish(_ context.Context, b *storage.Broadcast, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.get(b.ID)
	s.Sent, s.Blocked, s.Failed, s.LastUserID, s.Status = b.Sent, b.Blocked, b.Failed, b.LastUserID, status
	b.Status = status
	return nil
}

func (m *memBroadcasts) Running(context.Context) ([]storage.Broadcast, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []storage.Broadcast
	for _, b := range m.list {
		if b.Status == storage.BroadcastRunning {
			out = append(out, *b)
		}
	}
	return out, nil
}

func (m *memBroadcasts) Last(context.Context, string) (*storage.Broadcast, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.list) == 0 {
		return nil, nil
	}
	c := *m.list[len(m.list)-1]
	return &c, nil
}

func (m *memBroadcasts) CountRecipients(context.Context) (int, error) { return len(m.recipients), nil }

func (m *memBroadcasts) Recipients(_ context.Context, after int64, limit int) ([]storage.Recipient, error) {
	ids := slices.Sorted(slices.Values(m.recipients))
	var out []storage.Recipient
	for _, id := range ids {
		if id > after && len(out) < limit {
			out = append(out, storage.Recipient{UserID: id, ChatID: id})
		}
	}
	return out, nil
}

// broadcastServer — soxta Telegram: respond har bir so'rovga javob tanlaydi
// (bo'sh satr — muvaffaqiyatli javob).
func broadcastServer(t *testing.T, respond func(method, chatID string) string) (*tele.Bot, func() []apiCall) {
	t.Helper()
	var (
		mu    sync.Mutex
		calls []apiCall
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		params := map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&params)
		method, chat := path.Base(r.URL.Path), fmt.Sprint(params["chat_id"])
		mu.Lock()
		calls = append(calls, apiCall{method: method, params: params, at: time.Now()})
		mu.Unlock()
		if body := respond(method, chat); body != "" {
			fmt.Fprint(w, body)
			return
		}
		fmt.Fprintf(w, `{"ok":true,"result":{"message_id":1,"chat":{"id":%s,"type":"private"}}}`, chat)
	}))
	t.Cleanup(srv.Close)
	b, err := tele.NewBot(tele.Settings{URL: srv.URL, Token: "test", Offline: true})
	if err != nil {
		t.Fatal(err)
	}
	b.Me.Username = "testbot"
	return b, func() []apiCall {
		mu.Lock()
		defer mu.Unlock()
		return append([]apiCall(nil), calls...)
	}
}

// bcAdmin — testlardagi admin (e'lonni boshlaydi; /elon xabari uning chatida).
const bcAdmin = 777

// bcBilling — bcAdmin admin bo'lgan billing.
type bcBilling struct{ *refBilling }

func (bcBilling) ListAdmins(context.Context) ([]storage.User, error) {
	return []storage.User{{ID: 1, TelegramUserID: bcAdmin, IsAdmin: true}}, nil
}

func broadcastHandler(ctx context.Context, b *tele.Bot, store *memBroadcasts) *Handler {
	opts := refOptions(bcBilling{&refBilling{}})
	opts.Broadcasts = store
	h := NewHandler(ctx, newMemSessions(), nil, Builders{}, zap.NewNop(), opts)
	h.bot = b
	return h
}

// sentToChats e'lon yuborilgan chatlar (takrorlar bilan).
func sentToChats(calls []apiCall, exclude string) []string {
	var out []string
	for _, c := range calls {
		if chat := fmt.Sprint(c.params["chat_id"]); c.method == "sendMessage" && chat != exclude {
			out = append(out, chat)
		}
	}
	return out
}

func TestRunBroadcast(t *testing.T) {
	var (
		mu      sync.Mutex
		flooded bool
	)
	b, calls := broadcastServer(t, func(method, chat string) string {
		if method != "sendMessage" {
			return ""
		}
		mu.Lock()
		defer mu.Unlock()
		switch chat {
		case "20": // birinchi urinishda 429 — kutib, qayta yuboriladi
			if !flooded {
				flooded = true
				return `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 1","parameters":{"retry_after":1}}`
			}
		case "30":
			return `{"ok":false,"error_code":403,"description":"Forbidden: bot was blocked by the user"}`
		case "50":
			return `{"ok":false,"error_code":400,"description":"Bad Request: something odd"}`
		}
		return ""
	})
	store := &memBroadcasts{recipients: []int64{40, 10, 30, 20, 50}}
	h := broadcastHandler(context.Background(), b, store)

	bc := startBC(t, store, storage.BroadcastReferral, 5)
	h.startBroadcast(bc)
	h.wg.Wait()

	got := store.get(bc.ID)
	if got.Status != storage.BroadcastDone || got.Sent != 3 || got.Blocked != 1 || got.Failed != 1 || got.LastUserID != 50 {
		t.Errorf("yakuniy holat: %+v", got)
	}
	all := calls()
	chats := sentToChats(all, "777")
	if want := []string{"10", "20", "20", "30", "40", "50"}; !slices.Equal(chats, want) {
		t.Errorf("yuborilgan chatlar = %v, kutilgan %v", chats, want)
	}
	// Har bir oluvchiga o'z havolasi.
	for _, c := range all {
		if chat := fmt.Sprint(c.params["chat_id"]); c.method == "sendMessage" && chat == "40" &&
			!strings.Contains(fmt.Sprint(c.params["text"]), "start=ref_40") {
			t.Errorf("40-oluvchiga o'z havolasi yuborilmadi: %v", c.params["text"])
		}
	}
	if report := callsTo(all, 777); len(report) != 1 || !strings.Contains(report[0], "e'loni yuborildi") {
		t.Errorf("adminga yakuniy hisobot: %v", report)
	}
	if _, ok := h.bcRuns.Load(bc.ID); ok {
		t.Error("tugagan e'lon ro'yxatdan o'chirilmadi")
	}
}

func TestStopBroadcast(t *testing.T) {
	arrived, gate := make(chan struct{}), make(chan struct{})
	b, _ := broadcastServer(t, func(method, chat string) string {
		if method == "sendMessage" && chat == "20" {
			close(arrived)
			<-gate
		}
		return ""
	})
	store := &memBroadcasts{recipients: []int64{10, 20, 30, 40}}
	h := broadcastHandler(context.Background(), b, store)
	bc := startBC(t, store, storage.BroadcastReferral, 4)
	h.startBroadcast(bc)

	<-arrived // 20-oluvchiga yuborilmoqda
	v, ok := h.bcRuns.Load(bc.ID)
	if !ok {
		t.Fatal("e'lon ro'yxatda yo'q")
	}
	run := v.(*broadcastRun)
	run.stopped.Store(true)
	run.cancel()
	close(gate)
	h.wg.Wait()

	got := store.get(bc.ID)
	if got.Status != storage.BroadcastCancelled || got.Sent != 2 || got.LastUserID != 20 {
		t.Errorf("to'xtatilgan e'lon: %+v", got)
	}
}

func TestBroadcastShutdownAndResume(t *testing.T) {
	arrived, gate := make(chan struct{}), make(chan struct{})
	var once sync.Once
	b, calls := broadcastServer(t, func(method, chat string) string {
		if method == "sendMessage" && chat == "20" {
			once.Do(func() { close(arrived); <-gate })
		}
		return ""
	})
	store := &memBroadcasts{recipients: []int64{10, 20, 30, 40}}

	// 1-ishga tushirish: 20-oluvchiga yuborilayotganda bot to'xtatiladi
	// (main.go: b.Stop() dan keyin PauseBroadcasts).
	h := broadcastHandler(context.Background(), b, store)
	bc := startBC(t, store, storage.BroadcastReferral, 4)
	h.startBroadcast(bc)
	<-arrived
	h.PauseBroadcasts()
	close(gate)
	h.wg.Wait()

	got := *store.get(bc.ID)
	if got.Status != storage.BroadcastRunning || got.Sent != 2 || got.LastUserID != 20 {
		t.Fatalf("to'xtatishda jarayon saqlanishi va e'lon running qolishi kerak: %+v", got)
	}

	// 2-ishga tushirish: e'lon to'xtagan joyidan davom etadi.
	h2 := broadcastHandler(context.Background(), b, store)
	h2.resumeBroadcasts(context.Background())
	h2.wg.Wait()

	got = *store.get(bc.ID)
	if got.Status != storage.BroadcastDone || got.Sent != 4 || got.LastUserID != 40 {
		t.Errorf("davom ettirilgan e'lon: %+v", got)
	}
	if chats := sentToChats(calls(), "777"); !slices.Equal(chats, []string{"10", "20", "30", "40"}) {
		t.Errorf("har bir oluvchiga bir martadan yuborilishi kerak: %v", chats)
	}
	admin := strings.Join(callsTo(calls(), 777), "\n")
	if !strings.Contains(admin, "davom ettirilmoqda (2 / 4)") || !strings.Contains(admin, "e'loni yuborildi") {
		t.Errorf("adminga xabarlar:\n%s", admin)
	}
}

// bcMessage — from foydalanuvchining shaxsiy chatdagi xabari.
func bcMessage(h *Handler, from int64, m *tele.Message) tele.Context {
	m.Sender = &tele.User{ID: from}
	m.Chat = &tele.Chat{ID: from, Type: tele.ChatPrivate}
	return h.bot.NewContext(tele.Update{Message: m})
}

// bcPrompt — botning /elon so'rovi (admin e'lonni unga reply qilib yozadi).
// Telegram reply'dagi xabar matnini HTML teglarsiz beradi.
func bcPrompt(h *Handler) *tele.Message {
	return &tele.Message{ID: 70, Sender: h.bot.Me, Text: broadcastPromptMark + "\n\nBarcha foydalanuvchilarga yuboriladigan xabarni…"}
}

// copiesOf copyMessage so'rovlari: oluvchi chat → (manba chat, xabar ID).
func copiesOf(calls []apiCall) (chats []string, sources []string) {
	for _, c := range calls {
		if c.method == "copyMessage" {
			chats = append(chats, fmt.Sprint(c.params["chat_id"]))
			sources = append(sources, fmt.Sprint(c.params["from_chat_id"], "/", c.params["message_id"]))
		}
	}
	return chats, sources
}

// callbackAnswers answerCallbackQuery matnlari.
func callbackAnswers(calls []apiCall) []string {
	var out []string
	for _, c := range calls {
		if c.method == "answerCallbackQuery" {
			out = append(out, fmt.Sprint(c.params["text"]))
		}
	}
	return out
}

// TestBroadcastMessageFlow — /elon: so'rov → admin reply qilib rasm yuboradi →
// nusxasi va tasdiqlash → hammaga nusxa (copyMessage) boradi.
func TestBroadcastMessageFlow(t *testing.T) {
	b, calls := broadcastServer(t, func(string, string) string { return "" })
	b.Me.ID = 999
	store := &memBroadcasts{recipients: []int64{30, 10, 20}}
	h := broadcastHandler(context.Background(), b, store)
	passed := 0
	draft := h.broadcastDraft(func(tele.Context) error { passed++; return nil })

	// 1. /elon — so'rov ForceReply bilan.
	if err := h.onBroadcastMessage(bcMessage(h, bcAdmin, &tele.Message{ID: 1, Text: "/elon"})); err != nil {
		t.Fatal(err)
	}
	prompt := lastTo(t, calls(), bcAdmin)
	if !strings.HasPrefix(fmt.Sprint(prompt.params["text"]), "<b>"+broadcastPromptMark) ||
		!strings.Contains(fmt.Sprint(prompt.params["reply_markup"]), "force_reply") {
		t.Fatalf("so'rov: %v", prompt.params)
	}

	// 2. E'lon bo'lmagan xabarlar odatdagi handlerga o'tadi: reply'siz xabar,
	// oddiy foydalanuvchining reply'i, botning boshqa xabariga reply.
	for _, c := range []tele.Context{
		bcMessage(h, bcAdmin, &tele.Message{ID: 2, Text: "salom"}),
		bcMessage(h, 10, &tele.Message{ID: 3, Text: "salom", ReplyTo: bcPrompt(h)}),
		bcMessage(h, bcAdmin, &tele.Message{ID: 4, Text: "salom", ReplyTo: &tele.Message{ID: 71, Sender: h.bot.Me, Text: "Murojaat #1"}}),
	} {
		if err := draft(c); err != nil {
			t.Fatal(err)
		}
	}
	if passed != 3 {
		t.Fatalf("odatdagi handlerga o'tgan xabarlar = %d, kutilgan 3", passed)
	}

	// 3. Albom rad etiladi.
	album := &tele.Message{ID: 5, AlbumID: "a1", Photo: &tele.Photo{File: tele.File{FileID: "a"}}, ReplyTo: bcPrompt(h)}
	if err := draft(bcMessage(h, bcAdmin, album)); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(lastTo(t, calls(), bcAdmin).params["text"]); !strings.Contains(got, "Albom") {
		t.Errorf("albom rad etilishi kerak: %s", got)
	}

	// 4. Admin so'rovga rasm bilan reply qiladi — nusxasi va tasdiqlash tugmasi.
	photo := &tele.Message{ID: 321, Photo: &tele.Photo{File: tele.File{FileID: "ph"}}, Caption: "Yangilik!", ReplyTo: bcPrompt(h)}
	if err := draft(bcMessage(h, bcAdmin, photo)); err != nil {
		t.Fatal(err)
	}
	if passed != 3 {
		t.Error("e'lon odatdagi handlerga o'tmasligi kerak")
	}
	if chats, src := copiesOf(calls()); !slices.Equal(chats, []string{"777"}) || !slices.Equal(src, []string{"777/321"}) {
		t.Fatalf("adminga nusxa: %v %v", chats, src)
	}
	confirm := lastTo(t, calls(), bcAdmin)
	if !strings.Contains(fmt.Sprint(confirm.params["text"]), "<b>3</b> ta foydalanuvchiga") ||
		!strings.Contains(fmt.Sprint(confirm.params["reply_markup"]), cbBcStart+"|message|321") {
		t.Fatalf("tasdiqlash: %v", confirm.params)
	}
	if len(store.list) != 0 {
		t.Fatal("tasdiqlashdan oldin e'lon boshlanmasligi kerak")
	}

	// 5. «✅ Hammaga yuborish» — har bir oluvchiga nusxa.
	if err := h.onBroadcastStart(fbCallback(h, bcAdmin, cbBcStart, "message|321")); err != nil {
		t.Fatal(err)
	}
	h.wg.Wait()
	got := store.get(1)
	if got.Kind != storage.BroadcastMessage || got.SourceMessageID != 321 || got.StartedBy != bcAdmin ||
		got.Status != storage.BroadcastDone || got.Sent != 3 || got.LastUserID != 30 {
		t.Errorf("yakuniy holat: %+v", got)
	}
	chats, src := copiesOf(calls())
	if !slices.Equal(chats, []string{"777", "10", "20", "30"}) || slices.ContainsFunc(src, func(s string) bool { return s != "777/321" }) {
		t.Errorf("nusxalar: %v %v", chats, src)
	}
	if report := callsTo(calls(), bcAdmin); !strings.Contains(report[len(report)-1], "E'lon yuborildi") {
		t.Errorf("adminga yakuniy hisobot: %v", report)
	}
}

// TestBroadcastSourceGone — admin /elon xabarini o'chirib yuborsa, yuborish
// to'xtaydi (qolganlarga behuda so'rov yuborilmaydi) va admin ogohlantiriladi.
func TestBroadcastSourceGone(t *testing.T) {
	b, calls := broadcastServer(t, func(method, chat string) string {
		if method == "copyMessage" && chat == "20" {
			return `{"ok":false,"error_code":400,"description":"Bad Request: message to copy not found"}`
		}
		return ""
	})
	store := &memBroadcasts{recipients: []int64{10, 20, 30}}
	h := broadcastHandler(context.Background(), b, store)
	bc := &storage.Broadcast{Kind: storage.BroadcastMessage, StartedBy: bcAdmin, Total: 3, SourceMessageID: 321}
	if err := store.Start(context.Background(), bc); err != nil {
		t.Fatal(err)
	}
	h.startBroadcast(bc)
	h.wg.Wait()

	got := store.get(bc.ID)
	if got.Status != storage.BroadcastCancelled || got.Sent != 1 || got.Failed != 0 || got.LastUserID != 10 {
		t.Errorf("to'xtatilgan e'lon: %+v", got)
	}
	if chats, _ := copiesOf(calls()); !slices.Equal(chats, []string{"10", "20"}) {
		t.Errorf("manba o'chirilgach yuborish to'xtashi kerak: %v", chats)
	}
	if report := callsTo(calls(), bcAdmin); len(report) != 1 || !strings.Contains(report[0], "o'chirilgani uchun") {
		t.Errorf("adminga hisobot: %v", report)
	}
}

// TestBroadcastStartGuards — bir vaqtda faqat bitta e'lon; eskirgan tugma va
// admin bo'lmagan foydalanuvchi e'lon boshlay olmaydi.
func TestBroadcastStartGuards(t *testing.T) {
	b, calls := broadcastServer(t, func(string, string) string { return "" })
	store := &memBroadcasts{recipients: []int64{10}}
	h := broadcastHandler(context.Background(), b, store)
	startBC(t, store, storage.BroadcastReferral, 1)

	// Taklif e'loni yuborilayotganda /elon boshlanmaydi...
	if err := h.onBroadcastStart(fbCallback(h, bcAdmin, cbBcStart, "message|321")); err != nil {
		t.Fatal(err)
	}
	if answers := callbackAnswers(calls()); len(answers) != 1 || answers[0] != msgBroadcastRunning {
		t.Errorf("javob: %v", answers)
	}
	// ...va /elon yuborilayotgan e'lonni to'xtatish tugmasi bilan ko'rsatadi.
	if err := h.onBroadcastMessage(bcMessage(h, bcAdmin, &tele.Message{ID: 1, Text: "/elon"})); err != nil {
		t.Fatal(err)
	}
	if m := lastTo(t, calls(), bcAdmin); !strings.Contains(fmt.Sprint(m.params["text"]), "Taklif e'loni yuborilmoqda") ||
		!strings.Contains(fmt.Sprint(m.params["reply_markup"]), cbBcStop) {
		t.Errorf("jarayon: %v", m.params)
	}

	// Admin bo'lmagan foydalanuvchi.
	if err := h.onBroadcastStart(fbCallback(h, 10, cbBcStart, "message|321")); err != nil {
		t.Fatal(err)
	}
	if len(store.list) != 1 {
		t.Errorf("yangi e'lon boshlanmasligi kerak: %d ta", len(store.list))
	}
}

func TestParseBroadcastData(t *testing.T) {
	cases := []struct {
		data string
		kind string
		id   int
		ok   bool
	}{
		{"referral", storage.BroadcastReferral, 0, true},
		{"message|321", storage.BroadcastMessage, 321, true},
		{"", "", 0, false},           // eski tugma
		{"referral|5", "", 0, false}, // taklif e'lonida xabar ID yo'q
		{"message", "", 0, false},
		{"message|0", "", 0, false},
		{"message|abc", "", 0, false},
		{"other|1", "", 0, false},
	}
	for _, c := range cases {
		kind, id, ok := parseBroadcastData(c.data)
		if ok != c.ok || (ok && (kind != c.kind || id != c.id)) {
			t.Errorf("parseBroadcastData(%q) = %q, %d, %v", c.data, kind, id, ok)
		}
	}
	// «✅ Hammaga yuborish» tugmasi ma'lumoti parseBroadcastData bilan o'qiladi.
	for _, c := range []struct {
		kind string
		id   int
	}{{storage.BroadcastMessage, 321}, {storage.BroadcastReferral, 0}} {
		btn := broadcastConfirmKeyboard(c.kind, c.id, 5).InlineKeyboard[0][0]
		if kind, id, ok := parseBroadcastData(btn.Data); btn.Unique != cbBcStart || !ok || kind != c.kind || id != c.id {
			t.Errorf("tugma %+v → %q, %d, %v", btn, kind, id, ok)
		}
	}
}

// TestResumeCancelsUnavailableBroadcast — taklif tizimi o'chirilgach qayta
// ishga tushganda uzilgan taklif e'loni yakunlanadi (yangi e'lonlarni to'smaydi).
func TestResumeCancelsUnavailableBroadcast(t *testing.T) {
	b, calls := broadcastServer(t, func(string, string) string { return "" })
	store := &memBroadcasts{recipients: []int64{10}}
	bc := startBC(t, store, storage.BroadcastReferral, 1)
	h := broadcastHandler(context.Background(), b, store)
	h.opts.Referral.Enabled = false

	h.resumeBroadcasts(context.Background())
	h.wg.Wait()

	if got := store.get(bc.ID); got.Status != storage.BroadcastCancelled {
		t.Errorf("holat = %q, kutilgan cancelled", got.Status)
	}
	if chats := sentToChats(calls(), "777"); len(chats) != 0 {
		t.Errorf("hech kimga yuborilmasligi kerak: %v", chats)
	}
}
