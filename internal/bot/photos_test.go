package bot

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"go.uber.org/zap"
	tele "gopkg.in/telebot.v3"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/storage"
)

// photosUser — rejim savoli testlari uchun foydalanuvchi konteksti.
type photosUser struct {
	t        *testing.T
	h        *Handler
	sessions *memSessions
	calls    func() []apiCall
	id       int64
}

func newPhotosUser(t *testing.T, s storage.Session) *photosUser {
	t.Helper()
	s.UserID, s.ChatID = 7, 7
	sessions := newMemSessions(s)
	h, calls := refHandler(t, sessions, &refBilling{})
	return &photosUser{t: t, h: h, sessions: sessions, calls: calls, id: 7}
}

func (u *photosUser) text(msg string) {
	u.t.Helper()
	if err := u.h.onText(fbText(u.h, u.id, msg, nil)); err != nil {
		u.t.Fatal(err)
	}
}

func (u *photosUser) press(handler func(tele.Context) error, unique, data string) {
	u.t.Helper()
	if err := handler(fbCallback(u.h, u.id, unique, data)); err != nil {
		u.t.Fatal(err)
	}
}

func (u *photosUser) session() *storage.Session {
	u.t.Helper()
	s, err := u.sessions.Get(context.Background(), u.id)
	if err != nil {
		u.t.Fatal(err)
	}
	return s
}

// btn — tugmalar JSON idagi dizayn tugmasi qiymati (callback_data oxiri).
func btn(id string) string { return "|" + id + `"` }

// last — oxirgi yuborilgan xabar matni va tugmalari.
func (u *photosUser) last() (text, markup string) {
	all := u.calls()
	for i := len(all) - 1; i >= 0; i-- {
		if m := all[i].method; m == "sendMessage" || m == "sendPhoto" {
			for _, k := range []string{"text", "caption"} {
				if v, ok := all[i].params[k]; ok {
					text = fmt.Sprint(v)
				}
			}
			return text, fmt.Sprint(all[i].params["reply_markup"])
		}
	}
	return "", ""
}

// TestPhotosQuestionFlow — taqdimotda slaydlar sonidan keyin rasmli yoki
// rasmsiz ekani so'raladi (narxlar tugmalarda), keyin galereya tanlangan
// rejim dizaynlari bilan chiqadi; rejim tugmasi ro'yxatni almashtiradi.
func TestPhotosQuestionFlow(t *testing.T) {
	u := newPhotosUser(t, storage.Session{State: string(StateVolume),
		WorkType: string(ai.WorkPresentation), Topic: "Ipak yo'li"})

	u.text("10")
	if s := u.session(); s.State != string(StatePhotos) {
		t.Fatalf("slaydlar sonidan keyin holat %q, kutilgan %q", s.State, StatePhotos)
	}
	text, markup := u.last()
	if !strings.Contains(text, "rasmli bo'lsinmi") {
		t.Errorf("rejim savoli yuborilmadi: %s", text)
	}
	for _, want := range []string{cbPhotos, "Rasmli — 3 000 so'm", "Rasmsiz (oddiy) — 2 500 so'm"} {
		if !strings.Contains(markup, want) {
			t.Errorf("rejim tugmalarida %q yo'q: %s", want, markup)
		}
	}

	// Savol holatida matn yozilsa — eslatma va o'sha tugmalar.
	u.text("bilmadim")
	if text, markup := u.last(); text != msgPhotosHint || !strings.Contains(markup, cbPhotos) {
		t.Errorf("eslatma: %q %s", text, markup)
	}

	u.press(u.h.onPhotos, cbPhotos, photosYes)
	s := u.session()
	if s.State != string(StateDesign) || !s.WithPhotos {
		t.Fatalf("rasmli tanlovdan keyin: holat %q, WithPhotos %v", s.State, s.WithPhotos)
	}
	text, markup = u.last()
	photoTheme, plainTheme := generator.ThemesFor(true)[0], generator.ThemesFor(false)[0]
	if !strings.Contains(text, "Rasmli taqdimot dizaynini") || !strings.Contains(markup, btn(photoTheme.ID)) ||
		strings.Contains(markup, btn(plainTheme.ID)) || !strings.Contains(markup, designModeToggle) {
		t.Errorf("rasmli galereya noto'g'ri:\n%s\n%s", text, markup)
	}

	// Rasmli rejimda rasmsiz dizayn tugmasi (eski xabardan) rad etiladi.
	u.press(u.h.onDesign, cbDesign, plainTheme.ID)
	if s := u.session(); s.State != string(StateDesign) || s.Design != "" {
		t.Fatalf("boshqa rejim dizayni qabul qilindi: holat %q, dizayn %q", s.State, s.Design)
	}

	// Rejim tugmasi: rasmsiz dizaynlar ro'yxati.
	u.press(u.h.onDesign, cbDesign, designModeToggle)
	if s := u.session(); s.WithPhotos || s.State != string(StateDesign) {
		t.Fatalf("rejim almashmadi: WithPhotos %v, holat %q", s.WithPhotos, s.State)
	}
	if text, markup := u.last(); !strings.Contains(text, "(rasmsiz)") || !strings.Contains(markup, btn(plainTheme.ID)) ||
		strings.Contains(markup, btn(photoTheme.ID)) {
		t.Errorf("rasmsiz galereya noto'g'ri:\n%s\n%s", text, markup)
	}

	u.press(u.h.onDesign, cbDesign, plainTheme.ID)
	if s := u.session(); s.State != string(StateStudent) || s.Design != plainTheme.ID {
		t.Fatalf("rasmsiz dizayn tanlanmadi: holat %q, dizayn %q", s.State, s.Design)
	}
	if o := orderOf(u.session()); o.Photos {
		t.Error("rasmsiz rejim buyurtmaga o'tmadi")
	}
}

// TestPhotosChoiceGatesDesigns — rasmli tanlovdan keyin rasmli dizayn
// qabul qilinadi va rejim buyurtmaga o'tadi; maxsus dizayn ikkala rejimda bor.
func TestPhotosChoiceGatesDesigns(t *testing.T) {
	for _, photos := range []bool{true, false} {
		u := newPhotosUser(t, storage.Session{State: string(StatePhotos),
			WorkType: string(ai.WorkPresentation), Topic: "Ipak yo'li", Volume: 10})
		data := photosNo
		if photos {
			data = photosYes
		}
		u.press(u.h.onPhotos, cbPhotos, data)
		if _, markup := u.last(); !strings.Contains(markup, generator.ThemeCustom) {
			t.Errorf("photos=%v: maxsus dizayn tugmasi yo'q: %s", photos, markup)
		}
		theme := generator.ThemesFor(photos)[0]
		u.press(u.h.onDesign, cbDesign, theme.ID)
		s := u.session()
		if s.Design != theme.ID || s.WithPhotos != photos || orderOf(s).Photos != photos {
			t.Errorf("photos=%v: dizayn %q, WithPhotos %v", photos, s.Design, s.WithPhotos)
		}
		if got := u.h.kindOf(s); (got == storage.KindPhoto) != photos {
			t.Errorf("photos=%v: narx toifasi %s", photos, got)
		}
	}
}

// TestPhotosSkippedWithoutImages — rasm xizmati ulanmagan bo'lsa rejim
// so'ralmaydi: taqdimot rasmsiz dizaynlar bilan davom etadi.
func TestPhotosSkippedWithoutImages(t *testing.T) {
	sessions := newMemSessions(storage.Session{UserID: 7, ChatID: 7, State: string(StateVolume),
		WorkType: string(ai.WorkPresentation), Topic: "Ipak yo'li", WithPhotos: true})
	b, calls := fakeTelegram(t, "")
	opts := refOptions(&refBilling{})
	opts.Images = nil
	h := NewHandler(context.Background(), sessions, &fakeDocAI{}, Builders{}, zap.NewNop(), opts)
	h.bot = b
	u := &photosUser{t: t, h: h, sessions: sessions, calls: calls, id: 7}

	u.text("10")
	s := u.session()
	if s.State != string(StateDesign) || s.WithPhotos {
		t.Fatalf("rasm xizmatisiz: holat %q, WithPhotos %v", s.State, s.WithPhotos)
	}
	text, markup := u.last()
	if !strings.Contains(text, "(rasmsiz)") || strings.Contains(markup, designModeToggle) {
		t.Errorf("rasm xizmatisiz galereya:\n%s\n%s", text, markup)
	}
	// Rasmli tanlov (eski tugma) qabul qilinmaydi.
	s.State = string(StatePhotos)
	_ = sessions.Save(context.Background(), s)
	u.press(u.h.onPhotos, cbPhotos, photosYes)
	if s := u.session(); s.WithPhotos || s.State != string(StatePhotos) {
		t.Errorf("rasm xizmatisiz rasmli rejim tanlandi: %+v", s)
	}
}

// TestOldDesignButtonAsksPhotos — rejim savoli holatida (masalan, migratsiyadan
// keyin) eski dizayn tugmasi bosilsa, avval rejim so'raladi.
func TestOldDesignButtonAsksPhotos(t *testing.T) {
	u := newPhotosUser(t, storage.Session{State: string(StatePhotos),
		WorkType: string(ai.WorkPresentation), Topic: "Ipak yo'li", Volume: 10})
	u.press(u.h.onDesign, cbDesign, generator.ThemeAcademic)
	if s := u.session(); s.State != string(StatePhotos) || s.Design != "" {
		t.Fatalf("eski tugma: holat %q, dizayn %q", s.State, s.Design)
	}
	if text, markup := u.last(); !strings.Contains(text, "rasmli bo'lsinmi") || !strings.Contains(markup, cbPhotos) {
		t.Errorf("rejim savoli qayta yuborilmadi:\n%s\n%s", text, markup)
	}
}

func TestResetDraftClearsPhotos(t *testing.T) {
	s := &storage.Session{WithPhotos: true}
	resetDraft(s)
	if s.WithPhotos {
		t.Error("resetDraft rejimni tozalamadi")
	}
}
