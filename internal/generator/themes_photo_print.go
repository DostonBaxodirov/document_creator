package generator

// themes_photo_print.go — "bosma" uslubidagi rasmli dizaynlar: Galereya
// (muzey paspartusi va yorlig'i), Albom (kraft qog'ozdagi polaroidlar) va
// Oltin (siljigan oltin ramka). Umumiy qoidalar — themes_photo.go da.

// photoTitle — mazmunli slayd sarlavhasi (bir qator, sig'masa kichrayadi).
func photoTitle(c *canvas, x, w float64, r run) {
	c.text(rect{x, 0.36, w, 0.95}, textBody{anchor: "ctr", fit: true, minFit: 0.6, paras: []para{{runs: []run{r}}}})
}

// photoLead — sarlavha ostidagi lead (bo'lsa); mazmun boshlanadigan y ni
// qaytaradi.
func photoLead(c *canvas, s slideInfo, x, w float64, r run) float64 {
	if s.lead == "" {
		return 1.6
	}
	r.text = s.lead
	c.text(rect{x, 1.42, w, 0.64}, textBody{anchor: "ctr", fit: true, minFit: 0.7, paras: []para{{runs: []run{r}}}})
	return 2.2
}

// photoFoot — pastki chiziq va kolontitul (x dan right gacha).
func (t *theme) photoFoot(c *canvas, s slideInfo, x, right float64, line, color string) {
	c.add(rect{x, 6.98, right - x, 0.012}, shape{fill: solid(line)})
	t.footer(c, s, x, right, color)
}

// sideText — mazmun maydonidan o'ng tomondagi rasm (photoX dan boshlanadi)
// uchun joy qoldirilgan matn maydoni.
func sideText(body rect, photoX float64) rect {
	const gap = 0.45
	return rect{body.X, body.Y, photoX - gap - body.X, body.H}
}

// contentBody — mazmunli slaydning standart mazmun maydoni (y dan 6.8 gacha).
func contentBody(y float64) rect { return rect{0.75, y, 11.83, 6.8 - y} }

// ===========================================================================
// 17. GALEREYA — muzey devori, oq paspartu, latun yorliq
// ===========================================================================

var galleryTheme = &theme{
	ThemeInfo: ThemeInfo{
		ID: ThemeGallery, Name: "Galereya", Emoji: "🖼", Photos: true,
		Description: "muzey paspartusi",
	},
	pal: palette{
		bg: "ECE9E4", surface: "F8F6F2", surface2: "E2DED7",
		primary: "2E2B28", secondary: "6B645C", accent: "A8864B",
		text: "2E2B28", muted: "6B645C", line: "D2CCC2", number: "8C6E3C",
		series:   []string{"2E2B28", "8C6E3C", "6B645C", "4A4540"},
		onSeries: "FFFFFF", panel: solid("2E2B28"), onPanel: "F8F6F2", shadow: "2E2B28",
		ink: "2E2B28",
	},
	headFont: "Georgia", bodyFont: "Calibri Light", quoteItalic: true,
	cards:      cardStyle{border: true, borderW: 0.75},
	bulletChar: "–",
	signature:  []string{LayoutStatement, LayoutPyramid},
	transition: fadeTransition,
	photos:     true,
	photoStyle: "fine-art documentary photography, soft gallery light, muted natural colours",
	photoShape: PhotoPortrait,
	coverShape: PhotoSquare,
	cover:      galleryCover,
	closing:    galleryClosing,
	chrome:     galleryChrome,
}

// galleryMat — oq paspartu: ichida ingichka chiziqli rasm (m — chekka),
// label bo'lsa pastki chekkada muzey yorlig'i kabi yozuv. Rasm bo'lmasa
// fallback chiziladi.
func (t *theme) galleryMat(c *canvas, r rect, m float64, p *Picture, label string, fallback func(win rect)) {
	c.add(r, shape{fill: solid("FFFFFF"), shadow: &shadow{blur: 18, dist: 6, dir: 90, color: "2E2B28", alpha: 22}})
	bottom := m
	if label != "" {
		bottom = m + 0.34
	}
	win := rect{r.X + m, r.Y + m, r.W - 2*m, r.H - m - bottom}
	if p != nil {
		c.pic(win, p, picFrame{line: &stroke{color: "2E2B28", width: 0.5, alpha: 55}})
	} else if fallback != nil {
		fallback(win)
	}
	if label != "" {
		c.text(rect{win.X, win.bottom() + 0.06, win.W, bottom - 0.12}, textBody{anchor: "ctr", fit: true, minFit: 0.7,
			inset: [4]float64{0.02, 0.01, 0.02, 0.01}, paras: []para{{align: "ctr", runs: []run{
				{text: label, size: 9.5, caps: true, spc: 2, color: t.pal.muted, font: t.bodyFont}}}}})
	}
}

// galleryPlate — rasm bo'lmaganda paspartu ichidagi to'q lavha.
func galleryPlate(t *theme, c *canvas, r rect, d *Deck) {
	c.add(r, shape{fill: linear(90, "3A3632", "24211F")})
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	ring(c, cx, cy, min(r.W, r.H)*0.36, t.pal.accent, 1.25, 80, "")
	ring(c, cx, cy, min(r.W, r.H)*0.42, "FFFFFF", 0.75, 18, "")
	c.text(rect{r.X + 0.3, cy - 0.55, r.W - 0.6, 1.1}, line1(d.Year, 40, "F8F6F2", t.headFont, "ctr"))
}

// museumLabel — paspartu yonidagi kichik oq yorliq (ikki qator).
func (t *theme) museumLabel(c *canvas, r rect, head, sub string) {
	c.add(r, shape{fill: solid("FFFFFF"), shadow: &shadow{blur: 6, dist: 2, dir: 90, color: "2E2B28", alpha: 15}, text: &textBody{
		anchor: "ctr", fit: true, minFit: 0.6, inset: [4]float64{0.14, 0.04, 0.14, 0.04}, paras: []para{
			{runs: []run{{text: head, size: 9.5, bold: true, caps: true, spc: 1.5, color: t.pal.text, font: "Calibri"}}},
			{runs: []run{{text: sub, size: 9.5, color: t.pal.muted, font: t.bodyFont}}},
		}}})
}

func galleryCover(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	glowDot(c, 9.85, 0.45, 2.4, "FFFFFF", 70)
	mat := rect{7.15, 0.85, 5.4, 5.25}
	t.galleryMat(c, mat, 0.36, d.CoverImage, "", func(win rect) { galleryPlate(t, c, win, d) })
	t.museumLabel(c, rect{mat.right() - 2.9, mat.bottom() + 0.3, 2.9, 0.68}, d.WorkType, d.Year)

	x, w := 0.9, 5.75
	c.text(rect{x, 0.75, w, 0.8}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.University, size: 11.5, caps: true, spc: 1.5, color: p.muted, font: t.bodyFont}}}}})
	c.add(rect{x + 0.05, 1.72, 0.9, 0.035}, shape{fill: solid(p.accent)})
	c.text(rect{x, 1.95, w, 3.3}, t.titleBlock(d, 38, p.text, 16, p.muted, 0, "l"))
	c.text(rect{x, 5.45, w, 1.0}, textBody{anchor: "ctr", fit: true, paras: t.people(d, 13.5, p.number, p.text, 0, "l")})
}

func galleryClosing(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	glowDot(c, 3.3, 0.5, 2.2, "FFFFFF", 70)
	mat := rect{0.85, 1.0, 4.9, 4.95}
	t.galleryMat(c, mat, 0.34, d.CoverImage, "", func(win rect) { galleryPlate(t, c, win, d) })
	t.museumLabel(c, rect{mat.X, mat.bottom() + 0.3, 2.6, 0.68}, d.WorkType, d.Year)

	x, w := 6.6, 5.9
	c.text(rect{x, 1.55, w, 1.9}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.labels().Thanks, size: 44, color: p.text, font: t.headFont}}}}})
	c.add(rect{x + 0.05, 3.65, 0.9, 0.035}, shape{fill: solid(p.accent)})
	c.text(rect{x, 3.85, w, 1.25}, textBody{fit: true, paras: []para{{runs: []run{t.tx(d.Topic, 18, p.muted)}}}})
	if d.StudentName != "" {
		c.text(rect{x, 5.3, w, 0.55}, textBody{anchor: "ctr", paras: []para{{runs: []run{
			{text: d.labels().Student + ": ", size: 15, bold: true, color: p.number, font: "Calibri"},
			t.tx(d.StudentName, 15, p.text)}}}})
	}
}

func galleryChrome(t *theme, c *canvas, s slideInfo) rect {
	p := t.pal
	c.bg = solid(p.bg)
	photoTitle(c, 0.75, 10.4, t.hd(s.title, 28, p.text))
	c.add(rect{0.8, 1.3, 0.6, 0.03}, shape{fill: solid(p.accent)})
	c.text(rect{11.2, 0.62, 1.38, 0.45}, textBody{anchor: "ctr", paras: []para{{align: "r", runs: []run{
		{text: pageLabel(s), size: 11, spc: 1, color: p.number, font: "Calibri"}}}}})

	right := 12.58
	var mat rect
	if s.photo != nil {
		mat = rect{right - 3.75, 0, 3.75, 0}
		right = sideText(contentBody(0), mat.X).right()
	}
	y := photoLead(c, s, 0.75, right-0.75, run{size: 15, italic: true, color: p.muted, font: t.bodyFont})
	body := contentBody(y)
	if s.photo != nil {
		mat.Y, mat.H = y, body.H
		t.galleryMat(c, mat, 0.28, s.photo, "№ "+pad2(s.num), nil)
		body = sideText(body, mat.X)
	}
	t.photoFoot(c, s, 0.75, right, p.line, p.muted)
	return body
}

// ===========================================================================
// 18. ALBOM — kraft qog'oz, burilgan polaroidlar, skotch, qo'lyozma izohlar
// ===========================================================================

var albumTheme = &theme{
	ThemeInfo: ThemeInfo{
		ID: ThemeAlbum, Name: "Albom", Emoji: "📔", Photos: true,
		Description: "polaroid va skotch",
	},
	pal: palette{
		bg: "F1E7D3", surface: "FFFDF7", surface2: "F6EDDC",
		primary: "2F3E55", secondary: "3E6FA8", accent: "C8553D",
		text: "2B2620", muted: "6B5A44", line: "D8C6A3", number: "3E6FA8",
		series:   []string{"3E6FA8", "C8553D", "4F7F52", "A0722A"},
		onSeries: "FFFFFF", panel: solid("3E6FA8"), onPanel: "FFFFFF", shadow: "5A4630",
	},
	headFont: "Georgia", bodyFont: "Trebuchet MS", headBold: true,
	cards:      cardStyle{shadow: true, tab: true},
	bulletChar: "●",
	signature:  []string{LayoutTimeline, LayoutCycle},
	transition: fadeTransition,
	photos:     true,
	photoStyle: "warm candid documentary photo with a nostalgic film look, soft natural light, light grain",
	photoShape: PhotoSquare,
	coverShape: PhotoSquare,
	cover:      albumCover,
	closing:    albumClosing,
	chrome:     albumChrome,
}

// albumHand — qo'lyozma izoh shrifti.
const albumHand = "Comic Sans MS"

// albumPastel — rasm bo'lmaganda polaroid oynasidagi pastel manzara.
func albumPastel(c *canvas, win rect, deg float64) {
	cx, cy := win.X+win.W/2, win.Y+win.H/2
	c.add(win, shape{fill: linear(90, "BFD7EA", "F6D6AD"), rot: deg})
	sun := rect{win.X + win.W*0.56, win.Y + win.H*0.18, win.W * 0.24, win.W * 0.24}
	c.add(rotAbout(sun, cx, cy, deg), shape{geom: "ellipse", fill: solidA("FFFFFF", 75), rot: deg})
	ground := rect{win.X, win.Y + win.H*0.72, win.W, win.H * 0.28}
	c.add(rotAbout(ground, cx, cy, deg), shape{fill: solidA("8DB48E", 65), rot: deg})
}

// albumNote — polaroid ortidagi sariq qog'oz eslatma (chiziqli).
func albumNote(c *canvas, r rect, deg float64) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	c.add(r, shape{fill: solid("FFF3C9"), rot: deg, shadow: &shadow{blur: 8, dist: 2, dir: 90, color: "5A4630", alpha: 18}})
	for i := range 4 {
		l := rect{r.X + 0.35, r.Y + 0.9 + float64(i)*0.45, r.W - 0.7, 0.012}
		c.add(rotAbout(l, cx, cy, deg), shape{fill: solidA("C8B27A", 60), rot: deg})
	}
}

func albumCover(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid("E3CFAE")
	albumNote(c, rect{7.0, 1.45, 3.4, 3.9}, -7)
	frame := rect{7.8, 0.72, 4.6, 5.7}
	polaroid(c, frame, 3, d.CoverImage, &run{text: d.Year, size: 22, color: p.secondary, font: albumHand}, true, albumPastel)

	x, w := 0.9, 6.0
	c.text(rect{x, 0.65, w, 0.75}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.University, size: 11.5, bold: true, caps: true, spc: 1.2, color: p.muted, font: t.bodyFont}}}}})
	t.chip(c, x, 1.65, d.WorkType, p.secondary, "FFFFFF")
	c.text(rect{x, 2.3, w, 2.9}, t.titleBlock(d, 36, p.text, 16, p.muted, 0, "l"))
	c.add(rect{x + 0.05, 5.32, 2.4, 0.07}, shape{geom: "roundRect", adj: []int{50000}, fill: solid(p.accent), rot: -1.5})
	c.text(rect{x, 5.55, w, 1.05}, textBody{anchor: "ctr", fit: true, paras: t.people(d, 14, p.secondary, p.text, 0, "l")})
}

func albumClosing(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid("E3CFAE")
	albumNote(c, rect{3.2, 1.6, 3.0, 3.6}, 6)
	polaroid(c, rect{1.0, 0.95, 4.3, 5.4}, -3, d.CoverImage, &run{text: d.Year, size: 20, color: p.secondary, font: albumHand}, true, albumPastel)

	x, w := 6.5, 6.0
	c.text(rect{x, 1.5, w, 1.95}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.labels().Thanks, size: 44, bold: true, color: p.text, font: t.headFont}}}}})
	c.add(rect{x + 0.05, 3.62, 1.6, 0.07}, shape{geom: "roundRect", adj: []int{50000}, fill: solid(p.accent), rot: -1.5})
	c.text(rect{x, 3.85, w, 1.25}, textBody{fit: true, paras: []para{{runs: []run{
		{text: d.Topic, size: 18, color: p.muted, font: albumHand}}}}})
	if d.StudentName != "" {
		c.text(rect{x, 5.3, w, 0.55}, textBody{anchor: "ctr", paras: []para{{runs: []run{
			{text: d.labels().Student + ": ", size: 15, bold: true, color: p.secondary, font: t.bodyFont},
			t.tx(d.StudentName, 15, p.text)}}}})
	}
}

func albumChrome(t *theme, c *canvas, s slideInfo) rect {
	p := t.pal
	c.bg = solid(p.bg)
	photoTitle(c, 0.75, 10.5, t.hd(s.title, 28, p.text))
	c.add(rect{0.82, 1.28, 1.2, 0.07}, shape{geom: "roundRect", adj: []int{50000}, fill: solid(p.accent), rot: -1.2})
	c.text(rect{11.2, 0.55, 1.4, 0.5}, textBody{anchor: "ctr", paras: []para{{align: "r", runs: []run{
		{text: "№ " + pad2(s.num), size: 15, color: p.secondary, font: albumHand}}}}})

	right := 12.58
	const fw, fh = 3.75, 4.3
	if s.photo != nil {
		right = sideText(contentBody(0), right-fw).right()
	}
	y := photoLead(c, s, 0.75, right-0.75, t.tx("", 14.5, p.muted))
	body := contentBody(y)
	if s.photo != nil {
		frame := rect{12.58 - fw, body.Y + (body.H-fh)/2, fw, fh}
		deg := 2.2
		if s.num%2 == 1 {
			deg = -1.8
		}
		polaroid(c, frame, deg, s.photo, &run{text: "№ " + pad2(s.num), size: 13, color: p.muted, font: albumHand}, true, nil)
		body = sideText(body, frame.X)
	}
	t.photoFoot(c, s, 0.75, right, p.line, p.muted)
	return body
}

// ===========================================================================
// 19. OLTIN — fil suyagi va ko'mir, siljigan oltin ramka, hashamat
// ===========================================================================

var goldTheme = &theme{
	ThemeInfo: ThemeInfo{
		ID: ThemeGold, Name: "Oltin", Emoji: "👑", Photos: true,
		Description: "hashamatli oltin ramka",
	},
	pal: palette{
		bg: "F7F2E8", surface: "FFFDF8", surface2: "EFE7D6",
		primary: "1D1B18", secondary: "8A6D2F", accent: "B89443",
		text: "1D1B18", muted: "6B6458", line: "E2D7C1", number: "8A6D2F",
		series:   []string{"1D1B18", "8A6D2F", "4A443B", "6E5624"},
		onSeries: "FFFFFF", panel: solid("1D1B18"), onPanel: "F7F2E8", shadow: "1D1B18",
		ink: "8A6D2F",
	},
	headFont: "Cambria", bodyFont: "Century Gothic", quoteItalic: true,
	cards:      cardStyle{border: true, borderW: 0.75, tab: true},
	bulletChar: "◆",
	signature:  []string{LayoutPyramid, LayoutStatement},
	transition: fadeTransition,
	photos:     true,
	photoStyle: "refined low-key photography, warm shadows, subtle golden highlights",
	photoShape: PhotoPortrait,
	coverShape: PhotoPortrait,
	cover:      goldCover,
	closing:    goldClosing,
	chrome:     goldChrome,
}

// goldOffset — rasm ortidagi siljigan oltin ramka chizig'i.
const goldOffset = 0.18

// goldFramed rasmni siljigan oltin ramka bilan chizadi (ramka rasm ortida —
// faqat o'ng va pastki qirralari ko'rinadi). Rasm bo'lmasa monogramma.
func (t *theme) goldFramed(c *canvas, r rect, p *Picture, d *Deck) {
	c.add(rect{r.X + goldOffset, r.Y + goldOffset, r.W, r.H}, shape{line: &stroke{color: t.pal.accent, width: 1.5}})
	if p != nil {
		c.pic(r, p, picFrame{})
		return
	}
	c.add(r, shape{fill: linear(90, "2A2621", "171512")})
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rr := min(r.W, r.H) * 0.34
	ring(c, cx, cy, rr, t.pal.accent, 1.5, 90, "")
	ring(c, cx, cy, rr*0.82, t.pal.accent, 0.75, 60, "")
	if d != nil {
		c.text(rect{r.X + 0.2, cy - 0.5, r.W - 0.4, 1.0}, line1(d.Year, 30, "E9D9A8", t.headFont, "ctr"))
	}
}

func goldCover(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	c.add(rect{0, 0, 7.2, slideH}, shape{fill: linear(90, "23201C", "171512")})
	c.add(rect{7.05, 3.6, 0.3, 0.3}, shape{geom: "diamond", fill: solid(p.accent)})
	t.goldFramed(c, rect{8.3, 0.7, 3.85, 5.95}, d.CoverImage, d)
	c.text(rect{8.3, 6.8, 4.03, 0.42}, line1(d.Year, 13, p.muted, t.headFont, "r"))

	x, w := 0.9, 5.7
	c.text(rect{x, 0.6, w, 0.8}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.University, size: 11, caps: true, spc: 1.5, color: "D9C79A", font: t.bodyFont}}}}})
	c.add(rect{x + 0.05, 1.6, 1.1, 0.02}, shape{fill: solid(p.accent)})
	c.text(rect{x, 1.75, w, 0.42}, textBody{paras: []para{{runs: []run{
		{text: d.WorkType, size: 12, caps: true, spc: 4, color: p.accent, font: t.bodyFont}}}}})
	c.text(rect{x, 2.3, w, 3.0}, t.titleBlock(d, 36, "F7F2E8", 15, "D8CFBF", 0, "l"))
	c.text(rect{x, 5.55, w, 1.05}, textBody{anchor: "ctr", fit: true, paras: t.people(d, 13.5, p.accent, "F7F2E8", 0, "l")})
}

func goldClosing(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.darkMap = true
	c.bg = linear(90, "23201C", "171512")
	c.add(rect{0.3, 0.3, slideW - 0.6, slideH - 0.6}, shape{line: &stroke{color: p.accent, width: 0.75, alpha: 55}})
	t.goldFramed(c, rect{1.0, 0.95, 3.6, 5.5}, d.CoverImage, d)

	x, w := 5.7, 6.8
	c.text(rect{x, 1.5, w, 1.95}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.labels().Thanks, size: 44, color: "F7F2E8", font: t.headFont}}}}})
	c.add(rect{x + 0.05, 3.62, 1.1, 0.02}, shape{fill: solid(p.accent)})
	c.add(rect{x + 1.22, 3.56, 0.14, 0.14}, shape{geom: "diamond", fill: solid(p.accent)})
	c.text(rect{x, 3.85, w, 1.25}, textBody{fit: true, paras: []para{{runs: []run{t.tx(d.Topic, 17, "D8CFBF")}}}})
	if d.StudentName != "" {
		c.text(rect{x, 5.3, w, 0.55}, textBody{anchor: "ctr", paras: []para{{runs: []run{
			{text: d.labels().Student + ": ", size: 14, bold: true, color: p.accent, font: t.bodyFont},
			t.tx(d.StudentName, 14, "F7F2E8")}}}})
	}
}

func goldChrome(t *theme, c *canvas, s slideInfo) rect {
	p := t.pal
	c.bg = solid(p.bg)
	photoTitle(c, 0.75, 10.3, t.hd(s.title, 30, p.text))
	c.add(rect{0.8, 1.31, 0.7, 0.02}, shape{fill: solid(p.accent)})
	c.add(rect{1.55, 1.26, 0.12, 0.12}, shape{geom: "diamond", fill: solid(p.accent)})
	c.text(rect{11.0, 0.62, 1.58, 0.45}, textBody{anchor: "ctr", paras: []para{{align: "r", runs: []run{
		{text: "— " + pad2(s.num) + " —", size: 10.5, spc: 2, color: p.number, font: t.bodyFont}}}}})

	right := 12.58
	const pw = 3.5
	photoX := right - goldOffset - pw
	if s.photo != nil {
		right = sideText(contentBody(0), photoX).right()
	}
	y := photoLead(c, s, 0.75, right-0.75, run{size: 14.5, italic: true, color: p.muted, font: t.headFont})
	body := contentBody(y)
	if s.photo != nil {
		t.goldFramed(c, rect{photoX, body.Y, pw, body.H - goldOffset}, s.photo, nil)
		body = sideText(body, photoX)
	}
	t.photoFoot(c, s, 0.75, right, p.line, p.muted)
	return body
}
