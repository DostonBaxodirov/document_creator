package bot

import (
	"fmt"
	"strings"
	"testing"

	tele "gopkg.in/telebot.v3"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/config"
	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/storage"
)

// TestFlowReferencesOnlyForPresentation — adabiyotlar savoli faqat taqdimotda,
// qo'shimcha talablardan keyin; Word ishlarda talablardan keyin — tasdiqlash.
func TestFlowReferencesOnlyForPresentation(t *testing.T) {
	pres := &storage.Session{WorkType: string(ai.WorkPresentation)}
	if got := steps[StateRequirements].nextState(pres); got != StateReferences {
		t.Errorf("taqdimotda talablardan keyin %s, kutilgan %s", got, StateReferences)
	}
	if got := steps[StateReferences].nextState(pres); got != StateConfirm {
		t.Errorf("adabiyotlardan keyin %s, kutilgan %s", got, StateConfirm)
	}
	for _, w := range []ai.WorkType{ai.WorkIndependent, ai.WorkReferat, ai.WorkPractical} {
		if got := steps[StateRequirements].nextState(&storage.Session{WorkType: string(w)}); got != StateConfirm {
			t.Errorf("%s: talablardan keyin %s, kutilgan %s", w, got, StateConfirm)
		}
	}
}

func TestReferencesStep(t *testing.T) {
	st := steps[StateReferences]
	if got := st.suggest(config.LimitsConfig{}, &storage.Session{}); len(got) != 2 || got[0] != referencesYes || got[1] != referencesNo {
		t.Errorf("suggest = %q", got)
	}
	for _, yes := range []string{referencesYes, "ha", "Ha!", " XA ", "ha, kerak", "kerak", "Да", "yes"} {
		s := &storage.Session{}
		if err := st.apply(config.LimitsConfig{}, s, yes); err != nil || !s.WithReferences {
			t.Errorf("%q: «ha» deb o'qilishi kerak (err=%v, got=%v)", yes, err, s.WithReferences)
		}
	}
	for _, no := range []string{referencesNo, "yo'q", "Yo‘q.", "yoq", "kerak emas", "Yo'q, kerak emas", "нет", "no", "-"} {
		s := &storage.Session{WithReferences: true}
		if err := st.apply(config.LimitsConfig{}, s, no); err != nil || s.WithReferences {
			t.Errorf("%q: «yo'q» deb o'qilishi kerak (err=%v, got=%v)", no, err, s.WithReferences)
		}
	}
	for _, bad := range []string{"balki", "10", "ha yo'q"} {
		s := &storage.Session{WithReferences: true}
		if err := st.apply(config.LimitsConfig{}, s, bad); err == nil || !s.WithReferences {
			t.Errorf("%q: tushunarsiz javob rad etilishi va qiymat o'zgarmasligi kerak (err=%v)", bad, err)
		}
	}
}

// TestReferencesInSummaryAndOrder — tanlov xulosada (faqat taqdimotda)
// ko'rinadi, generatsiya buyurtmasiga uzatiladi va yangi buyurtmada tozalanadi.
func TestReferencesInSummaryAndOrder(t *testing.T) {
	s := &storage.Session{WorkType: string(ai.WorkPresentation), Design: generator.ThemeAcademic, Volume: 10, WithReferences: true}
	if got := summaryText(s); !strings.Contains(got, "📚 <b>Foydalanilgan adabiyotlar:</b> ✅ kerak") {
		t.Errorf("xulosada adabiyotlar tanlovi yo'q:\n%s", got)
	}
	if !orderOf(s).References {
		t.Error("buyurtmaga References uzatilmadi")
	}
	s.WithReferences = false
	if got := summaryText(s); !strings.Contains(got, "📚 <b>Foydalanilgan adabiyotlar:</b> ❌ kerak emas") {
		t.Errorf("xulosada «kerak emas» yo'q:\n%s", got)
	}
	if got := summaryText(&storage.Session{WorkType: string(ai.WorkIndependent), Volume: 10}); strings.Contains(got, "📚") {
		t.Errorf("Word ish xulosasida adabiyotlar tanlovi bo'lmasligi kerak:\n%s", got)
	}

	s.WithReferences = true
	resetDraft(s)
	if s.WithReferences {
		t.Error("yangi buyurtmada adabiyotlar tanlovi tozalanishi kerak")
	}
}

// TestReferencesQuestionFlow — taqdimotda talablar qadamidan keyin
// adabiyotlar savoli tugmalar bilan beriladi, javobdan keyin xulosa chiqadi.
func TestReferencesQuestionFlow(t *testing.T) {
	const userID = 7
	sessions := newMemSessions(storage.Session{
		UserID: userID, ChatID: userID, State: string(StateRequirements),
		WorkType: string(ai.WorkPresentation), Design: generator.ThemeAcademic, Topic: "Ipak yo'li", Volume: 10,
		StudentName: "Aliyev Vali", University: "TDU", TeacherName: "Karimova D.",
	})
	h, calls := refHandler(t, sessions, &refBilling{})
	text := func(msg string) tele.Context {
		user := &tele.User{ID: userID, Username: "vali"}
		return h.bot.NewContext(tele.Update{Message: &tele.Message{ID: 1, Sender: user,
			Chat: &tele.Chat{ID: userID, Type: tele.ChatPrivate}, Text: msg}})
	}

	if err := h.onText(text(skipRequirements)); err != nil {
		t.Fatal(err)
	}
	if st := sessions.state(userID); st != string(StateReferences) {
		t.Fatalf("talablardan keyin holat %q, kutilgan %q", st, StateReferences)
	}
	all := calls()
	last := all[len(all)-1]
	if !strings.Contains(fmt.Sprint(last.params["text"]), "Foydalanilgan adabiyotlar kerakmi?") ||
		!strings.Contains(fmt.Sprint(last.params["reply_markup"]), referencesYes) {
		t.Errorf("adabiyotlar savoli tugmalar bilan yuborilmadi: %v", last.params)
	}

	if err := h.onText(text(referencesYes)); err != nil {
		t.Fatal(err)
	}
	s, _ := sessions.Get(t.Context(), userID)
	if s.State != string(StateConfirm) || !s.WithReferences {
		t.Fatalf("javobdan keyin: holat %q, WithReferences %v", s.State, s.WithReferences)
	}
	msgs := callsTo(calls(), userID)
	if !strings.Contains(msgs[len(msgs)-1], "✅ kerak") {
		t.Errorf("xulosada tanlov ko'rinmadi:\n%s", msgs[len(msgs)-1])
	}
}
