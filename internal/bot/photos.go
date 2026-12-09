package bot

// photos.go — taqdimot rejimi: rasmli yoki rasmsiz (oddiy). Savol slaydlar
// sonidan keyin, dizayndan oldin beriladi; dizaynlar galereyasi va tugmalari
// tanlangan rejim bo'yicha filtrlanadi (generator.ThemesFor). Maxsus dizayn
// ikkala rejimda ham bor: rasmsiz rejimda u rasmsiz chiziladi.
//
// Rasm xizmati ulanmagan bo'lsa savol berilmaydi — taqdimot rasmsiz rejimda
// davom etadi (onText).

import (
	"context"
	"fmt"
	"strings"

	tele "gopkg.in/telebot.v3"

	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/storage"
)

const (
	cbPhotos  = "photos"
	photosYes = "1"
	photosNo  = "0"

	// designModeToggle — dizayn tugmalari ostidagi «rasmli/rasmsiz
	// dizaynlar» tugmasi qiymati (cbDesign): rejimni almashtiradi.
	designModeToggle = "mode"

	photosYesLabel = "🖼 Rasmli"
	photosNoLabel  = "📝 Rasmsiz (oddiy)"
)

// photosOn rasmli taqdimot tanlash mumkinligini (rasm xizmati ulangani) bildiradi.
func (h *Handler) photosOn() bool { return h.gen.PhotosAvailable() }

// photosPrompt rejim savoli matni.
func (h *Handler) photosPrompt() string {
	var b strings.Builder
	b.WriteString("🖼 <b>Taqdimot rasmli bo'lsinmi yoki rasmsiz (oddiy)?</b>\n\n")
	fmt.Fprintf(&b, "%s — titul, yakuniy va matnli slaydlarda mavzuni yorituvchi rasmlar; "+
		"sxema va diagrammalar toza qoladi. <b>%d ta dizayn.</b>\n\n", "🖼 <b>Rasmli</b>", len(generator.ThemesFor(true)))
	fmt.Fprintf(&b, "%s — matn, sxema va diagrammalar. <b>%d ta dizayn.</b>\n", "📝 <b>Rasmsiz</b>", len(generator.ThemesFor(false)))
	if h.customOn() {
		b.WriteString("\n" + customLabel + " ikkala turda ham bor.")
	}
	return b.String()
}

// photosKeyboard rejim tugmalari (to'lov yoqilgan bo'lsa — jami narxi bilan).
func (h *Handler) photosKeyboard(s *storage.Session) *tele.ReplyMarkup {
	yes, no := photosYesLabel, photosNoLabel
	if h.paymentsOn() {
		yes += " — " + formatSum(h.priceFor(s.WorkType, s.Volume, storage.KindPhoto).Total)
		no += " — " + formatSum(h.priceFor(s.WorkType, s.Volume, storage.KindPlain).Total)
	}
	m := &tele.ReplyMarkup{}
	m.Inline(m.Row(m.Data(yes, cbPhotos, photosYes)), m.Row(m.Data(no, cbPhotos, photosNo)))
	return m
}

// askPhotos rejim savolini yuboradi.
func (h *Handler) askPhotos(c tele.Context, s *storage.Session) error {
	return c.Send(h.photosPrompt(), h.photosKeyboard(s))
}

// photosLine — tanlangan rejim (savol xabari shu matnga almashtiriladi).
func photosLine(photos bool) string {
	if photos {
		return "🖼 Taqdimot: <b>rasmli</b>"
	}
	return "📝 Taqdimot: <b>rasmsiz (oddiy)</b>"
}

// onPhotos rejim tanlanganda chaqiriladi: dizaynlar galereyasiga o'tadi.
func (h *Handler) onPhotos(c tele.Context) error {
	defer h.lock(c.Sender().ID)()
	ctx, cancel := requestContext()
	defer cancel()

	s, err := h.loadSession(ctx, c)
	if err != nil {
		return err
	}
	data := c.Data()
	if State(s.State) != StatePhotos || (data != photosYes && data != photosNo) {
		return c.Respond(&tele.CallbackResponse{Text: msgStaleButton})
	}
	photos := data == photosYes
	if photos && !h.photosOn() {
		return c.Respond(&tele.CallbackResponse{Text: msgNoPhotos, ShowAlert: true})
	}
	s.WithPhotos = photos
	s.State = string(StateDesign)
	if err := h.sessions.Save(ctx, s); err != nil {
		return err
	}
	_ = c.Respond()
	h.editPrompt(c, photosLine(photos))
	return h.askDesign(c, s)
}

// onDesignMode dizayn tugmalari ostidagi rejim tugmasi: rasmli va rasmsiz
// dizaynlar ro'yxatini almashtiradi (holat — StateDesign, onDesign tekshiradi).
func (h *Handler) onDesignMode(ctx context.Context, c tele.Context, s *storage.Session) error {
	if !h.photosOn() {
		return c.Respond(&tele.CallbackResponse{Text: msgStaleButton})
	}
	s.WithPhotos = !s.WithPhotos
	if err := h.sessions.Save(ctx, s); err != nil {
		return err
	}
	_ = c.Respond()
	h.editPrompt(c, photosLine(s.WithPhotos))
	return h.askDesign(c, s)
}
