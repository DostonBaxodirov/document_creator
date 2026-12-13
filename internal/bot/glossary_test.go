package bot

import (
	"strings"
	"testing"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/storage"
)

// TestGlossaryRoute — lug'at savoli adabiyotlardan keyin, faqat
// o'zbekchadan boshqa tildagi taqdimotda.
func TestGlossaryRoute(t *testing.T) {
	for language, want := range map[string]State{
		"": StateConfirm, "uz": StateConfirm, "uz-cyrl": StateConfirm,
		"ru": StateGlossary, "en": StateGlossary, "de": StateGlossary,
	} {
		s := &storage.Session{WorkType: string(ai.WorkPresentation), Language: language}
		if got := steps[StateReferences].nextState(s); got != want {
			t.Errorf("%q: adabiyotlardan keyin %s, kutilgan %s", language, got, want)
		}
	}
	// Word ishlarda adabiyotlar va lug'at savollari yo'q.
	if glossaryOffered(&storage.Session{WorkType: string(ai.WorkIndependent), Language: "de"}) {
		t.Error("Word ishda lug'at taklif qilinmasligi kerak")
	}
}

// TestGlossaryQuestionFlow — nemischa taqdimotda adabiyotlar javobidan keyin
// lug'at savoli til juftliklari tugmalari bilan chiqadi; matn yozilsa —
// eslatma; juftlik tanlansa — xulosada ko'rinadi va buyurtmaga o'tadi;
// boshqa tilning (yoki taqdimot tilining o'zi) tugmasi rad etiladi.
func TestGlossaryQuestionFlow(t *testing.T) {
	u := newPhotosUser(t, storage.Session{State: string(StateReferences), WorkType: string(ai.WorkPresentation),
		Language: "de", Topic: "Digitalisierung", Volume: 10, Design: generator.ThemeAcademic,
		StudentName: "Aliyev Vali", University: "TATU", TeacherName: "Karimova Dilnoza"})

	u.text(referencesYes)
	s := u.session()
	if s.State != string(StateGlossary) || !s.WithReferences {
		t.Fatalf("adabiyotlardan keyin holat %q (WithReferences %v), kutilgan %q", s.State, s.WithReferences, StateGlossary)
	}
	text, markup := u.last()
	if !strings.Contains(text, "Atamalar lug'ati kerakmi?") || !strings.Contains(text, "atama — nemischa") {
		t.Errorf("lug'at savoli noto'g'ri: %s", text)
	}
	for _, want := range []string{cbGlossary, "🇩🇪→🇺🇿 Nemischa–o'zbekcha", "🇩🇪→🇷🇺 Nemischa–ruscha", "🇩🇪→🇬🇧 Nemischa–inglizcha", glossaryNoLabel} {
		if !strings.Contains(markup, want) {
			t.Errorf("lug'at tugmalarida %q yo'q: %s", want, markup)
		}
	}
	if strings.Contains(markup, "Nemischa–nemischa") || strings.Contains(markup, "kirill") {
		t.Errorf("ortiqcha juftlik tugmasi: %s", markup)
	}

	u.text("bilmadim")
	if text, markup := u.last(); text != msgGlossaryHint || !strings.Contains(markup, cbGlossary) {
		t.Errorf("eslatma: %q %s", text, markup)
	}

	for _, bad := range []string{"de", "uz-cyrl", "xx"} {
		u.press(u.h.onGlossary, cbGlossary, bad)
		if s := u.session(); s.State != string(StateGlossary) || s.Glossary != "" {
			t.Fatalf("%q tugmasi qabul qilindi: holat %q, lug'at %q", bad, s.State, s.Glossary)
		}
	}

	u.press(u.h.onGlossary, cbGlossary, "uz")
	s = u.session()
	if s.State != string(StateConfirm) || s.Glossary != "uz" {
		t.Fatalf("tanlovdan keyin holat %q, lug'at %q", s.State, s.Glossary)
	}
	if text, _ := u.last(); !strings.Contains(text, "📖 <b>Atamalar lug'ati:</b> ✅ Nemischa–o'zbekcha") || !strings.Contains(text, "Hammasi to'g'rimi?") {
		t.Errorf("xulosada lug'at tanlovi yo'q:\n%s", text)
	}
	if o := orderOf(s); o.Glossary != "uz" || !o.References {
		t.Errorf("buyurtmaga lug'at/adabiyotlar o'tmadi: %+v", o)
	}

	// Tasdiqlash holatida eski lug'at tugmasi — rad etiladi.
	u.press(u.h.onGlossary, cbGlossary, "ru")
	if s := u.session(); s.Glossary != "uz" || s.State != string(StateConfirm) {
		t.Errorf("eski tugma qabul qilindi: lug'at %q, holat %q", s.Glossary, s.State)
	}

	resetDraft(s)
	if s.Glossary != "" {
		t.Error("yangi buyurtmada lug'at tanlovi tozalanishi kerak")
	}
}

// TestGlossaryDeclined — «Kerak emas»: lug'atsiz, xulosada «kerak emas».
func TestGlossaryDeclined(t *testing.T) {
	u := newPhotosUser(t, storage.Session{State: string(StateGlossary), WorkType: string(ai.WorkPresentation),
		Language: "ru", Topic: "Цифровая экономика", Volume: 10, Design: generator.ThemeAcademic, Glossary: "uz"})
	u.press(u.h.onGlossary, cbGlossary, glossaryNone)
	s := u.session()
	if s.State != string(StateConfirm) || s.Glossary != "" {
		t.Fatalf("«Kerak emas»dan keyin holat %q, lug'at %q", s.State, s.Glossary)
	}
	if text, _ := u.last(); !strings.Contains(text, "📖 <b>Atamalar lug'ati:</b> ❌ kerak emas") {
		t.Errorf("xulosada «kerak emas» yo'q:\n%s", text)
	}
}

// TestGlossarySummaryOnlyWhenOffered — o'zbekcha taqdimot va Word ish
// xulosasida lug'at qatori yo'q; ruscha taqdimotda juftliklar o'zbekcha va inglizcha.
func TestGlossarySummaryOnlyWhenOffered(t *testing.T) {
	for _, s := range []*storage.Session{
		{WorkType: string(ai.WorkPresentation), Language: "uz", Design: generator.ThemeAcademic, Volume: 10},
		{WorkType: string(ai.WorkIndependent), Language: "de", Volume: 10},
	} {
		if got := summaryText(s); strings.Contains(got, "📖") {
			t.Errorf("%s/%s xulosasida lug'at bo'lmasligi kerak:\n%s", s.WorkType, s.Language, got)
		}
	}
	markup := glossaryKeyboard(&storage.Session{Language: "ru"})
	var labels []string
	for _, row := range markup.InlineKeyboard {
		for _, b := range row {
			labels = append(labels, b.Text)
		}
	}
	if got := strings.Join(labels, " | "); got != "🇷🇺→🇺🇿 Ruscha–o'zbekcha | 🇷🇺→🇬🇧 Ruscha–inglizcha | "+glossaryNoLabel {
		t.Errorf("ruscha taqdimot tugmalari: %s", got)
	}
}
