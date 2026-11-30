package generator

// cvdocx.go — rezyume va obyektivka (.docx) uchun umumiy qismlar: paragraf va
// matn xususiyatlari (OOXML sxemasidagi tartibda — Word tartib buzilgan
// faylni "shikastlangan" deb ochmasligi mumkin), jadvallar, rasm (kerakli
// nisbatda kesib joylash) va paketni yig'ish.

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"strconv"
	"strings"
	"time"
)

// A4 sahifa o'lchami (twips) — docx.go dagi docPageW/docPageH bilan bir xil.
const (
	cvPageW = 11906
	cvPageH = 16838
)

// ---------------------------------------------------------------------------
// Paragraf va matn xususiyatlari
// ---------------------------------------------------------------------------

// spacing — paragraf oraliqlari (twips); line — qatorlar oralig'i (240 = 1).
type spacing struct{ before, after, line int }

// indent — paragraf chekinishlari (twips).
type indent struct{ left, right, hanging, first int }

// tabStop — tabulyatsiya to'xtash nuqtasi.
type tabStop struct {
	pos   int
	align string // "left", "right", "center"
}

// pPr — paragraf xususiyatlari (String OOXML tartibida yozadi).
type pPr struct {
	style      string
	keepNext   bool
	keepLines  bool
	pageBreak  bool
	border     string // <w:pBdr> ichidagi elementlar
	shd        string // fon rangi (RRGGBB)
	tabs       []tabStop
	sp         *spacing
	ind        *indent
	jc         string // left, center, right, both
	contextual bool   // bir xil uslubdagi paragraflar orasida oraliq yo'q
}

func (p pPr) String() string {
	var b strings.Builder
	b.WriteString("<w:pPr>")
	if p.style != "" {
		b.WriteString(`<w:pStyle w:val="` + p.style + `"/>`)
	}
	if p.keepNext {
		b.WriteString("<w:keepNext/>")
	}
	if p.keepLines {
		b.WriteString("<w:keepLines/>")
	}
	if p.pageBreak {
		b.WriteString("<w:pageBreakBefore/>")
	}
	if p.border != "" {
		b.WriteString("<w:pBdr>" + p.border + "</w:pBdr>")
	}
	if p.shd != "" {
		b.WriteString(shading(p.shd))
	}
	if len(p.tabs) > 0 {
		b.WriteString("<w:tabs>")
		for _, t := range p.tabs {
			b.WriteString(`<w:tab w:val="` + t.align + `" w:pos="` + strconv.Itoa(t.pos) + `"/>`)
		}
		b.WriteString("</w:tabs>")
	}
	if p.sp != nil {
		fmt.Fprintf(&b, `<w:spacing w:before="%d" w:after="%d"`, p.sp.before, p.sp.after)
		if p.sp.line > 0 {
			fmt.Fprintf(&b, ` w:line="%d" w:lineRule="auto"`, p.sp.line)
		}
		b.WriteString("/>")
	}
	if p.ind != nil {
		fmt.Fprintf(&b, `<w:ind w:left="%d" w:right="%d"`, p.ind.left, p.ind.right)
		switch {
		case p.ind.hanging > 0:
			fmt.Fprintf(&b, ` w:hanging="%d"`, p.ind.hanging)
		default:
			fmt.Fprintf(&b, ` w:firstLine="%d"`, p.ind.first)
		}
		b.WriteString("/>")
	}
	if p.contextual {
		b.WriteString("<w:contextualSpacing/>")
	}
	if p.jc != "" {
		b.WriteString(`<w:jc w:val="` + p.jc + `"/>`)
	}
	b.WriteString("</w:pPr>")
	return b.String()
}

// rPr — matn bo'lagi xususiyatlari (String OOXML tartibida yozadi).
type rPr struct {
	font    string
	b, i    bool
	caps    bool
	color   string
	spacing int // harflar oralig'i (twips/20 pt)
	size    int // half-point (22 = 11 pt)
	shd     string
}

func (r rPr) String() string {
	var b strings.Builder
	if r.font != "" {
		f := xmlEscape(r.font)
		b.WriteString(`<w:rFonts w:ascii="` + f + `" w:hAnsi="` + f + `" w:eastAsia="` + f + `" w:cs="` + f + `"/>`)
	}
	if r.b {
		b.WriteString("<w:b/><w:bCs/>")
	}
	if r.i {
		b.WriteString("<w:i/><w:iCs/>")
	}
	if r.caps {
		b.WriteString("<w:caps/>")
	}
	if r.color != "" {
		b.WriteString(`<w:color w:val="` + r.color + `"/>`)
	}
	if r.spacing != 0 {
		b.WriteString(`<w:spacing w:val="` + strconv.Itoa(r.spacing) + `"/>`)
	}
	if r.size > 0 {
		s := strconv.Itoa(r.size)
		b.WriteString(`<w:sz w:val="` + s + `"/><w:szCs w:val="` + s + `"/>`)
	}
	if r.shd != "" {
		b.WriteString(shading(r.shd))
	}
	if b.Len() == 0 {
		return ""
	}
	return "<w:rPr>" + b.String() + "</w:rPr>"
}

// wRun — matn bo'lagi.
func wRun(text string, r rPr) string { return textRun(text, r.String()) }

// tabRun — tabulyatsiya (rPr — masalan, rang uchun).
func tabRun(r rPr) string { return "<w:r>" + r.String() + "<w:tab/></w:r>" }

// wPara — paragraf: xususiyatlari va matn bo'laklari.
func wPara(p pPr, runs ...string) string {
	return "<w:p>" + p.String() + strings.Join(runs, "") + "</w:p>"
}

// border — paragraf chegarasining bitta tomoni (pBdr ichida: top, left, bottom, right tartibida).
func border(side, val string, sz, space int, color string) string {
	return fmt.Sprintf(`<w:%s w:val="%s" w:sz="%d" w:space="%d" w:color="%s"/>`, side, val, sz, space, color)
}

// ---------------------------------------------------------------------------
// Jadvallar
// ---------------------------------------------------------------------------

// noTableBorders — chegarasiz jadval.
const noTableBorders = `<w:tblBorders><w:top w:val="nil"/><w:left w:val="nil"/><w:bottom w:val="nil"/>` +
	`<w:right w:val="nil"/><w:insideH w:val="nil"/><w:insideV w:val="nil"/></w:tblBorders>`

// gridTableBorders — barcha kataklari ingichka qora chiziqli jadval.
const gridTableBorders = `<w:tblBorders>` +
	`<w:top w:val="single" w:sz="4" w:space="0" w:color="000000"/>` +
	`<w:left w:val="single" w:sz="4" w:space="0" w:color="000000"/>` +
	`<w:bottom w:val="single" w:sz="4" w:space="0" w:color="000000"/>` +
	`<w:right w:val="single" w:sz="4" w:space="0" w:color="000000"/>` +
	`<w:insideH w:val="single" w:sz="4" w:space="0" w:color="000000"/>` +
	`<w:insideV w:val="single" w:sz="4" w:space="0" w:color="000000"/>` +
	`</w:tblBorders>`

// cell — jadval katagi.
type cell struct {
	width   int
	span    int    // nechta ustunni egallaydi (0, 1 — bitta)
	fill    string // fon rangi
	mar     *[4]int
	vAlign  string // top, center, bottom
	content string // paragraflar (bo'sh bo'lsa — bo'sh paragraf qo'yiladi)
}

func (c cell) String() string {
	var b strings.Builder
	b.WriteString(`<w:tc><w:tcPr><w:tcW w:w="` + strconv.Itoa(c.width) + `" w:type="dxa"/>`)
	if c.span > 1 {
		b.WriteString(`<w:gridSpan w:val="` + strconv.Itoa(c.span) + `"/>`)
	}
	if c.fill != "" {
		b.WriteString(shading(c.fill))
	}
	if c.mar != nil {
		m := c.mar
		fmt.Fprintf(&b, `<w:tcMar><w:top w:w="%d" w:type="dxa"/><w:left w:w="%d" w:type="dxa"/>`+
			`<w:bottom w:w="%d" w:type="dxa"/><w:right w:w="%d" w:type="dxa"/></w:tcMar>`, m[0], m[1], m[2], m[3])
	}
	if c.vAlign != "" {
		b.WriteString(`<w:vAlign w:val="` + c.vAlign + `"/>`)
	}
	b.WriteString("</w:tcPr>")
	content := c.content
	if content == "" {
		content = "<w:p/>"
	}
	b.WriteString(content)
	b.WriteString("</w:tc>")
	return b.String()
}

// tableRow — jadval qatori. height > 0 bo'lsa — kamida shu balandlikda
// (twips); header — har bir sahifada takrorlanadigan sarlavha qatori.
func tableRow(height int, header bool, cells ...cell) string {
	var b strings.Builder
	b.WriteString("<w:tr>")
	if height > 0 || header {
		b.WriteString("<w:trPr>")
		if height > 0 {
			b.WriteString(`<w:trHeight w:val="` + strconv.Itoa(height) + `" w:hRule="atLeast"/>`)
		}
		if header {
			b.WriteString("<w:tblHeader/>")
		}
		b.WriteString("</w:trPr>")
	}
	for _, c := range cells {
		b.WriteString(c.String())
	}
	b.WriteString("</w:tr>")
	return b.String()
}

// table — qat'iy kenglikdagi jadval. cols — ustunlar kengligi (twips),
// borders — <w:tblBorders> elementi, cellMar — standart katak hoshiyalari
// (chap va o'ng, twips).
func table(cols []int, borders string, cellMar int, rows ...string) string {
	total := 0
	for _, c := range cols {
		total += c
	}
	var b strings.Builder
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="` + strconv.Itoa(total) + `" w:type="dxa"/>`)
	b.WriteString(borders)
	b.WriteString(`<w:tblLayout w:type="fixed"/>`)
	fmt.Fprintf(&b, `<w:tblCellMar><w:left w:w="%d" w:type="dxa"/><w:right w:w="%d" w:type="dxa"/></w:tblCellMar>`, cellMar, cellMar)
	b.WriteString(`<w:tblLook w:val="0000" w:firstRow="0" w:lastRow="0" w:firstColumn="0" w:lastColumn="0" w:noHBand="1" w:noVBand="1"/>`)
	b.WriteString("</w:tblPr><w:tblGrid>")
	for _, c := range cols {
		b.WriteString(`<w:gridCol w:w="` + strconv.Itoa(c) + `"/>`)
	}
	b.WriteString("</w:tblGrid>")
	for _, r := range rows {
		b.WriteString(r)
	}
	b.WriteString("</w:tbl>")
	return b.String()
}

// ---------------------------------------------------------------------------
// Rasm
// ---------------------------------------------------------------------------

// Rasm shakllari.
const (
	photoRect    = "rect"
	photoEllipse = "ellipse"
)

// cvPhoto — hujjatga joylanadigan rasm: kerakli nisbatda kesiladi (asl rasm
// o'zgarmaydi — Word a:srcRect bilan kesib ko'rsatadi).
type cvPhoto struct {
	data   []byte
	ext    string // jpeg | png
	cx, cy int64  // o'lchami, EMU
	crop   [4]int // chap, yuqori, o'ng, past — 1/1000 foizda
	shape  string // photoRect | photoEllipse
	line   string // atrofidagi chiziq rangi (bo'sh — chiziqsiz)
}

// cvPhotoRelID — rasmning document.xml.rels dagi identifikatori (hujjatda bitta rasm).
const cvPhotoRelID = "rIdPhoto"

// newCVPhoto rasmni wCm × hCm o'lchamda joylash uchun tayyorlaydi: nisbat
// mos kelmasa, markazdan kesiladi (portretda — boshi qolishi uchun pastdan
// ko'proq). Rasmni o'qib bo'lmasa xato qaytaradi.
func newCVPhoto(data []byte, wCm, hCm float64, shape, line string) (*cvPhoto, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("rasmni o'qib bo'lmadi: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, fmt.Errorf("rasm o'lchami noto'g'ri: %dx%d", cfg.Width, cfg.Height)
	}
	ext := "jpeg"
	if format == "png" {
		ext = "png"
	}
	p := &cvPhoto{data: data, ext: ext, cx: int64(wCm * 360000), cy: int64(hCm * 360000), shape: shape, line: line}
	want := wCm / hCm
	have := float64(cfg.Width) / float64(cfg.Height)
	switch {
	case have > want*1.001: // rasm kengroq — chap va o'ngdan kesiladi
		cut := int((1 - want/have) * 100000)
		p.crop[0], p.crop[2] = cut/2, cut-cut/2
	case have < want*0.999: // rasm balandroq — yuqoridan oz, pastdan ko'proq
		cut := int((1 - have/want) * 100000)
		p.crop[1] = cut * 15 / 100
		p.crop[3] = cut - p.crop[1]
	}
	return p, nil
}

// path — rasmning paket ichidagi yo'li.
func (p *cvPhoto) path() string { return "word/media/photo." + p.ext }

// inline rasmni matn qatoridagi (inline) obyekt sifatida yozadi.
func (p *cvPhoto) inline() string {
	cx, cy := strconv.FormatInt(p.cx, 10), strconv.FormatInt(p.cy, 10)
	crop := ""
	if p.crop != [4]int{} {
		crop = fmt.Sprintf(`<a:srcRect l="%d" t="%d" r="%d" b="%d"/>`, p.crop[0], p.crop[1], p.crop[2], p.crop[3])
	}
	line := ""
	if p.line != "" {
		line = `<a:ln w="28575"><a:solidFill><a:srgbClr val="` + p.line + `"/></a:solidFill></a:ln>`
	}
	shape := p.shape
	if shape == "" {
		shape = photoRect
	}
	return `<w:r><w:drawing>` +
		`<wp:inline distT="0" distB="0" distL="0" distR="0">` +
		`<wp:extent cx="` + cx + `" cy="` + cy + `"/>` +
		`<wp:effectExtent l="0" t="0" r="0" b="0"/>` +
		`<wp:docPr id="1" name="Rasm"/>` +
		`<wp:cNvGraphicFramePr><a:graphicFrameLocks noChangeAspect="1"/></wp:cNvGraphicFramePr>` +
		`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">` +
		`<pic:pic><pic:nvPicPr><pic:cNvPr id="1" name="photo"/><pic:cNvPicPr/></pic:nvPicPr>` +
		`<pic:blipFill><a:blip r:embed="` + cvPhotoRelID + `"/>` + crop + `<a:stretch><a:fillRect/></a:stretch></pic:blipFill>` +
		`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="` + cx + `" cy="` + cy + `"/></a:xfrm>` +
		`<a:prstGeom prst="` + shape + `"><a:avLst/></a:prstGeom>` + line + `</pic:spPr></pic:pic>` +
		`</a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`
}

// ---------------------------------------------------------------------------
// Paket
// ---------------------------------------------------------------------------

// cvDocumentOpen — document.xml boshi (rasm uchun kerakli nomlar fazolari bilan).
const cvDocumentOpen = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
	`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" ` +
	`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" ` +
	`xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" ` +
	`xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" ` +
	`xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><w:body>`

// cvContentTypes — kolontitulsiz hujjat paketi turlari.
const cvContentTypes = xmlHeader +
	`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
	`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
	`<Default Extension="xml" ContentType="application/xml"/>` +
	`<Default Extension="jpeg" ContentType="image/jpeg"/>` +
	`<Default Extension="png" ContentType="image/png"/>` +
	`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
	`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>` +
	`<Override PartName="/word/settings.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.settings+xml"/>` +
	`<Override PartName="/word/fontTable.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.fontTable+xml"/>` +
	`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>` +
	`<Override PartName="/docProps/app.xml" ContentType="application/vnd.openxmlformats-officedocument.extended-properties+xml"/>` +
	`</Types>`

// cvDocumentRels — document.xml bog'lanishlari: uslublar, sozlamalar,
// shriftlar va (bo'lsa) rasm.
func cvDocumentRels(photo *cvPhoto) string {
	var b strings.Builder
	b.WriteString(xmlHeader +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/settings" Target="settings.xml"/>` +
		`<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/fontTable" Target="fontTable.xml"/>`)
	if photo != nil {
		b.WriteString(`<Relationship Id="` + cvPhotoRelID + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="` +
			strings.TrimPrefix(photo.path(), "word/") + `"/>`)
	}
	b.WriteString(`</Relationships>`)
	return b.String()
}

// cvFontTable — hujjatdagi shriftlar jadvali (takrorlanmasdan).
func cvFontTable(fonts ...string) string {
	var b strings.Builder
	b.WriteString(xmlHeader + `<w:fonts xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">`)
	seen := map[string]bool{}
	for _, name := range fonts {
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		f, ok := docFonts[name]
		if !ok {
			f.family = "auto"
		}
		pitch := "variable"
		if f.family == "modern" {
			pitch = "fixed"
		}
		b.WriteString(`<w:font w:name="` + xmlEscape(name) + `">`)
		if f.alt != "" {
			b.WriteString(`<w:altName w:val="` + f.alt + `"/>`)
		}
		if f.panose != "" {
			b.WriteString(`<w:panose1 w:val="` + f.panose + `"/>`)
		}
		b.WriteString(`<w:family w:val="` + f.family + `"/><w:pitch w:val="` + pitch + `"/></w:font>`)
	}
	b.WriteString(`</w:fonts>`)
	return b.String()
}

// cvSectPr — sahifa o'lchami va hoshiyalari (twips): yuqori, o'ng, past, chap.
func cvSectPr(top, right, bottom, left int) string {
	return fmt.Sprintf(`<w:sectPr><w:pgSz w:w="%d" w:h="%d"/>`+
		`<w:pgMar w:top="%d" w:right="%d" w:bottom="%d" w:left="%d" w:header="0" w:footer="0" w:gutter="0"/>`+
		`</w:sectPr>`, cvPageW, cvPageH, top, right, bottom, left)
}

// writeCV rezyume yoki obyektivka paketini outputDir da yozadi va fayl yo'lini qaytaradi.
func (g *DOCX) writeCV(ctx context.Context, pattern, document, styles string, fonts []string,
	photo *cvPhoto, title, author string) (string, error) {
	files := map[string][]byte{
		docContentTypes:  []byte(cvContentTypes),
		docRelsPath:      []byte(docxRootRels),
		docDocumentRels:  []byte(cvDocumentRels(photo)),
		docStylesPath:    []byte(styles),
		docSettingsPath:  []byte(docxSettings),
		docFontTablePath: []byte(cvFontTable(fonts...)),
		docAppPropsPath:  []byte(docxAppProps),
		docCorePropsPath: []byte(docxCoreProps(title, author, time.Now().UTC())),
		docDocumentPath:  []byte(document),
	}
	order := []string{
		docContentTypes, docRelsPath, docCorePropsPath, docAppPropsPath,
		docDocumentPath, docDocumentRels, docStylesPath, docSettingsPath, docFontTablePath,
	}
	if photo != nil {
		files[photo.path()] = photo.data
		order = append(order, photo.path())
	}
	return writeArchive(ctx, g.outputDir, pattern, order, files)
}

// cvStyles — rezyume va obyektivka uchun uslublar: asosiy shrift, o'lchami,
// rangi va qatorlar oralig'i (qolgan formatlash paragraflarning o'zida).
func cvStyles(font string, size int, color string, line int, ooxmlLang string) string {
	f := xmlEscape(font)
	colorXML := ""
	if color != "" {
		colorXML = `<w:color w:val="` + color + `"/>`
	}
	s := strconv.Itoa(size)
	return xmlHeader +
		`<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		`<w:docDefaults><w:rPrDefault><w:rPr>` +
		`<w:rFonts w:ascii="` + f + `" w:eastAsia="` + f + `" w:hAnsi="` + f + `" w:cs="` + f + `"/>` +
		colorXML + `<w:sz w:val="` + s + `"/><w:szCs w:val="` + s + `"/>` +
		`<w:lang w:val="` + ooxmlLang + `" w:eastAsia="en-US" w:bidi="ar-SA"/>` +
		`</w:rPr></w:rPrDefault>` +
		`<w:pPrDefault><w:pPr><w:spacing w:after="0" w:line="` + strconv.Itoa(line) + `" w:lineRule="auto"/></w:pPr></w:pPrDefault>` +
		`</w:docDefaults>` +
		`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/>` +
		`<w:pPr><w:widowControl/></w:pPr></w:style>` +
		`<w:style w:type="table" w:default="1" w:styleId="TableNormal"><w:name w:val="Normal Table"/><w:uiPriority w:val="99"/>` +
		`<w:semiHidden/><w:unhideWhenUsed/><w:tblPr><w:tblInd w:w="0" w:type="dxa"/>` +
		`<w:tblCellMar><w:top w:w="0" w:type="dxa"/><w:left w:w="108" w:type="dxa"/><w:bottom w:w="0" w:type="dxa"/><w:right w:w="108" w:type="dxa"/></w:tblCellMar>` +
		`</w:tblPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/>` +
		`<w:next w:val="Normal"/><w:uiPriority w:val="9"/><w:qFormat/><w:pPr><w:keepNext/><w:outlineLvl w:val="0"/></w:pPr></w:style>` +
		`</w:styles>`
}
