package generator

// themes_photo_shape.go — rasm shakli bilan ajralib turadigan rasmli
// dizaynlar: Ravoq (sharqona ravoq va oltin kontur), Diagonal (qiya
// kesilgan rasm), Tilim (vertikal tilimlarga bo'lingan rasm) va Kollaj
// (rasmlar mozaikasi). Geometriya — photo_frames.go da.

// ===========================================================================
// 20. RAVOQ — qum va loy ranglari, ravoq shaklidagi rasm, oltin kontur
// ===========================================================================

var archTheme = &theme{
	ThemeInfo: ThemeInfo{
		ID: ThemeArch, Name: "Ravoq", Emoji: "🏺", Photos: true,
		Description: "sharqona ravoq",
	},
	pal: palette{
		bg: "F4EBDD", surface: "FFF9F0", surface2: "EADFCC",
		primary: "7A3B22", secondary: "1F5A8A", accent: "C9A24A",
		text: "3A2418", muted: "7A6352", line: "E0D2BC", number: "7A3B22",
		series:   []string{"7A3B22", "1F5A8A", "9A7428", "9C5A3C"},
		onSeries: "FFFFFF", panel: solid("1F5A8A"), onPanel: "FFFFFF", shadow: "7A3B22",
		ink: "7A3B22",
	},
	headFont: "Georgia", bodyFont: "Tahoma", headBold: true,
	cards:      cardStyle{radius: 0.12, shadow: true},
	bulletChar: "•",
	signature:  []string{LayoutTimeline, LayoutPyramid},
	transition: fadeTransition,
	photos:     true,
	photoStyle: "warm sandstone and terracotta tones, soft directional sunlight, gentle shadows",
	photoShape: PhotoPortrait,
	coverShape: PhotoPortrait,
	cover:      archCover,
	closing:    archClosing,
	chrome:     archChrome,
}

// archFrame ravoq rasmini (r.X, r.Y dan slayd pastigacha) oltin hoshiya va
// tashqi kontur bilan chizadi. Rasm bo'lmasa lojuvard "eshik" va yulduz.
func (t *theme) archFrame(c *canvas, r rect, p *Picture, contour float64) {
	gold := t.pal.accent
	if contour > 0 {
		archShape(c, r, contour, shape{line: &stroke{color: gold, width: 1, alpha: 85}})
	}
	archShape(c, r, 0.06, shape{fill: solid(gold)})
	archPhoto(c, r, p, linear(90, "1F5A8A", "163F63"))
	if p == nil {
		cx, cy := r.X+r.W/2, r.Y+r.W*0.75
		khatam(c, cx, cy, r.W*0.2, shape{fill: solid(gold)})
		khatam(c, cx, cy, r.W*0.11, shape{fill: solid("163F63")})
	}
}

// archFloor — slayd pastidagi lojuvard "poydevor" chizig'i.
func archFloor(t *theme, c *canvas, h float64) {
	c.add(rect{0, slideH - h, slideW, h}, shape{fill: solid(t.pal.secondary)})
}

func archCover(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	t.archFrame(c, rect{7.75, 0.62, 4.5, 0}, d.CoverImage, 0.24)
	archFloor(t, c, 0.18)

	x, w := 0.9, 6.3
	khatam(c, 1.1, 1.0, 0.2, shape{fill: solid(p.accent)})
	c.text(rect{1.45, 0.7, w - 0.55, 0.6}, textBody{anchor: "ctr", fit: true, paras: []para{{runs: []run{
		{text: d.University, size: 11.5, bold: true, caps: true, spc: 1.2, color: p.muted, font: t.bodyFont}}}}})
	t.chip(c, x, 1.7, d.WorkType, p.secondary, "FFFFFF")
	c.text(rect{x, 2.35, w, 2.85}, t.titleBlock(d, 38, p.primary, 16, p.muted, 0, "l"))
	c.add(rect{x + 0.05, 5.35, 1.0, 0.05}, shape{fill: solid(p.accent)})
	c.text(rect{x, 5.52, w, 1.05}, textBody{anchor: "ctr", fit: true, paras: t.people(d, 14, p.secondary, p.text, 0, "l")})
	c.text(rect{x, 6.68, 2.0, 0.4}, line1(d.Year, 12, p.muted, t.headFont, "l"))
}

func archClosing(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	t.archFrame(c, rect{1.05, 0.62, 4.3, 0}, d.CoverImage, 0.24)
	archFloor(t, c, 0.18)

	x, w := 6.45, 6.1
	c.text(rect{x, 1.45, w, 1.95}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.labels().Thanks, size: 44, bold: true, color: p.primary, font: t.headFont}}}}})
	khatam(c, x+0.22, 3.75, 0.16, shape{fill: solid(p.accent)})
	c.add(rect{x + 0.5, 3.73, 1.0, 0.04}, shape{fill: solid(p.accent)})
	c.text(rect{x, 4.0, w, 1.2}, textBody{fit: true, paras: []para{{runs: []run{t.tx(d.Topic, 18, p.muted)}}}})
	if d.StudentName != "" {
		c.text(rect{x, 5.4, w, 0.55}, textBody{anchor: "ctr", paras: []para{{runs: []run{
			{text: d.labels().Student + ": ", size: 15, bold: true, color: p.secondary, font: t.bodyFont},
			t.tx(d.StudentName, 15, p.text)}}}})
	}
}

func archChrome(t *theme, c *canvas, s slideInfo) rect {
	p := t.pal
	c.bg = solid(p.bg)
	khatam(c, 0.95, 0.835, 0.16, shape{fill: solid(p.accent)})
	photoTitle(c, 1.25, 9.95, t.hd(s.title, 28, p.primary))
	c.add(rect{11.45, 0.62, 1.13, 0.42}, shape{geom: "roundRect", adj: []int{50000}, fill: solid(p.secondary), text: &textBody{
		anchor: "ctr", inset: [4]float64{0.02, 0.01, 0.02, 0.01},
		paras: []para{{align: "ctr", runs: []run{{text: pageLabel(s), size: 10.5, bold: true, color: "FFFFFF", font: t.bodyFont}}}}}})

	right := 12.58
	const aw = 3.9
	archX := right - aw
	if s.photo != nil {
		right = sideText(contentBody(0), archX-0.15).right()
	}
	y := photoLead(c, s, 0.75, right-0.75, t.tx("", 14.5, p.muted))
	body := contentBody(y)
	if s.photo != nil {
		t.archFrame(c, rect{archX, body.Y, aw, 0}, s.photo, 0.18)
		body = sideText(body, archX-0.15)
	}
	archFloor(t, c, 0.1)
	t.photoFoot(c, s, 0.75, right, p.line, p.muted)
	return body
}

// ===========================================================================
// 21. DIAGONAL — oq fon, zumrad va laym, qiya kesilgan rasm va tasmalar
// ===========================================================================

var diagonalTheme = &theme{
	ThemeInfo: ThemeInfo{
		ID: ThemeDiagonal, Name: "Diagonal", Emoji: "⚡", Photos: true,
		Description: "qiya kesim, dinamik",
	},
	pal: palette{
		bg: "FFFFFF", surface: "F4F8F6", surface2: "E5EFE9",
		primary: "0B6E4F", secondary: "2F9E72", accent: "B7E34B",
		text: "12261F", muted: "4E6159", line: "DCE6E1", number: "0B6E4F",
		series:   []string{"0B6E4F", "2F9E72", "12261F", "5C8A1E"},
		onSeries: "FFFFFF", panel: solid("0B6E4F"), onPanel: "FFFFFF", shadow: "0B6E4F",
		ink: "0B6E4F",
	},
	headFont: "Tahoma", bodyFont: "Calibri", headBold: true,
	cards:      cardStyle{leftBar: true, border: true},
	bulletChar: "/",
	signature:  []string{LayoutTimeline, LayoutMatrix},
	transition: fadeTransition,
	photos:     true,
	photoStyle: "dynamic professional photography, bright daylight, strong diagonal lines",
	photoShape: PhotoPortrait,
	coverShape: PhotoSquare,
	cover:      diagonalCover,
	closing:    diagonalClosing,
	chrome:     diagonalChrome,
}

// diagonalPhoto rasmni (yoki rasm bo'lmasa zumrad panelni) r ga joylab,
// uning bir qirrasini qiya qiladi: qiya chiziq yuqorida xTop, pastda
// xBottom; maskLeft — chiziqning chap tomoni yopiladi. Chiziq bo'ylab
// laym va zumrad tasmalar chiziladi (shift — tasmalar chiziqdan qancha
// (manfiy — chapga) siljigan).
func (t *theme) diagonalPhoto(c *canvas, r rect, p *Picture, xTop, xBottom float64, maskLeft bool, shift float64) {
	if p != nil {
		c.pic(r, p, picFrame{})
	} else {
		c.add(r, shape{fill: linear(45, "0B6E4F", "0E8F66")})
	}
	slantMask(c, xTop, xBottom, maskLeft, t.pal.bg)
	slantStripe(c, xTop+shift, xBottom+shift, 0.14, solid(t.pal.accent))
	slantStripe(c, xTop+shift*1.9, xBottom+shift*1.9, 0.05, solid(t.pal.primary))
}

func diagonalCover(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	t.diagonalPhoto(c, rect{6.6, 0, slideW - 6.6, slideH}, d.CoverImage, 8.1, 6.6, true, -0.4)
	if d.CoverImage == nil {
		c.text(rect{8.6, 2.75, 4.2, 1.5}, line1(d.Year, 60, "FFFFFF", t.headFont, "r"))
	}
	c.add(rect{slideW - 1.45, slideH - 0.62, 1.45, 0.62}, shape{fill: solid(p.primary), text: &textBody{
		anchor: "ctr", inset: [4]float64{0.02, 0.01, 0.02, 0.01},
		paras: []para{{align: "ctr", runs: []run{{text: d.Year, size: 14, bold: true, color: "FFFFFF", font: t.headFont}}}}}})

	x, w := 0.8, 5.1
	c.text(rect{x, 0.65, w, 0.75}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.University, size: 11.5, bold: true, caps: true, spc: 1.2, color: p.muted, font: t.bodyFont}}}}})
	t.chip(c, x, 1.65, d.WorkType, p.primary, "FFFFFF")
	c.text(rect{x, 2.3, w, 2.95}, t.titleBlock(d, 34, p.text, 16, p.muted, 0, "l"))
	c.add(rect{x + 0.05, 5.4, 1.2, 0.08}, shape{fill: solid(p.accent)})
	c.text(rect{x, 5.6, 4.9, 1.0}, textBody{anchor: "ctr", fit: true, paras: t.people(d, 14, p.primary, p.text, 0, "l")})
}

func diagonalClosing(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	t.diagonalPhoto(c, rect{0, 0, 6.7, slideH}, d.CoverImage, 5.2, 6.7, false, 0.4)

	x, w := 7.75, 4.95
	c.text(rect{x, 1.45, w, 1.95}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.labels().Thanks, size: 42, bold: true, color: p.text, font: t.headFont}}}}})
	c.add(rect{x + 0.05, 3.62, 1.2, 0.08}, shape{fill: solid(p.accent)})
	c.text(rect{x, 3.85, w, 1.3}, textBody{fit: true, paras: []para{{runs: []run{t.tx(d.Topic, 18, p.muted)}}}})
	if d.StudentName != "" {
		c.text(rect{x, 5.35, w, 0.55}, textBody{anchor: "ctr", paras: []para{{runs: []run{
			{text: d.labels().Student + ": ", size: 15, bold: true, color: p.primary, font: t.bodyFont},
			t.tx(d.StudentName, 15, p.text)}}}})
	}
}

func diagonalChrome(t *theme, c *canvas, s slideInfo) rect {
	p := t.pal
	c.bg = solid(p.bg)
	right := 12.58
	const px = 9.15 // rasmning pastki (eng chap) qirrasi
	if s.photo != nil {
		t.diagonalPhoto(c, rect{px, 0, slideW - px, slideH}, s.photo, px+0.85, px, true, -0.22)
		right = px - 0.62
	}
	titleW := right - 0.75
	if s.photo == nil {
		titleW -= 1.3
		c.add(rect{11.5, 0.6, 1.08, 0.42}, shape{fill: solid(p.primary), text: &textBody{
			anchor: "ctr", inset: [4]float64{0.02, 0.01, 0.02, 0.01},
			paras: []para{{align: "ctr", runs: []run{{text: pageLabel(s), size: 11, bold: true, color: "FFFFFF", font: t.bodyFont}}}}}})
	}
	photoTitle(c, 0.75, titleW, t.hd(s.title, 26, p.text))
	c.add(rect{0.8, 1.3, 0.9, 0.08}, shape{fill: solid(p.accent)})
	c.add(rect{1.75, 1.3, 0.25, 0.08}, shape{fill: solid(p.primary)})
	y := photoLead(c, s, 0.75, right-0.75, t.tx("", 15, p.muted))

	c.add(rect{0.75, 6.98, right - 0.75, 0.012}, shape{fill: solid(p.line)})
	if s.photo == nil {
		t.footer(c, s, 0.75, right, p.muted)
	} else {
		c.text(rect{0.75, 7.02, right - 2.45, 0.32}, line1(s.topic, 10, p.muted, t.bodyFont, "l"))
		c.text(rect{right - 1.6, 7.02, 1.6, 0.32}, textBody{anchor: "ctr", paras: []para{{align: "r", runs: []run{
			{text: pageLabel(s), size: 10, bold: true, color: p.primary, font: t.bodyFont}}}}})
	}
	return rect{0.75, y, right - 0.75, 6.8 - y}
}

// ===========================================================================
// 22. TILIM — och kulrang fon, slate va ko'k, pog'onali vertikal tilimlar
// ===========================================================================

var slicesTheme = &theme{
	ThemeInfo: ThemeInfo{
		ID: ThemeSlices, Name: "Tilim", Emoji: "🎚", Photos: true,
		Description: "tilimlangan rasm",
	},
	pal: palette{
		bg: "F6F7F9", surface: "FFFFFF", surface2: "EBEEF3",
		primary: "202734", secondary: "2F6BFF", accent: "2F6BFF",
		text: "202734", muted: "5B6475", line: "DDE1E8", number: "2F6BFF",
		series:   []string{"2F6BFF", "202734", "4C7DFF", "138A8A"},
		onSeries: "FFFFFF", panel: solid("202734"), onPanel: "FFFFFF", shadow: "202734",
	},
	headFont: "Calibri", bodyFont: "Cambria", headBold: true,
	cards:      cardStyle{radius: 0.06, border: true},
	bulletChar: "■",
	signature:  []string{LayoutHub, LayoutPyramid},
	transition: fadeTransition,
	photos:     true,
	photoStyle: "clean bright photograph, crisp detail, strong vertical lines",
	photoShape: PhotoPortrait,
	coverShape: PhotoSquare,
	cover:      slicesCover,
	closing:    slicesClosing,
	chrome:     slicesChrome,
}

// slicesFallback — rasm bo'lmaganda tilimlar ko'k tuslarda.
var slicesFallback = []string{"2F6BFF", "202734", "4C7DFF", "7FA3FF", "138A8A"}

// slicedOrTones rasmni tilimlarga bo'lib chizadi; rasm bo'lmasa tilimlar
// rangli bo'ladi.
func slicedOrTones(c *canvas, p *Picture, parts []rect) {
	if p != nil {
		slicedPhoto(c, p, parts, picFrame{})
		return
	}
	for i, r := range parts {
		col := slicesFallback[i%len(slicesFallback)]
		c.add(r, shape{fill: linear(90, mixHex(col, "FFFFFF", 0.25), col)})
	}
}

func slicesCover(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	parts := staggered(rect{5.95, 0.45, 6.9, 6.6}, []float64{0.25, 0.75, 0, 0.55, 0.2}, 0.12)
	slicedOrTones(c, d.CoverImage, parts)
	c.add(rect{parts[2].X, parts[2].bottom() + 0.18, parts[2].W, 0.08}, shape{fill: solid(p.secondary)})
	if d.CoverImage == nil {
		c.text(rect{parts[1].X, 3.0, parts[3].right() - parts[1].X, 1.2}, line1(d.Year, 44, "FFFFFF", t.headFont, "ctr"))
	}

	x, w := 0.8, 4.85
	c.text(rect{x, 0.65, w, 0.75}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.University, size: 11.5, bold: true, caps: true, spc: 1.2, color: p.muted, font: t.headFont}}}}})
	c.add(rect{x + 0.05, 1.6, 0.8, 0.07}, shape{fill: solid(p.secondary)})
	c.text(rect{x, 1.78, w, 0.42}, textBody{paras: []para{{runs: []run{
		{text: d.WorkType, size: 12.5, bold: true, caps: true, spc: 4, color: p.secondary, font: t.headFont}}}}})
	c.text(rect{x, 2.3, w, 3.0}, t.titleBlock(d, 36, p.text, 15, p.muted, 0, "l"))
	c.text(rect{x, 5.5, w, 1.0}, textBody{anchor: "ctr", fit: true, paras: t.people(d, 13.5, p.secondary, p.text, 0, "l")})
	if d.CoverImage != nil {
		c.text(rect{x, 6.65, 2.0, 0.4}, line1(d.Year, 12, p.muted, t.headFont, "l"))
	}
}

func slicesClosing(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	parts := staggered(rect{0.8, 0.7, 4.6, 6.1}, []float64{0.4, 0, 0.25}, 0.12)
	slicedOrTones(c, d.CoverImage, parts)

	x, w := 6.2, 6.3
	c.text(rect{x, 1.5, w, 1.95}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.labels().Thanks, size: 44, bold: true, color: p.text, font: t.headFont}}}}})
	c.add(rect{x + 0.05, 3.62, 0.8, 0.07}, shape{fill: solid(p.secondary)})
	c.text(rect{x, 3.85, w, 1.25}, textBody{fit: true, paras: []para{{runs: []run{t.tx(d.Topic, 18, p.muted)}}}})
	if d.StudentName != "" {
		c.text(rect{x, 5.3, w, 0.55}, textBody{anchor: "ctr", paras: []para{{runs: []run{
			{text: d.labels().Student + ": ", size: 15, bold: true, color: p.secondary, font: t.headFont},
			t.tx(d.StudentName, 15, p.text)}}}})
	}
}

func slicesChrome(t *theme, c *canvas, s slideInfo) rect {
	p := t.pal
	c.bg = solid(p.bg)
	photoTitle(c, 0.75, 10.4, t.hd(s.title, 28, p.text))
	c.add(rect{0.8, 1.3, 0.7, 0.06}, shape{fill: solid(p.secondary)})
	c.text(rect{11.2, 0.62, 1.38, 0.45}, textBody{anchor: "ctr", paras: []para{{align: "r", runs: []run{
		{text: pageLabel(s), size: 11, bold: true, color: p.secondary, font: t.headFont}}}}})

	right := 12.58
	const sw = 3.9
	if s.photo != nil {
		right = sideText(contentBody(0), right-sw).right()
	}
	y := photoLead(c, s, 0.75, right-0.75, t.tx("", 14.5, p.muted))
	body := contentBody(y)
	if s.photo != nil {
		area := rect{12.58 - sw, body.Y, sw, body.H}
		slicedPhoto(c, s.photo, staggered(area, []float64{0, 0.3, 0.12}, 0.1), picFrame{})
		body = sideText(body, area.X)
	}
	t.photoFoot(c, s, 0.75, right, p.line, p.muted)
	return body
}

// ===========================================================================
// 23. KOLLAJ — oq fon, qora va kungaboqar sariq, rasmlar mozaikasi
// ===========================================================================

var collageTheme = &theme{
	ThemeInfo: ThemeInfo{
		ID: ThemeCollage, Name: "Kollaj", Emoji: "🧩", Photos: true,
		Description: "rasmlar mozaikasi",
	},
	pal: palette{
		bg: "FAFAF7", surface: "FFFFFF", surface2: "F1F0EA",
		primary: "1A1A1A", secondary: "E4572E", accent: "F2B705",
		text: "1A1A1A", muted: "5A5A55", line: "E3E2DC", number: "1A1A1A",
		series:   []string{"1A1A1A", "E4572E", "2E86AB", "3D7A4F"},
		onSeries: "FFFFFF", panel: solid("1A1A1A"), onPanel: "FFFFFF", shadow: "1A1A1A",
		ink: "1A1A1A",
	},
	headFont: "Century Gothic", bodyFont: "Calibri", headBold: true,
	cards:      cardStyle{shadow: true, leftBar: true},
	bulletChar: "■",
	signature:  []string{LayoutMatrix, LayoutCycle},
	transition: fadeTransition,
	photos:     true,
	photoStyle: "vivid editorial daylight photography, punchy natural colours",
	photoShape: PhotoSquare,
	coverShape: PhotoSquare,
	cover:      collageCover,
	closing:    collageClosing,
	chrome:     collageChrome,
}

// collageGap — mozaika kataklari orasidagi oraliq.
const collageGap = 0.06

// collageMosaic taqdimot rasmlaridan (titul rasmi — eng katta katakda)
// mozaika chizadi; reverse — kataklar teskari tartibda (yakuniy slayd).
// Rasm umuman bo'lmasa kataklar rangli bloklar bo'ladi.
func (t *theme) collageMosaic(c *canvas, area rect, d *Deck, reverse bool) {
	pics := deckPhotos(t, d, 5)
	if len(pics) == 0 {
		cols := []string{t.pal.primary, t.pal.accent, t.pal.secondary, "2E86AB"}
		cells := mosaicCells(area, len(cols), collageGap)
		for i, r := range cells {
			c.add(r, shape{fill: solid(cols[i])})
		}
		c.text(cells[0].inset(0.4, 0.4), textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
			{text: d.Year, size: 54, bold: true, color: "FFFFFF", font: t.headFont}}}}})
		return
	}
	cells := mosaicCells(area, len(pics), collageGap)
	for i, pic := range pics {
		j := i
		if reverse {
			j = len(cells) - 1 - i
		}
		c.pic(cells[j], pic, picFrame{})
	}
}

func collageCover(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	t.collageMosaic(c, rect{6.25, 0, slideW - 6.25, slideH}, d, false)
	c.add(rect{5.7, 5.3, 1.1, 1.1}, shape{fill: solid(p.accent)})

	x, w := 0.8, 4.75
	c.text(rect{x, 0.65, w, 0.75}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.University, size: 11.5, bold: true, caps: true, spc: 1.2, color: p.muted, font: t.bodyFont}}}}})
	t.chip(c, x, 1.65, d.WorkType, p.accent, p.text)
	c.text(rect{x, 2.3, w, 2.9}, t.titleBlock(d, 34, p.text, 15, p.muted, 0, "l"))
	c.text(rect{x, 5.4, 4.7, 1.0}, textBody{anchor: "ctr", fit: true, paras: t.people(d, 13.5, p.secondary, p.text, 0, "l")})
	c.text(rect{x, 6.65, 2.0, 0.4}, line1(d.Year, 12, p.muted, t.bodyFont, "l"))
}

func collageClosing(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	t.collageMosaic(c, rect{0, 0, 5.8, slideH}, d, true)
	c.add(rect{5.3, 1.05, 1.0, 1.0}, shape{fill: solid(p.accent)})

	x, w := 6.9, 5.6
	c.text(rect{x, 1.5, w, 1.95}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.labels().Thanks, size: 42, bold: true, color: p.text, font: t.headFont}}}}})
	c.add(rect{x + 0.05, 3.62, 1.0, 0.1}, shape{fill: solid(p.accent)})
	c.text(rect{x, 3.9, w, 1.25}, textBody{fit: true, paras: []para{{runs: []run{t.tx(d.Topic, 18, p.muted)}}}})
	if d.StudentName != "" {
		c.text(rect{x, 5.35, w, 0.55}, textBody{anchor: "ctr", paras: []para{{runs: []run{
			{text: d.labels().Student + ": ", size: 15, bold: true, color: p.secondary, font: t.bodyFont},
			t.tx(d.StudentName, 15, p.text)}}}})
	}
}

func collageChrome(t *theme, c *canvas, s slideInfo) rect {
	p := t.pal
	c.bg = solid(p.bg)
	photoTitle(c, 0.75, 10.6, t.hd(s.title, 28, p.text))
	c.add(rect{0.78, 1.26, 1.0, 0.1}, shape{fill: solid(p.accent)})
	c.add(rect{11.95, 0.5, 0.63, 0.63}, shape{fill: solid(p.primary), text: &textBody{
		anchor: "ctr", inset: [4]float64{0.01, 0.01, 0.01, 0.01},
		paras: []para{{align: "ctr", runs: []run{{text: pad2(s.num), size: 14, bold: true, color: "FFFFFF", font: t.headFont}}}}}})

	right := 12.58
	const off = 0.2
	size := 3.7
	if s.photo != nil {
		right = sideText(contentBody(0), 12.58-off-size).right()
	}
	y := photoLead(c, s, 0.75, right-0.75, t.tx("", 15, p.muted))
	body := contentBody(y)
	if s.photo != nil {
		size = min(size, body.H-off)
		ph := rect{12.58 - off - size, body.Y + (body.H-size-off)/2, size, size}
		c.add(rect{ph.X + off, ph.Y + off, size, size}, shape{fill: solid(p.accent)})
		c.pic(ph, s.photo, picFrame{})
		body = sideText(body, 12.58-off-3.7)
	}
	t.photoFoot(c, s, 0.75, right, p.line, p.muted)
	return body
}
