package bot

// cvflow.go — rezyume va obyektivka oqimining Telegram qismi: til
// tanlangandan keyingi qadam (oldingi ma'lumotlardan foydalanish yoki birinchi
// savol), rezyume dizaynlari albomi, rasm va kontakt qabul qilish, ro'yxat
// qadamlari va tasdiqlash xulosasi.

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	tele "gopkg.in/telebot.v3"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/lang"
	"telegram-presentation-bot/internal/storage"
	"telegram-presentation-bot/internal/textutil"
)

// ---------------------------------------------------------------------------
// Boshlash va oldingi ma'lumotlar
// ---------------------------------------------------------------------------

// startForm til tanlangandan keyin anketani boshlaydi: saqlangan to'liq
// anketa bo'lsa — undan foydalanish so'raladi, aks holda rezyumeda dizayn
// tanlash, obyektivkada birinchi savol. Sessiya shu yerda saqlanadi.
func (h *Handler) startForm(ctx context.Context, c tele.Context, s *storage.Session) error {
	switch {
	case formSaved(s):
		s.State = string(StateFormReuse)
	case isResume(s):
		resetFormPart(s)
		s.State = string(StateDesign)
	default:
		resetFormPart(s)
		s.State = string(StateObjName)
	}
	if err := h.sessions.Save(ctx, s); err != nil {
		return err
	}
	switch State(s.State) {
	case StateFormReuse:
		return c.Send(formReuseText(s), formReuseKeyboard())
	case StateDesign:
		return h.askDesign(c, s)
	}
	return h.ask(c, s, State(s.State))
}

// formReuseText saqlangan anketa haqida qisqa ma'lumot va savol.
func formReuseText(s *storage.Session) string {
	e := html.EscapeString
	var b strings.Builder
	if isResume(s) {
		r := resumeOf(s)
		b.WriteString("📂 <b>Oldingi rezyume ma'lumotlaringiz saqlangan:</b>\n\n")
		fmt.Fprintf(&b, "👤 %s — %s\n🏢 %d ta ish joyi · 🎓 %d ta o'quv yurti · 🛠 %d ta ko'nikma\n",
			e(r.Name), e(r.Position), len(r.Jobs), len(r.Education), len(r.Skills))
		b.WriteString("\nUlardan foydalansangiz, faqat dizaynni tanlaysiz — boshqa dizayndagi rezyumeni bir zumda olasiz.")
	} else {
		o := objectiveOf(s)
		b.WriteString("📂 <b>Oldingi obyektivka ma'lumotlaringiz saqlangan:</b>\n\n")
		fmt.Fprintf(&b, "👤 %s\n🎂 %s\n🏢 %d qator mehnat faoliyati · 👨‍👩‍👧 %d ta qarindosh\n",
			e(o.Name), e(o.BirthDate), len(o.Work), len(o.Relatives))
		b.WriteString("\nUlardan foydalanasizmi? Tasdiqlashdan oldin hammasini ko'rib chiqasiz.")
	}
	return b.String()
}

func formReuseKeyboard() *tele.ReplyMarkup {
	m := &tele.ReplyMarkup{}
	m.Inline(
		m.Row(m.Data("✅ Ha, saqlangan ma'lumotlardan", cbFormReuse, formReuseYes)),
		m.Row(m.Data("✏️ Yangidan to'ldirish", cbFormReuse, formReuseNo)),
	)
	return m
}

// onFormReuse «Ha, saqlangan ma'lumotlardan» / «Yangidan to'ldirish» tugmalari.
func (h *Handler) onFormReuse(c tele.Context) error {
	defer h.lock(c.Sender().ID)()
	ctx, cancel := requestContext()
	defer cancel()

	s, err := h.loadSession(ctx, c)
	if err != nil {
		return err
	}
	if State(s.State) != StateFormReuse {
		return c.Respond(&tele.CallbackResponse{Text: msgStaleButton})
	}
	reuse := c.Data() == formReuseYes
	switch {
	case isResume(s):
		if !reuse {
			resetFormPart(s)
		}
		s.State = string(StateDesign)
	case reuse:
		s.State = string(StateConfirm)
	default:
		resetFormPart(s)
		s.State = string(StateObjName)
	}
	if err := h.sessions.Save(ctx, s); err != nil {
		return err
	}
	_ = c.Respond()
	if reuse {
		h.edit(c, "📂 Saqlangan ma'lumotlardan foydalanilmoqda.")
	} else {
		h.edit(c, "✏️ Ma'lumotlarni yangidan to'ldiramiz.")
	}
	switch State(s.State) {
	case StateDesign:
		return h.askDesign(c, s)
	case StateConfirm:
		return h.sendSummary(c, s)
	}
	return h.ask(c, s, State(s.State))
}

// ---------------------------------------------------------------------------
// Rezyume dizaynlari
// ---------------------------------------------------------------------------

// resumeDesignPrompt rezyume dizaynini tanlash xabari.
func resumeDesignPrompt() string {
	var b strings.Builder
	b.WriteString("🎨 <b>Rezyume dizaynini tanlang</b>\n\nYuqoridagi namunalarni ko'rib chiqing:\n\n")
	for i, t := range generator.ResumeThemes() {
		photo := ""
		if t.Photo {
			photo = " 📷"
		}
		fmt.Fprintf(&b, "%d. %s <b>%s</b>%s — %s\n", i+1, t.Emoji, html.EscapeString(t.Name), photo, html.EscapeString(t.Description))
	}
	b.WriteString("\n📷 — rasm bilan.\n✨ <b>Maxsus dizayn</b> — namunalar yoqmasa, lavozimingiz va " +
		"istaklaringizga mos boshqacha dizayn noldan yaratiladi. Narxi o'zgarmaydi.")
	return b.String()
}

// resumeDesignKeyboard rezyume dizaynlari tugmalari (qatorda 2 tadan) va maxsus dizayn.
func resumeDesignKeyboard() *tele.ReplyMarkup {
	m := &tele.ReplyMarkup{}
	var btns []tele.Btn
	for i, t := range generator.ResumeThemes() {
		btns = append(btns, m.Data(fmt.Sprintf("%d. %s %s", i+1, t.Emoji, t.Name), cbDesign, t.ID))
	}
	rows := m.Split(2, btns)
	rows = append(rows, m.Row(m.Data(resumeCustomLabel+" — sizga mos", cbDesign, generator.ResumeThemeCustom)))
	m.Inline(rows...)
	return m
}

// resumePreviewPath dizayn namunasi rasmining yo'li (dir/<dizayn ID>.png).
func resumePreviewPath(dir, id string) string { return filepath.Join(dir, id+".png") }

// askResumeDesign dizayn namunalarini albom qilib (rasmlar bo'lsa) va tanlash
// tugmalarini yuboradi. Rasmlar bir marta yuklanadi, keyin Telegram file_id
// si ishlatiladi.
func (h *Handler) askResumeDesign(c tele.Context) error {
	h.sendResumeAlbum(c)
	return c.Send(resumeDesignPrompt(), resumeDesignKeyboard())
}

// sendResumeAlbum dizayn namunalari albomini yuboradi (xato bo'lsa — logga yozadi).
func (h *Handler) sendResumeAlbum(c tele.Context) {
	dir := h.opts.ResumePreviewDir
	if dir == "" {
		return
	}
	themes := generator.ResumeThemes()
	h.previewMu.Lock()
	cached := append([]string(nil), h.resumePreviewIDs...)
	h.previewMu.Unlock()

	var album tele.Album
	for i, t := range themes {
		var file tele.File
		switch {
		case len(cached) == len(themes):
			file = tele.File{FileID: cached[i]}
		case fileExists(resumePreviewPath(dir, t.ID)):
			file = tele.FromDisk(resumePreviewPath(dir, t.ID))
		default:
			return // namunalar to'liq emas — albomsiz davom etamiz
		}
		album = append(album, &tele.Photo{File: file, Caption: fmt.Sprintf("%d. %s %s — %s", i+1, t.Emoji, t.Name, t.Description)})
	}
	msgs, err := h.bot.SendAlbum(c.Recipient(), album)
	if err != nil {
		h.log.Warn("failed to send resume previews", zap.Error(err))
		if len(cached) > 0 {
			h.previewMu.Lock()
			h.resumePreviewIDs = nil // file_id eskirgan bo'lishi mumkin — keyingi safar diskdan
			h.previewMu.Unlock()
		}
		return
	}
	if len(cached) == len(themes) || len(msgs) != len(themes) {
		return
	}
	ids := make([]string, len(msgs))
	for i, m := range msgs {
		if m.Photo == nil {
			return
		}
		ids[i] = m.Photo.FileID
	}
	h.previewMu.Lock()
	h.resumePreviewIDs = ids
	h.previewMu.Unlock()
}

// ---------------------------------------------------------------------------
// Ro'yxat qadamlari
// ---------------------------------------------------------------------------

// handleListStep ro'yxat qadamidagi javobni qayta ishlaydi: «✅ Tayyor» —
// keyingi qadam, «🗑 Tozalash» — ro'yxatni tozalash, boshqa matn — yozuv qo'shish.
func (h *Handler) handleListStep(ctx context.Context, c tele.Context, s *storage.Session, st step, text string) error {
	ls := st.list
	state := State(s.State)
	switch {
	case ls.isDone(s, text):
		if n := ls.count(s); n < ls.min {
			return c.Send(fmt.Sprintf("⚠️ Kamida %d ta %s yozing.", ls.min, ls.unit))
		}
		return h.advance(ctx, c, s, st.nextState(s))
	case isAnswer(text, btnListClear):
		ls.clear(s)
		if err := h.sessions.Save(ctx, s); err != nil {
			return err
		}
		return c.Send("🗑 Ro'yxat tozalandi — qaytadan yuboring.", h.stepMarkup(st, s))
	}
	before := ls.count(s)
	if err := st.apply(h.opts.Limits, s, text); err != nil {
		var ie *inputError
		if errors.As(err, &ie) {
			return c.Send("⚠️ " + html.EscapeString(ie.msg))
		}
		return err
	}
	s.State = string(state)
	if err := h.sessions.Save(ctx, s); err != nil {
		return err
	}
	return c.Send(listAdded(st, s, before), h.stepMarkup(st, s))
}

// advance sessiyani keyingi qadamga o'tkazadi, saqlaydi va savolni yuboradi.
func (h *Handler) advance(ctx context.Context, c tele.Context, s *storage.Session, next State) error {
	s.State = string(next)
	if err := h.sessions.Save(ctx, s); err != nil {
		return err
	}
	if next == StateConfirm {
		if err := c.Send("👌 Ma'lumotlar qabul qilindi.", removeKeyboard()); err != nil {
			return err
		}
		return h.sendSummary(c, s)
	}
	return h.ask(c, s, next)
}

// stepMarkup qadam javob tugmalari: ro'yxat qadamida — «✅ Tayyor» / «🗑
// Tozalash», kontakt qadamida — «📱 Raqamimni yuborish», qolganlarida — suggest.
func (h *Handler) stepMarkup(st step, s *storage.Session) *tele.ReplyMarkup {
	var options []string
	switch {
	case st.list != nil:
		options = st.list.buttons(s)
	case st.suggest != nil:
		options = st.suggest(h.opts.Limits, s)
	}
	if st.contact != "" {
		m := &tele.ReplyMarkup{ResizeKeyboard: true, OneTimeKeyboard: true}
		rows := []tele.Row{m.Row(m.Contact(st.contact))}
		for _, o := range options {
			rows = append(rows, m.Row(m.Text(o)))
		}
		m.Reply(rows...)
		return m
	}
	if len(options) == 0 {
		return removeKeyboard()
	}
	return replyKeyboard(options)
}

// ---------------------------------------------------------------------------
// Kontakt va rasm
// ---------------------------------------------------------------------------

// onContact «📱 Raqamimni yuborish» bosilganda (telefon qadamida) raqamni oladi.
func (h *Handler) onContact(c tele.Context) error {
	contact := c.Message().Contact
	if contact == nil {
		return c.Send(msgTextOnly)
	}
	defer h.lock(c.Sender().ID)()
	ctx, cancel := requestContext()
	defer cancel()
	s, err := h.loadSession(ctx, c)
	if err != nil {
		return err
	}
	st, ok := steps[State(s.State)]
	if !ok || st.contact == "" {
		return c.Send(msgTextOnly)
	}
	if err := st.apply(h.opts.Limits, s, contact.PhoneNumber); err != nil {
		var ie *inputError
		if errors.As(err, &ie) {
			return c.Send("⚠️ " + html.EscapeString(ie.msg))
		}
		return err
	}
	return h.advance(ctx, c, s, st.nextState(s))
}

// isPhotoStep holat anketa rasmini kutayotganini bildiradi.
func isPhotoStep(state State) bool { return state == StateCVPhoto || state == StateObjPhoto }

// tryFormPhoto anketa rasm kutayotgan bo'lsa, rasmni qabul qiladi (handled
// true). Aks holda — false (rasm to'lov cheki sifatida tekshiriladi). mime —
// fayl ko'rinishida yuborilgan rasm turi (oddiy rasmda — bo'sh, u doim JPEG).
func (h *Handler) tryFormPhoto(c tele.Context, file tele.File, mime string) (bool, error) {
	defer h.lock(c.Sender().ID)()
	ctx, cancel := requestContext()
	defer cancel()
	s, err := h.sessions.Get(ctx, c.Sender().ID)
	if err != nil || !isPhotoStep(State(s.State)) {
		return false, nil // sessiya yo'q yoki rasm kutilmayapti
	}
	if file.FileSize > maxFormPhotoMB<<20 {
		return true, c.Send(fmt.Sprintf("⚠️ Rasm juda katta (ko'pi bilan %d MB). Kichikroq rasm yuboring.", maxFormPhotoMB))
	}
	if m := strings.ToLower(mime); m != "" && !strings.Contains(m, "jpeg") && !strings.Contains(m, "jpg") && !strings.Contains(m, "png") {
		// HEIC, WEBP ... Word hujjatiga qo'yib bo'lmaydi.
		return true, c.Send("⚠️ Rasmni JPG yoki PNG ko'rinishida (yoki oddiy rasm qilib) yuboring.")
	}
	if State(s.State) == StateCVPhoto {
		err = editResume(s, func(r *cv.Resume) error { r.Photo = file.FileID; return nil })
	} else {
		err = editObjective(s, func(o *cv.Objective) error { o.Photo, o.Answered = file.FileID, true; return nil })
	}
	if err != nil {
		return true, err
	}
	return true, h.advance(ctx, c, s, StateConfirm)
}

// downloadPhoto anketa rasmini Telegram'dan yuklab oladi. Xato bo'lsa —
// logga yoziladi va nil qaytariladi (hujjat rasmsiz tayyorlanadi).
func (h *Handler) downloadPhoto(fileID string, log *zap.Logger) []byte {
	if fileID == "" || h.bot == nil {
		return nil
	}
	rc, err := h.bot.File(&tele.File{FileID: fileID})
	if err != nil {
		log.Warn("failed to download form photo", zap.Error(err))
		return nil
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxFormPhotoMB<<20+1))
	if err != nil || len(data) > maxFormPhotoMB<<20 {
		log.Warn("failed to read form photo", zap.Error(err), zap.Int("bytes", len(data)))
		return nil
	}
	return data
}

// ---------------------------------------------------------------------------
// Xulosa
// ---------------------------------------------------------------------------

// formDetails anketa buyurtmasi tafsilotlari (HTML). full — foydalanuvchi
// xulosasi (aloqa ma'lumotlari ham); admin xabarida ular ko'rsatilmaydi.
func (h *Handler) formDetails(s *storage.Session, full bool) string {
	return formDetailsText(s, full, h.gen.PDFAvailable())
}

// formDetailsText — formDetails ning tanasi (handler'siz testlar uchun).
func formDetailsText(s *storage.Session, full, pdf bool) string {
	e := html.EscapeString
	var b strings.Builder
	name := s.WorkType
	if opt, ok := findWorkType(ai.WorkType(s.WorkType)); ok {
		name = opt.Name
	}
	fmt.Fprintf(&b, "📌 <b>Ish turi:</b> %s\n🌐 <b>Til:</b> %s\n", e(name), e(lang.Get(s.Language).Name))
	file := "Word (.docx)"
	if pdf {
		file += " + PDF"
	}
	yesNo := func(v string) string {
		if v != "" {
			return "✅ bor"
		}
		return "❌ yo'q"
	}
	cut := func(v string, n int) string { return e(textutil.TruncateHard(v, n)) }
	if isResume(s) {
		r := resumeOf(s)
		switch {
		case s.Design == generator.ResumeThemeCustom:
			b.WriteString("🎨 <b>Dizayn:</b> " + resumeCustomLabel + "\n")
			if s.Requirements != "" {
				fmt.Fprintf(&b, "✍️ <b>Dizayn istaklari:</b> %s\n", cut(s.Requirements, maxSummaryRequirements))
			}
		default:
			if t, ok := generator.FindResumeTheme(s.Design); ok {
				fmt.Fprintf(&b, "🎨 <b>Dizayn:</b> %s %s\n", t.Emoji, e(t.Name))
			}
		}
		fmt.Fprintf(&b, "👤 <b>Ism:</b> %s\n💼 <b>Lavozim:</b> %s\n", e(r.Name), e(r.Position))
		if full {
			contacts := []string{r.Phone}
			for _, v := range append([]string{r.Email, r.City}, r.Links...) {
				if v != "" {
					contacts = append(contacts, v)
				}
			}
			fmt.Fprintf(&b, "📞 <b>Aloqa:</b> %s\n", cut(strings.Join(contacts, " · "), 300))
		}
		fmt.Fprintf(&b, "🏢 <b>Ish tajribasi:</b> %d ta", len(r.Jobs))
		if len(r.Jobs) > 0 {
			var jobs []string
			for _, j := range r.Jobs {
				jobs = append(jobs, j.Position+" — "+j.Company)
			}
			fmt.Fprintf(&b, " (%s)", cut(strings.Join(jobs, "; "), 300))
		}
		fmt.Fprintf(&b, "\n🎓 <b>Ta'lim:</b> %d ta\n🛠 <b>Ko'nikmalar:</b> %d ta\n", len(r.Education), len(r.Skills))
		if len(r.Languages) > 0 {
			fmt.Fprintf(&b, "🌍 <b>Tillar:</b> %s\n", cut(strings.Join(r.Languages, ", "), 200))
		}
		if len(r.Courses) > 0 {
			fmt.Fprintf(&b, "📜 <b>Sertifikatlar:</b> %d ta\n", len(r.Courses))
		}
		summary := "✨ avtomatik yoziladi"
		if r.Summary != "" {
			summary = cut(r.Summary, 200)
		}
		fmt.Fprintf(&b, "📝 <b>O'zim haqimda:</b> %s\n", summary)
		if resumeNeedsPhoto(s) {
			fmt.Fprintf(&b, "🖼 <b>Rasm:</b> %s\n", yesNo(r.Photo))
		}
	} else {
		o := objectiveOf(s)
		fmt.Fprintf(&b, "👤 <b>F.I.Sh.:</b> %s\n", e(o.Name))
		if o.Position != "" {
			fmt.Fprintf(&b, "💼 <b>Lavozimi:</b> %s\n", cut(o.Position, 200))
		}
		fmt.Fprintf(&b, "🎂 <b>Tug'ilgan:</b> %s, %s\n", e(o.BirthDate), cut(o.BirthPlace, 150))
		if full {
			edu := o.Education
			for _, g := range o.Graduated {
				edu += "; " + strings.TrimSpace(g.Year+" "+g.Name)
			}
			fmt.Fprintf(&b, "🎓 <b>Ma'lumoti:</b> %s\n", cut(edu, 300))
		}
		fmt.Fprintf(&b, "🏢 <b>Mehnat faoliyati:</b> %d qator\n👨‍👩‍👧 <b>Qarindoshlar:</b> %d ta\n🖼 <b>Rasm 3×4:</b> %s\n",
			len(o.Work), len(o.Relatives), yesNo(o.Photo))
	}
	fmt.Fprintf(&b, "📎 <b>Fayl:</b> %s", file)
	return b.String()
}
