package generator

// resume.go — rezyume (.docx): tanlangan dizayn (resume_theme.go) bo'yicha
// bir ustunli, yon panelli yoki bannerli maketda yig'iladi. Yon panel va
// banner — rangli fonli jadval kataklari (Word va LibreOffice'da bir xil
// ko'rinadi); ATS dizayni esa jadvalsiz va rangsiz — avtomatik saralash
// tizimlari matnni to'g'ri o'qishi uchun.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"telegram-presentation-bot/internal/design"
	"telegram-presentation-bot/internal/lang"
)

// Resume — rezyume .docx ni yaratish uchun ma'lumotlar (matnlar hujjat tilida).
type Resume struct {
	Lang   string      // yozuvlar tili (lang.Code)
	Theme  string      // ResumeTheme* (bo'sh yoki noma'lum — Klassik)
	Custom *ResumeSpec // AI maxsus dizayni (berilsa, Theme dan ustun)
	Photo  []byte      // JPEG yoki PNG (ixtiyoriy; dizaynda rasm o'rni bo'lsa qo'yiladi)

	Name, Position     string
	Phone, Email, City string
	Links              []string
	Summary            string
	Jobs               []ResumeJob
	Education          []ResumeStudy
	Skills             []string
	Languages          []string
	Courses            []string
}

// ResumeJob — ish joyi.
type ResumeJob struct {
	Position, Company, Period string
	Bullets                   []string
}

// ResumeStudy — ta'lim.
type ResumeStudy struct {
	Institution, Degree, Period string
}

// Maket o'lchamlari (twips; 1 sm = 567).
const (
	cvSingleMarginX = 1021 // bir ustunli maket: chap va o'ng hoshiya (1,8 sm)
	cvSingleMarginY = 850  // yuqori va past (1,5 sm)
	cvFrameMargin   = 397  // yon panelli va bannerli maket: barcha hoshiyalar (0,7 sm)
	cvSidebarW      = 3800 // yon panel kengligi (~6,7 sm)
	cvBannerPadX    = 680  // banner va matn katagining chap/o'ng ichki hoshiyasi (1,2 sm)
	cvBulletIndent  = 284  // ro'yxat belgisidan keyingi chekinish (0,5 sm)
)

// BuildResume rezyumeni yaratadi va fayl yo'lini qaytaradi (o'chirish —
// chaqiruvchining vazifasi).
func (g *DOCX) BuildResume(ctx context.Context, r Resume) (string, error) {
	if strings.TrimSpace(r.Name) == "" {
		return "", errors.New("generator: rezyumeda ism yo'q")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	started := time.Now()
	st := resumeStyleFor(r.Theme, r.Custom)
	li := lang.Get(r.Lang)
	w := &cvWriter{st: st, lbl: li.Labels.CV, r: r}
	if len(r.Photo) > 0 && st.photo != "" && !st.plain {
		size, line := 3.0, ""
		switch st.layout {
		case design.ResumeLayoutSidebar, design.ResumeLayoutSidebarRight:
			size = 3.9
			if st.panelDark() {
				line = "FFFFFF"
			} else {
				line = st.accent
			}
		case design.ResumeLayoutBanner:
			line = "FFFFFF"
		}
		shape := photoRect
		if st.photo == design.ResumePhotoCircle {
			shape = photoEllipse
		}
		p, err := newCVPhoto(r.Photo, size, size, shape, line)
		if err != nil {
			g.log.Warn("resume photo skipped", zap.Error(err))
		} else {
			w.photo = p
		}
	}

	var body string
	sect := cvSectPr(cvFrameMargin, cvFrameMargin, cvFrameMargin, cvFrameMargin)
	switch st.layout {
	case design.ResumeLayoutSidebar:
		body = w.sidebarLayout(false)
	case design.ResumeLayoutSidebarRight:
		body = w.sidebarLayout(true)
	case design.ResumeLayoutBanner:
		body = w.bannerLayout()
	default:
		body = w.singleLayout()
		sect = cvSectPr(cvSingleMarginY, cvSingleMarginX, cvSingleMarginY, cvSingleMarginX)
	}
	doc := cvDocumentOpen + body + sect + `</w:body></w:document>`
	styles := cvStyles(st.bodyFont, st.bodySize, st.text, 264, li.OOXML)
	title := r.Name
	if r.Position != "" {
		title += " — " + r.Position
	}
	out, err := g.writeCV(ctx, "resume-*.docx", doc, styles, []string{st.bodyFont, st.headFont}, w.photo, title, r.Name)
	if err != nil {
		return "", err
	}
	g.log.Info("resume generated", zap.String("file", out), zap.String("theme", r.Theme),
		zap.Bool("custom", r.Custom != nil), zap.Bool("photo", w.photo != nil), zap.Duration("took", time.Since(started)))
	return out, nil
}

// cvWriter — rezyume bo'limlarini yozuvchi.
type cvWriter struct {
	st    resumeStyle
	lbl   lang.CVLabels
	r     Resume
	photo *cvPhoto
}

// sz — asosiy matn o'lchamiga nisbatan (half-point).
func (w *cvWriter) sz(delta int) int { return max(14, w.st.bodySize+delta) }

// contactItems — aloqa ma'lumotlari: yozuv va qiymat (bo'shlari tashlanadi).
func (w *cvWriter) contactItems() [][2]string {
	var out [][2]string
	add := func(label, v string) {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, [2]string{label, v})
		}
	}
	add(w.lbl.Phone, w.r.Phone)
	add(w.lbl.Email, w.r.Email)
	add(w.lbl.City, w.r.City)
	for _, l := range w.r.Links {
		add(w.lbl.Links, l)
	}
	return out
}

// ---------------------------------------------------------------------------
// Maketlar
// ---------------------------------------------------------------------------

// singleLayout — bir ustunli maket: sarlavha (kerak bo'lsa rasm bilan), so'ng
// barcha bo'limlar ketma-ket.
func (w *cvWriter) singleLayout() string {
	width := cvPageW - 2*cvSingleMarginX
	var b strings.Builder
	center := w.st.header == design.ResumeHeaderCenter
	if w.photo != nil {
		// Rasm o'ngda — ism va aloqa chapga tekislanadi.
		photoW := 2100
		head := w.nameBlock(false, false) + w.contactLine(false, false)
		b.WriteString(table([]int{width - photoW, photoW}, noTableBorders, 0, tableRow(0, false,
			cell{width: width - photoW, vAlign: "center", content: head},
			cell{width: photoW, vAlign: "center", content: wPara(pPr{jc: "right"}, w.photo.inline())},
		)))
	} else {
		b.WriteString(w.nameBlock(center, false))
		b.WriteString(w.contactLine(center, false))
	}
	b.WriteString(w.mainSections(width, true))
	return b.String()
}

// sidebarLayout — rangli yon panelli maket (right — panel o'ngda). Panelda:
// rasm, aloqa, ko'nikmalar va tillar; asosiy qismda: ism, profil, tajriba,
// ta'lim va kurslar.
func (w *cvWriter) sidebarLayout(right bool) string {
	total := cvPageW - 2*cvFrameMargin
	mainW := total - cvSidebarW
	// Kataklarning yuqori va pastki hoshiyasi 0: Word ularni qator balandligi
	// ichida, LibreOffice esa ustiga qo'shib hisoblaydi — yuqoridagi bo'sh joy
	// alohida paragraf bilan beriladi (ikkala dasturda bir xil).
	side := cell{width: cvSidebarW, fill: w.st.panel, mar: &[4]int{0, 397, 0, 397},
		content: cvSpacer(567) + w.sidebarContent() + cvSpacer(397)}
	mainMar := &[4]int{0, 567, 0, 397}
	if right {
		mainMar = &[4]int{0, 397, 0, 567}
	}
	inner := mainW - mainMar[1] - mainMar[3]
	main := cell{width: mainW, mar: mainMar, content: cvSpacer(567) + w.nameBlock(false, false) + w.mainSections(inner, false)}
	cols, cells := []int{cvSidebarW, mainW}, []cell{side, main}
	if right {
		cols, cells = []int{mainW, cvSidebarW}, []cell{main, side}
	}
	// Panel sahifa balandligigacha cho'zilsin (oxiridagi majburiy paragraf
	// uchun ozgina joy qoldiriladi — aks holda bo'sh ikkinchi sahifa chiqadi).
	height := cvPageH - 2*cvFrameMargin - 160
	return table(cols, noTableBorders, 0, tableRow(height, false, cells...)) + cvTailPara
}

// bannerLayout — tepada rangli banner (ism, lavozim, aloqa va rasm), ostida
// bir ustunli matn.
func (w *cvWriter) bannerLayout() string {
	total := cvPageW - 2*cvFrameMargin
	mar := &[4]int{454, cvBannerPadX, 454, cvBannerPadX}
	head := w.nameBlock(false, true) + w.contactLine(false, true)
	var top string
	cols := []int{total}
	if w.photo != nil {
		photoW := 2400
		cols = []int{total - photoW, photoW}
		top = tableRow(0, false,
			cell{width: total - photoW, fill: w.st.panel, mar: mar, vAlign: "center", content: head},
			cell{width: photoW, fill: w.st.panel, mar: &[4]int{340, 0, 340, cvBannerPadX}, vAlign: "center",
				content: wPara(pPr{jc: "right"}, w.photo.inline())})
	} else {
		top = tableRow(0, false, cell{width: total, fill: w.st.panel, mar: mar, content: head})
	}
	bodyW := total - 2*cvBannerPadX
	bodyCell := cell{width: total, span: len(cols), mar: &[4]int{240, cvBannerPadX, 240, cvBannerPadX},
		content: w.mainSections(bodyW, true)}
	return table(cols, noTableBorders, 0, top, tableRow(0, false, bodyCell)) + cvTailPara
}

// cvSpacer — berilgan balandlikdagi (twips) bo'sh paragraf.
func cvSpacer(twips int) string {
	return fmt.Sprintf(`<w:p><w:pPr><w:spacing w:before="0" w:after="0" w:line="%d" w:lineRule="exact"/></w:pPr></w:p>`, twips)
}

// cvTailPara — jadvaldan keyingi majburiy paragraf (deyarli balandliksiz).
const cvTailPara = `<w:p><w:pPr><w:spacing w:before="0" w:after="0" w:line="20" w:lineRule="exact"/>` +
	`<w:rPr><w:sz w:val="2"/><w:szCs w:val="2"/></w:rPr></w:pPr></w:p>`

// ---------------------------------------------------------------------------
// Sarlavha qismi
// ---------------------------------------------------------------------------

// nameBlock — ism va lavozim (onBanner — rangli banner ustida, oq matn).
func (w *cvWriter) nameBlock(center, onBanner bool) string {
	st := w.st
	jc := "left"
	if center {
		jc = "center"
	}
	nameColor, posColor := st.primary, st.accent
	if st.plain {
		posColor = st.text
	}
	if onBanner {
		nameColor, posColor = st.panelText(), st.panelMuted()
	}
	if st.layout == design.ResumeLayoutSingle && posColor == st.primary {
		posColor = st.muted
	}
	var b strings.Builder
	b.WriteString(wPara(pPr{keepNext: true, sp: &spacing{after: 40, line: 240}, jc: jc},
		wRun(w.r.Name, rPr{font: st.headFont, b: true, color: nameColor, size: st.nameSize * 2, spacing: nameTracking(st)})))
	if p := strings.TrimSpace(w.r.Position); p != "" {
		b.WriteString(wPara(pPr{keepNext: true, sp: &spacing{after: 60}, jc: jc},
			wRun(p, rPr{font: st.headFont, color: posColor, size: w.sz(5), caps: st.heading == design.ResumeHeadingCenter, spacing: 10})))
	}
	if st.ornament {
		b.WriteString(wPara(pPr{sp: &spacing{before: 40, after: 80}, jc: jc},
			wRun("◆", rPr{color: st.accent, size: w.sz(-3)})))
	}
	return b.String()
}

// nameTracking ism harflari oralig'i: katta harfli markaziy sarlavhada kengroq.
func nameTracking(st resumeStyle) int {
	if st.header == design.ResumeHeaderCenter {
		return 20
	}
	return 0
}

// contactLine — aloqa ma'lumotlari bitta qatorda ("+998 ... · email · shahar").
func (w *cvWriter) contactLine(center, onBanner bool) string {
	items := w.contactItems()
	if len(items) == 0 {
		return ""
	}
	color, sep := w.st.muted, w.st.accent
	if onBanner {
		color, sep = w.st.panelText(), w.st.panelMuted()
	}
	if w.st.plain {
		color, sep = w.st.text, w.st.text
	}
	jc := "left"
	if center {
		jc = "center"
	}
	var runs []string
	for i, it := range items {
		if i > 0 {
			runs = append(runs, wRun("  •  ", rPr{color: sep, size: w.sz(-2)}))
		}
		runs = append(runs, wRun(it[1], rPr{color: color, size: w.sz(-1)}))
	}
	after := 160
	if onBanner {
		after = 0
	}
	return wPara(pPr{sp: &spacing{before: 60, after: after}, jc: jc}, runs...)
}

// ---------------------------------------------------------------------------
// Bo'limlar
// ---------------------------------------------------------------------------

// mainSections — asosiy ustun bo'limlari. full — bir ustunli maket: ko'nikma,
// tillar va kurslar ham shu yerda (yon panelli maketda ular panelda).
func (w *cvWriter) mainSections(width int, full bool) string {
	var b strings.Builder
	r := w.r
	if s := strings.TrimSpace(r.Summary); s != "" {
		b.WriteString(w.heading(w.lbl.Profile, false))
		b.WriteString(wPara(pPr{sp: &spacing{after: 60}}, wRun(s, rPr{})))
	}
	if len(r.Jobs) > 0 {
		b.WriteString(w.heading(w.lbl.Experience, false))
		for i, j := range r.Jobs {
			b.WriteString(w.entry(j.Position, j.Company, j.Period, j.Bullets, width, i == 0))
		}
	}
	if len(r.Education) > 0 {
		b.WriteString(w.heading(w.lbl.Education, false))
		for i, e := range r.Education {
			b.WriteString(w.entry(e.Institution, e.Degree, e.Period, nil, width, i == 0))
		}
	}
	if full {
		if len(r.Skills) > 0 {
			b.WriteString(w.heading(w.lbl.Skills, false))
			b.WriteString(w.skills(false))
		}
		if len(r.Languages) > 0 {
			b.WriteString(w.heading(w.lbl.Languages, false))
			b.WriteString(w.inlineList(r.Languages, false))
		}
	}
	if len(r.Courses) > 0 {
		b.WriteString(w.heading(w.lbl.Courses, false))
		for _, c := range r.Courses {
			b.WriteString(w.bullet(c, false))
		}
	}
	return b.String()
}

// sidebarContent — yon panel: rasm, aloqa, ko'nikmalar va tillar.
func (w *cvWriter) sidebarContent() string {
	st := w.st
	var b strings.Builder
	if w.photo != nil {
		b.WriteString(wPara(pPr{sp: &spacing{after: 200}, jc: "center"}, w.photo.inline()))
	}
	if items := w.contactItems(); len(items) > 0 {
		b.WriteString(w.heading(w.lbl.Contacts, true))
		for i, it := range items {
			// Bir xil yozuvli qatorlar (bir nechta havola) — yozuv bir marta.
			if i == 0 || items[i-1][0] != it[0] {
				b.WriteString(wPara(pPr{keepNext: true, sp: &spacing{before: 80}},
					wRun(it[0], rPr{b: true, caps: true, color: st.panelMuted(), size: w.sz(-5), spacing: 10})))
			}
			b.WriteString(wPara(pPr{}, wRun(it[1], rPr{color: st.panelText(), size: w.sz(-1)})))
		}
	}
	if len(w.r.Skills) > 0 {
		b.WriteString(w.heading(w.lbl.Skills, true))
		b.WriteString(w.skills(true))
	}
	if len(w.r.Languages) > 0 {
		b.WriteString(w.heading(w.lbl.Languages, true))
		for _, l := range w.r.Languages {
			b.WriteString(w.bullet(l, true))
		}
	}
	if b.Len() == 0 {
		return "<w:p/>"
	}
	return b.String()
}

// heading — bo'lim sarlavhasi dizayn uslubida (onPanel — yon panel ustida).
func (w *cvWriter) heading(text string, onPanel bool) string {
	st := w.st
	text = strings.TrimSpace(text)
	sp := &spacing{before: 300, after: 120}
	base := rPr{font: st.headFont, b: true, caps: true, color: st.primary, size: w.sz(3), spacing: 20}
	if onPanel {
		base.color = st.panelAccent()
		base.size = w.sz(1)
		switch {
		case st.heading == design.ResumeHeadingCode:
			base.caps, base.font = false, "Consolas"
			return wPara(pPr{keepNext: true, sp: sp}, wRun("// "+strings.ToLower(text), base))
		case st.heading == design.ResumeHeadingBand && !st.panelDark():
			base.color = "FFFFFF"
			bd := border("top", "single", 4, 2, st.primary) + border("left", "single", 4, 4, st.primary) +
				border("bottom", "single", 4, 2, st.primary) + border("right", "single", 4, 4, st.primary)
			return wPara(pPr{keepNext: true, border: bd, shd: st.primary, sp: sp, ind: &indent{left: 80, right: 80}}, wRun(text, base))
		}
		return wPara(pPr{keepNext: true, border: border("bottom", "single", 4, 4, st.panelMuted()), sp: sp}, wRun(text, base))
	}
	switch st.heading {
	case design.ResumeHeadingBar:
		return wPara(pPr{keepNext: true, border: border("left", "single", 24, 6, st.accent), sp: sp, ind: &indent{left: 120}}, wRun(text, base))
	case design.ResumeHeadingBand:
		base.color = "FFFFFF"
		bd := border("top", "single", 4, 2, st.primary) + border("left", "single", 4, 4, st.primary) +
			border("bottom", "single", 4, 2, st.primary) + border("right", "single", 4, 4, st.primary)
		return wPara(pPr{keepNext: true, border: bd, shd: st.primary, sp: sp, ind: &indent{left: 80, right: 80}}, wRun(text, base))
	case design.ResumeHeadingPlain:
		base.color, base.spacing = st.accent, 40
		return wPara(pPr{keepNext: true, sp: &spacing{before: 340, after: 100}}, wRun(text, base))
	case design.ResumeHeadingCenter:
		base.b, base.spacing = false, 60
		bd := border("top", "single", 4, 4, st.accent) + border("bottom", "single", 4, 4, st.accent)
		return wPara(pPr{keepNext: true, border: bd, sp: &spacing{before: 320, after: 160}, jc: "center"}, wRun(text, base))
	case design.ResumeHeadingCode:
		base.caps, base.font, base.color = false, "Consolas", st.accent
		return wPara(pPr{keepNext: true, sp: sp}, wRun("// "+strings.ToLower(text), base))
	default: // rule
		return wPara(pPr{keepNext: true, border: border("bottom", "single", 6, 3, st.accent), sp: sp}, wRun(text, base))
	}
}

// entry — ish joyi yoki ta'lim yozuvi: sarlavha va davr (o'ngda) bitta
// qatorda, ostida tashkilot va ro'yxat.
func (w *cvWriter) entry(title, sub, period string, bullets []string, width int, first bool) string {
	st := w.st
	before := 200
	if first {
		before = 60
	}
	var b strings.Builder
	runs := []string{wRun(title, rPr{b: true, color: st.text, size: w.sz(1)})}
	if period = strings.TrimSpace(period); period != "" {
		runs = append(runs, tabRun(rPr{}), wRun(period, rPr{color: st.muted, size: w.sz(-2)}))
	}
	b.WriteString(wPara(pPr{keepNext: true, tabs: []tabStop{{pos: width, align: "right"}}, sp: &spacing{before: before}}, runs...))
	if sub = strings.TrimSpace(sub); sub != "" {
		color := st.accent
		if st.plain || st.layout == design.ResumeLayoutSingle && st.accent == st.primary {
			color = st.muted
		}
		keep := len(bullets) > 0
		b.WriteString(wPara(pPr{keepNext: keep, sp: &spacing{after: 40}}, wRun(sub, rPr{i: true, color: color})))
	}
	for _, x := range bullets {
		b.WriteString(w.bullet(x, false))
	}
	return b.String()
}

// bullet — ro'yxat bandi ("•" va osilgan chekinish).
func (w *cvWriter) bullet(text string, onPanel bool) string {
	color, mark := w.st.text, w.st.accent
	if onPanel {
		color, mark = w.st.panelText(), w.st.panelAccent()
	}
	if w.st.plain {
		mark = w.st.text
	}
	return wPara(pPr{sp: &spacing{before: 30}, ind: &indent{left: cvBulletIndent, hanging: cvBulletIndent}},
		wRun("•", rPr{color: mark}), tabRun(rPr{}), wRun(strings.TrimSpace(text), rPr{color: color}))
}

// skills — ko'nikmalar dizayn uslubida: ro'yxat, bitta qator yoki teglar.
func (w *cvWriter) skills(onPanel bool) string {
	st := w.st
	switch {
	case st.plain || st.skills == design.ResumeSkillsInline:
		return w.inlineList(w.r.Skills, onPanel)
	case st.skills == design.ResumeSkillsTags:
		fill, color := st.tagFill(onPanel), st.text
		if onPanel {
			color = st.panelText()
		}
		var runs []string
		for i, s := range w.r.Skills {
			if i > 0 {
				runs = append(runs, wRun(" ", rPr{size: w.sz(-1)}))
			}
			tag := " " + strings.ReplaceAll(strings.TrimSpace(s), " ", " ") + " "
			runs = append(runs, wRun(tag, rPr{color: color, size: w.sz(-1), shd: fill}))
		}
		return wPara(pPr{sp: &spacing{before: 40, line: 360}}, runs...)
	}
	var b strings.Builder
	for _, s := range w.r.Skills {
		b.WriteString(w.bullet(s, onPanel))
	}
	return b.String()
}

// inlineList — qiymatlar bitta paragrafda, urg'u rangidagi nuqta bilan ajratilgan.
func (w *cvWriter) inlineList(items []string, onPanel bool) string {
	color, sep := w.st.text, w.st.accent
	if onPanel {
		color, sep = w.st.panelText(), w.st.panelAccent()
	}
	if w.st.plain {
		sep = w.st.text
	}
	var runs []string
	for i, it := range items {
		if i > 0 {
			runs = append(runs, wRun("  •  ", rPr{color: sep}))
		}
		runs = append(runs, wRun(strings.TrimSpace(it), rPr{color: color}))
	}
	return wPara(pPr{sp: &spacing{before: 40, after: 40}}, runs...)
}
