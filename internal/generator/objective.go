package generator

// objective.go — obyektivka (ma'lumotnoma, "справка-объективка") .docx:
// kadrlar bo'limlarida qabul qilingan rasmiy shakl.
//
//   - 1-sahifa: "MA'LUMOTNOMA", F.I.Sh., hozirgi lavozimi va o'ng tomonda 3×4
//     rasm; so'ng ikki ustunli maydonlar (tug'ilgan yili / joyi, millati /
//     partiyaviyligi ...) va "MEHNAT FAOLIYATI" (eskisidan yangisiga);
//   - 2-sahifa: yaqin qarindoshlar jadvali (qarindoshligi, F.I.Sh., tug'ilgan
//     yili va joyi, ish joyi va lavozimi, turar joyi).
//
// Shrift — Times New Roman 12, maydon nomlari qalin. Bo'sh maydon hujjat
// tilida "yo'q" (partiyaviylikda — "partiyasiz") deb yoziladi.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/lang"
)

// Objective — obyektivka .docx ni yaratish uchun ma'lumotlar.
type Objective struct {
	Lang  string // yozuvlar tili (lang.Code)
	Photo []byte // 3×4 rasm (JPEG/PNG, ixtiyoriy; bo'lmasa — bo'sh ramka)
	Data  cv.Objective
}

// Obyektivka o'lchamlari (twips).
const (
	objMarginTop    = 1134 // 2 sm
	objMarginBottom = 1134
	objMarginLeft   = 1418 // 2,5 sm
	objMarginRight  = 850  // 1,5 sm
	objWidth        = cvPageW - objMarginLeft - objMarginRight
	objPhotoCol     = 2100 // rasm ustuni (~3,7 sm)
	objWorkIndent   = 2552 // mehnat faoliyati: davr ustuni (4,5 sm)
	objFont         = "Times New Roman"
	objSize         = 24 // 12 pt
)

// BuildObjective obyektivkani yaratadi va fayl yo'lini qaytaradi.
func (g *DOCX) BuildObjective(ctx context.Context, o Objective) (string, error) {
	d := o.Data
	if strings.TrimSpace(d.Name) == "" {
		return "", errors.New("generator: obyektivkada F.I.Sh. yo'q")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	started := time.Now()
	li := lang.Get(o.Lang)
	l := li.Labels.Obj

	var photo *cvPhoto
	if len(o.Photo) > 0 {
		p, err := newCVPhoto(o.Photo, 3, 4, photoRect, "")
		if err != nil {
			g.log.Warn("objective photo skipped", zap.Error(err))
		} else {
			photo = p
		}
	}

	var b strings.Builder
	b.WriteString(cvDocumentOpen)
	b.WriteString(objHeader(d, l, photo))
	b.WriteString(objFields(d, l))
	b.WriteString(objWork(d, l))
	if len(d.Relatives) > 0 {
		b.WriteString(objRelatives(d, l))
	}
	b.WriteString(cvSectPr(objMarginTop, objMarginRight, objMarginBottom, objMarginLeft))
	b.WriteString(`</w:body></w:document>`)

	styles := cvStyles(objFont, objSize, "000000", 252, li.OOXML)
	out, err := g.writeCV(ctx, "objective-*.docx", b.String(), styles, []string{objFont}, photo, l.Title+" — "+d.Name, d.Name)
	if err != nil {
		return "", err
	}
	g.log.Info("objective generated", zap.String("file", out), zap.Int("work", len(d.Work)),
		zap.Int("relatives", len(d.Relatives)), zap.Bool("photo", photo != nil), zap.Duration("took", time.Since(started)))
	return out, nil
}

// objHeader — sarlavha, F.I.Sh., hozirgi lavozimi va o'ngda rasm (yoki bo'sh ramka).
func objHeader(d cv.Objective, l lang.ObjLabels, photo *cvPhoto) string {
	textW := objWidth - objPhotoCol
	var left strings.Builder
	left.WriteString(wPara(pPr{sp: &spacing{after: 160}, jc: "center"},
		wRun(l.Title, rPr{b: true, size: 30, spacing: 40})))
	left.WriteString(wPara(pPr{sp: &spacing{after: 200}, jc: "center"},
		wRun(d.Name, rPr{b: true, size: 28})))
	if p := strings.TrimSpace(d.Position); p != "" {
		left.WriteString(wPara(pPr{sp: &spacing{after: 120}, jc: "both"}, wRun(p, rPr{size: 26})))
	}

	var right string
	if photo != nil {
		right = wPara(pPr{jc: "right"}, photo.inline())
	} else {
		// Rasm yopishtiriladigan joy: 3×4 sm chiziqli ramka.
		frame := table([]int{1701}, gridTableBorders, 0, tableRow(2268, false,
			cell{width: 1701, vAlign: "center", content: wPara(pPr{jc: "center"}, wRun(l.Photo, rPr{color: "808080", size: 18}))}))
		right = frame + wPara(pPr{sp: &spacing{line: 240}})
	}
	return table([]int{textW, objPhotoCol}, noTableBorders, 0, tableRow(0, false,
		cell{width: textW, mar: &[4]int{0, 0, 0, 200}, content: left.String()},
		cell{width: objPhotoCol, content: right},
	)) + wPara(pPr{sp: &spacing{after: 60}})
}

// objValue bo'sh qiymat o'rniga "yo'q".
func objValue(v string, l lang.ObjLabels) string {
	if v = strings.TrimSpace(v); v != "" {
		return v
	}
	return l.None
}

// objYear bitta yil hujjat tilida: "2017-y.", "2017 г.".
func objYear(y string, l lang.ObjLabels) string {
	if y == "" {
		return ""
	}
	if strings.Contains(y, ".") { // oy.yil — qo'shimchasiz
		return y
	}
	return fmt.Sprintf(l.YearOne, y)
}

// ObjectivePeriod mehnat faoliyati qatorining davri hujjat tilida:
// "2013-2017 yy.", "2021-y. – h.v.", "09.2018 – 06.2020".
func ObjectivePeriod(w cv.WorkLine, l lang.ObjLabels) string {
	monthly := strings.Contains(w.From, ".") || strings.Contains(w.To, ".")
	switch {
	case w.Present:
		return objYear(w.From, l) + " – " + l.Present
	case w.To != "" && monthly:
		return w.From + " – " + w.To
	case w.To != "":
		return fmt.Sprintf(l.YearRange, w.From, w.To)
	}
	return objYear(w.From, l)
}

// objCell — maydon katagi: qalin nomi va ostida qiymati (bir yoki bir necha qator).
func objCell(width, span int, label string, values ...string) cell {
	var b strings.Builder
	b.WriteString(wPara(pPr{keepNext: true, sp: &spacing{before: 120}}, wRun(label, rPr{b: true})))
	for _, v := range values {
		b.WriteString(wPara(pPr{}, wRun(v, rPr{})))
	}
	return cell{width: width, span: span, mar: &[4]int{0, 0, 0, 160}, content: b.String()}
}

// objFields — ikki ustunli maydonlar (rasmiy shakl tartibida).
func objFields(d cv.Objective, l lang.ObjLabels) string {
	half := objWidth / 2
	other := objWidth - half
	v := func(s string) string { return objValue(s, l) }
	party := strings.TrimSpace(d.Party)
	if party == "" {
		party = l.NoParty
	}
	var grads []string
	for _, g := range d.Graduated {
		s := g.Name
		if g.Year != "" {
			s = objYear(g.Year, l) + " " + g.Name
		}
		grads = append(grads, s)
	}
	if len(grads) == 0 {
		grads = []string{l.None}
	}
	pair := func(a, b cell) string { return tableRow(0, false, a, b) }
	full := func(c cell) string { return tableRow(0, false, c) }
	rows := []string{
		pair(objCell(half, 0, l.BirthDate, v(d.BirthDate)), objCell(other, 0, l.BirthPlace, v(d.BirthPlace))),
		pair(objCell(half, 0, l.Nationality, v(d.Nationality)), objCell(other, 0, l.Party, party)),
		pair(objCell(half, 0, l.Education, v(d.Education)), objCell(other, 0, l.Graduated, grads...)),
		full(objCell(objWidth, 2, l.Specialty, v(d.Specialty))),
		pair(objCell(half, 0, l.Degree, v(d.Degree)), objCell(other, 0, l.AcademicTitle, v(d.Title))),
		pair(objCell(half, 0, l.Languages, v(d.Languages)), objCell(other, 0, l.Military, v(d.Military))),
		full(objCell(objWidth, 2, l.Awards, v(d.Awards))),
		full(objCell(objWidth, 2, l.Deputy, v(d.Deputy))),
	}
	return table([]int{half, other}, noTableBorders, 0, rows...)
}

// objWork — "MEHNAT FAOLIYATI": davr va matn (keyingi qatorlar matn bilan tekislanadi).
func objWork(d cv.Objective, l lang.ObjLabels) string {
	var b strings.Builder
	b.WriteString(wPara(pPr{keepNext: true, sp: &spacing{before: 360, after: 160}, jc: "center"},
		wRun(l.Work, rPr{b: true, size: 26, spacing: 20})))
	for _, w := range d.Work {
		b.WriteString(wPara(pPr{sp: &spacing{after: 40}, ind: &indent{left: objWorkIndent, hanging: objWorkIndent}, jc: "both"},
			wRun(ObjectivePeriod(w, l)+" –", rPr{}), tabRun(rPr{}), wRun(w.Text, rPr{})))
	}
	return b.String()
}

// Qarindoshlar jadvali ustunlari kengligi (yig'indisi — objWidth).
var objRelativeCols = []int{1560, 2420, 1900, 2240, objWidth - 1560 - 2420 - 1900 - 2240}

// objRelatives — yangi sahifada yaqin qarindoshlar jadvali.
func objRelatives(d cv.Objective, l lang.ObjLabels) string {
	var b strings.Builder
	title := fmt.Sprintf(l.RelativesTitle, d.Name)
	first, second := title, l.RelativesHeading
	if l.HeadingFirst {
		first, second = l.RelativesHeading, title
	}
	b.WriteString(wPara(pPr{pageBreak: true, keepNext: true, sp: &spacing{after: 40}, jc: "center"}, wRun(first, rPr{b: true, size: 26})))
	b.WriteString(wPara(pPr{keepNext: true, sp: &spacing{after: 240}, jc: "center"}, wRun(second, rPr{b: true, size: 26})))

	cellPara := func(text string, bold, center bool) string {
		jc := "left"
		if center {
			jc = "center"
		}
		return wPara(pPr{sp: &spacing{before: 40, after: 40, line: 240}, jc: jc}, wRun(text, rPr{b: bold, size: 22}))
	}
	mar := &[4]int{40, 80, 40, 80}
	headers := []string{l.Relation, l.Name, l.Birth, l.Job, l.Address}
	var cells []cell
	for i, h := range headers {
		cells = append(cells, cell{width: objRelativeCols[i], mar: mar, vAlign: "center", content: cellPara(h, true, true)})
	}
	rows := []string{tableRow(0, true, cells...)}
	for _, r := range d.Relatives {
		vals := []string{r.Relation, r.Name, r.Birth, r.Work, r.Address}
		cells = cells[:0]
		for i, v := range vals {
			cells = append(cells, cell{width: objRelativeCols[i], mar: mar, content: cellPara(v, i == 0, false)})
		}
		rows = append(rows, tableRow(0, false, cells...))
	}
	b.WriteString(table(objRelativeCols, gridTableBorders, 0, rows...))
	b.WriteString(wPara(pPr{}))
	return b.String()
}
