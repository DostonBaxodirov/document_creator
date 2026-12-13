package bot

// glossary.go — taqdimot oxiridagi izohli lug'at: slaydlardagi asosiy
// atamalar va kalit so'zlar (taqdimot tilida), ularning tarjimasi va qisqa
// izohi (foydalanuvchi tanlagan tilda). Savol faqat o'zbekchadan boshqa
// tildagi taqdimotda, adabiyotlar savolidan keyin beriladi: «kerakmi?» va
// «qaysi tilda?» bitta savolda — har bir til juftligi alohida tugma
// («🇩🇪→🇺🇿 Nemischa–o'zbekcha») va «❌ Kerak emas».

import (
	"fmt"

	tele "gopkg.in/telebot.v3"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/lang"
	"telegram-presentation-bot/internal/storage"
)

const (
	cbGlossary   = "glossary"
	glossaryNone = "none" // «❌ Kerak emas» tugmasi qiymati

	glossaryNoLabel = "❌ Kerak emas"
)

// glossaryOffered taqdimotga izohli lug'at taklif qilinishini bildiradi
// (taqdimot o'zbekchadan boshqa tilda).
func glossaryOffered(s *storage.Session) bool {
	return ai.WorkType(s.WorkType) == ai.WorkPresentation && len(lang.GlossaryTargets(s.Language)) > 0
}

// glossaryPair — til juftligining nomi: "Nemischa–o'zbekcha" (lang
// paketidagi qotirilgan nomlardan — HTML ekranlash kerak emas).
func glossaryPair(deck, target lang.Info) string {
	return capitalize(deck.Uz) + "–" + target.Uz
}

// glossaryPrompt lug'at savoli matni.
func glossaryPrompt(s *storage.Session) string {
	l := lang.Get(s.Language)
	return "📖 <b>Atamalar lug'ati kerakmi?</b>\n\n" +
		"Taqdimot oxiriga mavzudagi asosiy atamalar va kalit so'zlarning izohli lug'ati qo'shiladi: " +
		"atama — " + l.Uz + ", uning tarjimasi va qisqa izohi — siz tanlagan tilda.\n" +
		"<i>Lug'at slaydi ham buyurtma qilingan slaydlar soniga kiradi.</i>"
}

// glossaryKeyboard til juftliklari tugmalari va «❌ Kerak emas».
func glossaryKeyboard(s *storage.Session) *tele.ReplyMarkup {
	l := lang.Get(s.Language)
	m := &tele.ReplyMarkup{}
	var rows []tele.Row
	for _, t := range lang.GlossaryTargets(s.Language) {
		label := fmt.Sprintf("%s→%s %s", l.Flag, t.Flag, glossaryPair(l, t))
		rows = append(rows, m.Row(m.Data(label, cbGlossary, string(t.Code))))
	}
	rows = append(rows, m.Row(m.Data(glossaryNoLabel, cbGlossary, glossaryNone)))
	m.Inline(rows...)
	return m
}

// askGlossary lug'at savolini yuboradi.
func (h *Handler) askGlossary(c tele.Context, s *storage.Session) error {
	return c.Send(glossaryPrompt(s), glossaryKeyboard(s))
}

// glossaryChoice — tanlov xulosada: "✅ Nemischa–o'zbekcha" yoki "❌ kerak emas".
func glossaryChoice(s *storage.Session) string {
	if t, ok := lang.FindGlossaryTarget(s.Language, s.Glossary); ok {
		return "✅ " + glossaryPair(lang.Get(s.Language), t)
	}
	return "❌ kerak emas"
}

// glossaryLine — tanlangan javob (savol xabari shu matnga almashtiriladi).
func glossaryLine(s *storage.Session) string {
	return "📖 Lug'at: <b>" + glossaryChoice(s) + "</b>"
}

// onGlossary lug'at tili (yoki «Kerak emas») tanlanganda chaqiriladi:
// tasdiqlashga o'tadi.
func (h *Handler) onGlossary(c tele.Context) error {
	defer h.lock(c.Sender().ID)()
	ctx, cancel := requestContext()
	defer cancel()

	s, err := h.loadSession(ctx, c)
	if err != nil {
		return err
	}
	if State(s.State) != StateGlossary {
		return c.Respond(&tele.CallbackResponse{Text: msgStaleButton})
	}
	if data := c.Data(); data == glossaryNone {
		s.Glossary = ""
	} else if t, ok := lang.FindGlossaryTarget(s.Language, data); ok {
		s.Glossary = string(t.Code)
	} else {
		return c.Respond(&tele.CallbackResponse{Text: msgStaleButton})
	}
	s.State = string(StateConfirm)
	if err := h.sessions.Save(ctx, s); err != nil {
		return err
	}
	_ = c.Respond()
	h.editPrompt(c, glossaryLine(s))
	return h.sendSummary(c, s)
}
