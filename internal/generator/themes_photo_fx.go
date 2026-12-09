package generator

// themes_photo_fx.go — rasm effektlari va kadrlash bilan ajralib turadigan
// rasmli dizaynlar: Duet (ikki rangli duoton), Shisha (xira fon ustida
// muzli shisha panellar) va Kino (2.39:1 keng kadr, subtitr). Effektlar —
// photofx.go da.

// ===========================================================================
// 24. DUET — oq fon, ultramarin va pushti, rasmlar duotonda
// ===========================================================================

var duetTheme = &theme{
	ThemeInfo: ThemeInfo{
		ID: ThemeDuet, Name: "Duet", Emoji: "🎭", Photos: true,
		Description: "ikki rangli duoton",
	},
	pal: palette{
		bg: "FFFFFF", surface: "F5F4FC", surface2: "EAE9F7",
		primary: "1E1A78", secondary: "FF4D9D", accent: "FF4D9D",
		text: "15133F", muted: "55547A", line: "E1E0F0", number: "1E1A78",
		series:   []string{"1E1A78", "C2185B", "3B36C4", "8E1E5B"},
		onSeries: "FFFFFF", panel: solid("1E1A78"), onPanel: "FFFFFF", shadow: "1E1A78",
		ink:   "1E1A78",
		tints: []string{"ECEBFA", "FFE4F0", "E7E6FB", "F9E3EE"},
	},
	headFont: "Arial Black", bodyFont: "Segoe UI",
	cards:      cardStyle{tint: true},
	bulletChar: "■",
	signature:  []string{LayoutStatement, LayoutHub},
	transition: fadeTransition,
	photos:     true,
	photoStyle: "high-contrast photograph, plain uncluttered background, bold clear silhouette",
	photoShape: PhotoPortrait,
	coverShape: PhotoPortrait,
	fx:         &photoFX{duotone: [2]string{"1E1A78", "FF4D9D"}},
	cover:      duetCover,
	closing:    duetClosing,
	chrome:     duetChrome,
}

// duetHalftone — rasm bo'lmaganda pushti fondagi ultramarin "rastr"
// nuqtalari (o'ngga qarab kichrayadi).
func duetHalftone(t *theme, c *canvas, r rect) {
	c.add(r, shape{fill: solid(t.pal.secondary)})
	const step = 0.62
	cols, rows := int(r.W/step), int(r.H/step)
	for j := range rows {
		for i := range cols {
			rad := step * 0.42 * (1 - float64(i)/float64(cols))
			if rad < 0.03 {
				continue
			}
			cx := r.X + step/2 + float64(i)*step + (r.W-float64(cols)*step)/2
			cy := r.Y + step/2 + float64(j)*step + (r.H-float64(rows)*step)/2
			c.add(rect{cx - rad, cy - rad, 2 * rad, 2 * rad}, shape{geom: "ellipse", fill: solid(t.pal.primary)})
		}
	}
}

// duetPhoto rasmni yoki (rasm bo'lmasa) rastr nuqtalarni chizadi.
func (t *theme) duetPhoto(c *canvas, r rect, p *Picture) {
	if p != nil {
		c.pic(r, p, picFrame{})
		return
	}
	duetHalftone(t, c, r)
}

func duetCover(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.bg)
	c.add(rect{0, 0, 7.33, slideH}, shape{fill: solid(p.primary)})
	t.duetPhoto(c, rect{7.33, 0, slideW - 7.33, slideH}, d.CoverImage)
	c.add(rect{6.73, 5.75, 1.2, 1.2}, shape{fill: solid(p.secondary), text: &textBody{
		anchor: "ctr", inset: [4]float64{0.02, 0.02, 0.02, 0.02},
		paras: []para{{align: "ctr", runs: []run{{text: d.Year, size: 17, color: p.primary, font: t.headFont}}}}}})

	x, w := 0.85, 5.75
	c.text(rect{x, 0.6, w, 0.75}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.University, size: 11.5, bold: true, caps: true, spc: 1.2, color: "C9C7F0", font: t.bodyFont}}}}})
	c.text(rect{x, 1.65, w, 0.45}, textBody{paras: []para{{runs: []run{
		{text: d.WorkType, size: 13, bold: true, caps: true, spc: 4, color: p.secondary, font: t.bodyFont}}}}})
	c.text(rect{x, 2.2, w, 3.0}, t.titleBlock(d, 34, "FFFFFF", 16, "C9C7F0", 0, "l"))
	c.add(rect{x + 0.05, 5.35, 1.0, 0.1}, shape{fill: solid(p.secondary)})
	c.text(rect{x, 5.6, 5.6, 1.0}, textBody{anchor: "ctr", fit: true, paras: t.people(d, 14, p.secondary, "FFFFFF", 0, "l")})
}

func duetClosing(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.bg = solid(p.secondary)
	t.duetPhoto(c, rect{0, 0, 6.0, slideH}, d.CoverImage)
	c.add(rect{6.0, 0, 0.14, slideH}, shape{fill: solid(p.primary)})

	x, w := 6.9, 5.7
	c.text(rect{x, 1.45, w, 2.0}, textBody{anchor: "b", fit: true, paras: []para{{runs: []run{
		{text: d.labels().Thanks, size: 40, color: p.primary, font: t.headFont}}}}})
	c.add(rect{x + 0.05, 3.62, 1.0, 0.1}, shape{fill: solid(p.primary)})
	c.text(rect{x, 3.9, w, 1.25}, textBody{fit: true, paras: []para{{runs: []run{t.tx(d.Topic, 18, p.text)}}}})
	if d.StudentName != "" {
		c.text(rect{x, 5.35, w, 0.55}, textBody{anchor: "ctr", paras: []para{{runs: []run{
			{text: d.labels().Student + ": ", size: 15, bold: true, color: p.primary, font: t.bodyFont},
			t.tx(d.StudentName, 15, p.text)}}}})
	}
}

func duetChrome(t *theme, c *canvas, s slideInfo) rect {
	p := t.pal
	c.bg = solid(p.bg)
	right := 12.58
	const px = 9.1
	if s.photo != nil {
		t.duetPhoto(c, rect{px, 0, slideW - px, slideH}, s.photo)
		c.add(rect{px - 0.15, 0.9, 0.15, 1.5}, shape{fill: solid(p.secondary)})
		right = px - 0.55
	}
	titleW := right - 0.75
	if s.photo == nil {
		titleW -= 0.9
		c.add(rect{11.98, 0.5, 0.6, 0.6}, shape{fill: solid(p.secondary), text: &textBody{
			anchor: "ctr", inset: [4]float64{0.01, 0.01, 0.01, 0.01},
			paras: []para{{align: "ctr", runs: []run{{text: pad2(s.num), size: 13, color: p.primary, font: t.headFont}}}}}})
	}
	photoTitle(c, 0.75, titleW, t.hd(s.title, 26, p.primary))
	c.add(rect{0.8, 1.3, 0.35, 0.1}, shape{fill: solid(p.secondary)})
	c.add(rect{1.2, 1.3, 0.35, 0.1}, shape{fill: solid(p.primary)})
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
// 25. SHISHA — to'q ko'k, xira fon-rasm ustida muzli shisha panellar
// ===========================================================================

var glassTheme = &theme{
	ThemeInfo: ThemeInfo{
		ID: ThemeGlass, Name: "Shisha", Emoji: "💠", Photos: true,
		Description: "muzli shisha panellar",
	},
	pal: palette{
		bg: "0F1A36", surface: "22305C", surface2: "2A3A6B",
		primary: "7FE3CF", secondary: "A9C1FF", accent: "7FE3CF",
		text: "EEF3FF", muted: "AEB9D6", line: "3A4C80", number: "7FE3CF",
		series:   []string{"7FE3CF", "A9C1FF", "F5B8D8", "FFD98E"},
		onSeries: "0F1A36", panel: solidA("A9C1FF", 18), onPanel: "FFFFFF", shadow: "000000",
	},
	headFont: "Trebuchet MS", bodyFont: "Segoe UI", headBold: true,
	cards:      cardStyle{radius: 0.18, border: true, fillAlpha: 70},
	bulletChar: "●",
	dark:       true,
	signature:  []string{LayoutHub, LayoutCycle},
	transition: fadeTransition,
	photos:     true,
	photoStyle: "luminous photograph, soft bokeh, cool evening light",
	photoShape: PhotoPortrait,
	coverShape: PhotoPortrait,
	fx:         &photoFX{backdrop: "0F1A36", dim: 0.5},
	cover:      glassCover,
	closing:    glassClosing,
	chrome:     glassChrome,
}

// glassBack slayd fonini chizadi: rasmning xira nusxasi (bo'lsa) yoki
// gradient ustidagi yorug' sharlar.
func glassBack(t *theme, c *canvas, back *Picture) {
	c.darkMap = true
	c.bg = linear(135, "0F1A36", "1B2B57")
	if back != nil {
		c.pic(fullSlide, back, picFrame{})
		c.add(fullSlide, shape{fill: solidA("0F1A36", 30)})
		return
	}
	glowDot(c, 11.6, 1.2, 2.6, t.pal.primary, 22)
	glowDot(c, 1.4, 6.6, 2.4, t.pal.secondary, 20)
}

// glassPanel — muzli shisha panel (yarim shaffof, ingichka och chegara).
func glassPanel(c *canvas, r rect, radius float64, alpha int) {
	c.add(r, shape{geom: "roundRect", adj: roundAdj(r, radius), fill: solidA("FFFFFF", alpha),
		line:   &stroke{color: "FFFFFF", width: 1, alpha: 28},
		shadow: &shadow{blur: 24, dist: 6, dir: 90, color: "000000", alpha: 25}})
}

// glassCard — shisha kartochka ichidagi o'tkir rasm (rasm bo'lmasa
// gradient va yil).
func (t *theme) glassCard(c *canvas, r rect, p *Picture, year string) {
	f := picFrame{radius: 0.25, line: &stroke{color: "FFFFFF", width: 1.25, alpha: 45},
		shadow: &shadow{blur: 26, dist: 8, dir: 90, color: "000000", alpha: 35}}
	if p != nil {
		c.pic(r, p, f)
		return
	}
	c.add(r, shape{geom: "roundRect", adj: roundAdj(r, 0.25), fill: linear(135, "7FE3CF", "A9C1FF", "F5B8D8"), line: f.line, shadow: f.shadow})
	if year != "" {
		c.text(rect{r.X + 0.3, r.bottom() - 1.4, r.W - 0.6, 1.0}, line1(year, 40, "0F1A36", t.headFont, "l"))
	}
}

func glassCover(t *theme, c *canvas, d *Deck) {
	p := t.pal
	glassBack(t, c, d.backdrops[d.CoverImage])
	glassPanel(c, rect{0.7, 0.9, 6.6, 5.75}, 0.3, 10)
	t.glassCard(c, rect{7.75, 0.85, 4.95, 5.8}, d.CoverImage, d.Year)
	if d.CoverImage != nil {
		c.text(rect{7.75, 6.8, 4.95, 0.4}, line1(d.Year, 12, p.muted, t.bodyFont, "r"))
	}

	x, w := 1.1, 5.8
	c.text(rect{x, 1.15, w, 0.6}, textBody{anchor: "ctr", fit: true, paras: []para{{runs: []run{
		{text: d.University, size: 11, bold: true, caps: true, spc: 1.2, color: "CFDBF7", font: t.bodyFont}}}}})
	t.chip(c, x, 1.9, d.WorkType, p.primary, p.bg)
	c.text(rect{x, 2.55, w, 2.55}, t.titleBlock(d, 34, "FFFFFF", 15, "D7E0F5", 0, "l"))
	c.add(rect{x + 0.05, 5.2, 1.0, 0.06}, shape{geom: "roundRect", adj: []int{50000}, fill: solid(p.primary)})
	c.text(rect{x, 5.35, w, 1.05}, textBody{anchor: "ctr", fit: true, paras: t.people(d, 13.5, p.primary, "FFFFFF", 0, "l")})
}

func glassClosing(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.darkMap = true
	c.bg = linear(135, "0F1A36", "1B2B57")
	if coverPhoto(c, fullSlide, d.CoverImage) {
		c.add(fullSlide, shape{fill: solidA("0F1A36", 72)})
	} else {
		glassBack(t, c, nil)
	}
	glassPanel(c, rect{2.2, 1.25, 8.93, 5.0}, 0.35, 10)
	t.thanksBlock(c, d, "FFFFFF", "D7E0F5", p.primary, "FFFFFF", solid(p.primary))
}

func glassChrome(t *theme, c *canvas, s slideInfo) rect {
	p := t.pal
	glassBack(t, c, s.backdrop)
	photoTitle(c, 0.75, 10.4, t.hd(s.title, 28, "FFFFFF"))
	c.add(rect{0.8, 1.3, 0.8, 0.06}, shape{geom: "roundRect", adj: []int{50000}, fill: solid(p.primary)})
	pill := rect{11.4, 0.6, 1.18, 0.44}
	glassPanel(c, pill, 0.22, 12)
	c.text(pill, textBody{anchor: "ctr", inset: [4]float64{0.02, 0.01, 0.02, 0.01},
		paras: []para{{align: "ctr", runs: []run{{text: pageLabel(s), size: 10.5, bold: true, color: "FFFFFF", font: t.bodyFont}}}}})

	right := 12.58
	const cw = 3.85
	if s.photo != nil {
		right = sideText(contentBody(0), right-cw).right()
	}
	y := photoLead(c, s, 0.75, right-0.75, t.tx("", 14.5, p.muted))
	body := contentBody(y)
	if s.photo != nil {
		card := rect{12.58 - cw, body.Y, cw, body.H}
		t.glassCard(c, card, s.photo, "")
		body = sideText(body, card.X)
	}
	t.photoFoot(c, s, 0.75, right, p.line, p.muted)
	return body
}

// ===========================================================================
// 26. KINO — qora fon, 2.39:1 keng kadr, subtitr kabi sarlavha, titrlar
// ===========================================================================

var cinemaTheme = &theme{
	ThemeInfo: ThemeInfo{
		ID: ThemeCinema, Name: "Kino", Emoji: "🎬", Photos: true,
		Description: "keng kadr, kino uslubi",
	},
	pal: palette{
		bg: "0B0B0C", surface: "17171A", surface2: "1F1F23",
		primary: "B8BCC2", secondary: "E63946", accent: "E63946",
		text: "F2F2F2", muted: "9A9EA5", line: "2C2C31", number: "E63946",
		series:   []string{"E63946", "B8BCC2", "F4A261", "8D99AE"},
		onSeries: "0B0B0C", panel: solid("1F1F23"), onPanel: "FFFFFF", shadow: "000000",
	},
	headFont: "Calibri Light", bodyFont: "Calibri",
	cards:      cardStyle{border: true, borderW: 0.75},
	bulletChar: "▸",
	dark:       true,
	signature:  []string{LayoutTimeline, LayoutStatement},
	transition: fadeTransition,
	photos:     true,
	photoStyle: "cinematic widescreen film still, cool desaturated colour grade, subtle film grain",
	photoShape: PhotoPortrait,
	coverShape: PhotoLandscape,
	cover:      cinemaCover,
	closing:    cinemaClosing,
	chrome:     cinemaChrome,
}

// cinemaBar — keng kadrning (letterbox) qora chiziqlari balandligi:
// 13.333 / 2.39 = 5.58 — kadr, qolgani yuqori va pastki chiziqlar.
const cinemaBar = 0.96

// cinemaCaps — sarlavha uchun keng oraliqli bosh harflar.
func (t *theme) cinemaCaps(text string, size float64, color string, spc float64) run {
	return run{text: text, size: size, caps: true, spc: spc, color: color, font: t.headFont}
}

// cinemaCountdown — rasm bo'lmaganda kadr ichidagi "ortga sanash" halqalari.
func cinemaCountdown(t *theme, c *canvas, cx, cy float64) {
	ring(c, cx, cy, 1.45, t.pal.primary, 1.25, 30, "")
	ring(c, cx, cy, 1.1, t.pal.primary, 0.75, 20, "")
	c.add(rect{cx - 1.9, cy, 3.8, 0.012}, shape{fill: solidA(t.pal.primary, 25)})
	c.add(rect{cx, cy - 1.9, 0.012, 3.8}, shape{fill: solidA(t.pal.primary, 25)})
	c.add(rect{cx - 0.07, cy - 0.07, 0.14, 0.14}, shape{geom: "ellipse", fill: solid(t.pal.secondary)})
}

// cinemaCredits — titrlar qatori: ish turi, talaba, o'qituvchi, yil.
func (t *theme) cinemaCredits(d *Deck) []run {
	sep := run{text: "   ·   ", size: 10.5, color: t.pal.muted, font: t.bodyFont}
	out := []run{{text: d.WorkType, size: 10.5, bold: true, caps: true, spc: 2, color: t.pal.secondary, font: t.bodyFont}}
	add := func(label, value string) {
		if value == "" {
			return
		}
		out = append(out, sep,
			run{text: label + " ", size: 10.5, caps: true, spc: 1, color: t.pal.muted, font: t.bodyFont},
			run{text: value, size: 10.5, bold: true, color: "FFFFFF", font: t.bodyFont})
	}
	add(d.labels().Student+":", d.StudentName)
	add(d.labels().Teacher+":", d.TeacherName)
	if d.Year != "" {
		out = append(out, sep, run{text: d.Year, size: 10.5, color: t.pal.muted, font: t.bodyFont})
	}
	return out
}

func cinemaCover(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.darkMap = true
	c.bg = solid(p.bg)
	frame := rect{0, cinemaBar, slideW, slideH - 2*cinemaBar}
	if coverPhoto(c, frame, d.CoverImage) {
		c.add(frame, shape{fill: solidA("000000", 12)})
		fadeOverlay(c, rect{0, frame.Y + frame.H*0.35, slideW, frame.H * 0.65}, "000000", 0, 82, true)
	} else {
		c.add(frame, shape{fill: linear(90, "1C1D22", "0B0B0C")})
		cinemaCountdown(t, c, slideW/2, 2.75)
	}
	c.text(rect{1.0, 0.22, 11.33, 0.52}, textBody{anchor: "ctr", fit: true, paras: []para{{align: "ctr", runs: []run{
		{text: d.University, size: 11, caps: true, spc: 3, color: p.primary, font: t.bodyFont}}}}})

	title := []para{{align: "ctr", lineSp: 0.95, runs: []run{t.cinemaCaps(d.Topic, 32, "FFFFFF", 2)}}}
	c.text(rect{1.0, 3.95, 11.33, 1.6}, textBody{anchor: "b", fit: true, minFit: 0.35, paras: title})
	c.add(rect{slideW/2 - 0.5, 5.66, 1.0, 0.035}, shape{fill: solid(p.secondary)})
	if d.Subtitle != "" {
		c.text(rect{1.5, 5.75, 10.33, 0.7}, textBody{anchor: "t", fit: true, minFit: 0.6, paras: []para{{align: "ctr", runs: []run{
			{text: d.Subtitle, size: 15, color: "D5D8DD", font: t.bodyFont}}}}})
	}
	c.text(rect{0.8, slideH - cinemaBar + 0.12, slideW - 1.6, 0.72}, textBody{anchor: "ctr", fit: true, minFit: 0.6,
		paras: []para{{align: "ctr", runs: t.cinemaCredits(d)}}})
}

func cinemaClosing(t *theme, c *canvas, d *Deck) {
	p := t.pal
	c.darkMap = true
	c.bg = solid(p.bg)
	if coverPhoto(c, fullSlide, d.CoverImage) {
		c.add(fullSlide, shape{fill: solidA("000000", 72)})
	}
	c.add(rect{0, 0, slideW, cinemaBar}, shape{fill: solid(p.bg)})
	c.add(rect{0, slideH - cinemaBar, slideW, cinemaBar}, shape{fill: solid(p.bg)})

	c.text(rect{1.0, 1.85, 11.33, 1.55}, textBody{anchor: "b", fit: true, paras: []para{{align: "ctr", runs: []run{
		t.cinemaCaps(d.labels().Thanks, 40, "FFFFFF", 5)}}}})
	c.add(rect{slideW/2 - 0.5, 3.6, 1.0, 0.04}, shape{fill: solid(p.secondary)})
	c.text(rect{1.6, 3.85, 10.13, 1.1}, textBody{fit: true, paras: []para{{align: "ctr", runs: []run{t.tx(d.Topic, 17, "D5D8DD")}}}})
	if d.StudentName != "" {
		c.text(rect{1.6, 5.1, 10.13, 0.5}, textBody{anchor: "ctr", paras: []para{{align: "ctr", runs: []run{
			{text: d.labels().Student + ": ", size: 15, caps: true, spc: 1, color: p.muted, font: t.bodyFont},
			{text: d.StudentName, size: 15, bold: true, color: "FFFFFF", font: t.bodyFont}}}}})
	}
	c.text(rect{1.0, slideH - cinemaBar + 0.2, 11.33, 0.5}, line1(d.Year, 11, p.muted, t.bodyFont, "ctr"))
}

// cinemaViewfinder — rasm ustidagi kamera ko'zgusi belgilari: burchaklar,
// "● REC" va taymkod.
func (t *theme) cinemaViewfinder(c *canvas, r rect, s slideInfo) {
	fadeOverlay(c, rect{r.X, 0, r.W, 1.2}, "000000", 50, 0, true)
	fadeOverlay(c, rect{r.X, slideH - 1.2, r.W, 1.2}, "000000", 0, 55, true)
	in := r.inset(0.32, 0.32)
	const arm, th = 0.45, 0.025
	white := solidA("FFFFFF", 85)
	for _, cn := range [][2]float64{{in.X, in.Y}, {in.right(), in.Y}, {in.X, in.bottom()}, {in.right(), in.bottom()}} {
		hx, vy := cn[0], cn[1]
		if cn[0] == in.right() {
			hx -= arm
		}
		if cn[1] == in.bottom() {
			vy -= arm
		}
		c.add(rect{hx, cn[1] - th/2, arm, th}, shape{fill: white})
		c.add(rect{cn[0] - th/2, vy, th, arm}, shape{fill: white})
	}
	c.add(rect{in.X + 0.2, in.Y + 0.24, 0.13, 0.13}, shape{geom: "ellipse", fill: solid(t.pal.secondary)})
	c.text(rect{in.X + 0.38, in.Y + 0.14, 1.0, 0.32}, textBody{anchor: "ctr", inset: [4]float64{0.02, 0, 0.02, 0}, paras: []para{{runs: []run{
		{text: "REC", size: 10, bold: true, spc: 1, color: "FFFFFF", font: t.bodyFont}}}}})
	c.text(rect{in.X + 0.2, in.bottom() - 0.48, in.W - 0.4, 0.32}, textBody{anchor: "ctr", inset: [4]float64{0.02, 0, 0.02, 0}, paras: []para{{align: "r", runs: []run{
		{text: "00:" + pad2(s.num) + ":" + pad2(s.total) + ":00", size: 10, spc: 1, color: "FFFFFF", font: t.bodyFont}}}}})
}

func cinemaChrome(t *theme, c *canvas, s slideInfo) rect {
	p := t.pal
	c.darkMap = true
	c.bg = solid(p.bg)
	right := 12.58
	const px = 9.05
	if s.photo != nil {
		ph := rect{px, 0, slideW - px, slideH}
		c.pic(ph, s.photo, picFrame{})
		t.cinemaViewfinder(c, ph, s)
		right = px - 0.45
	}
	titleW := right - 0.75
	if s.photo == nil {
		titleW -= 1.6
		c.text(rect{11.0, 0.62, 1.58, 0.45}, textBody{anchor: "ctr", paras: []para{{align: "r", runs: []run{
			{text: pageLabel(s), size: 11, spc: 2, color: p.primary, font: t.bodyFont}}}}})
	}
	photoTitle(c, 0.75, titleW, t.cinemaCaps(s.title, 24, "FFFFFF", 1.5))
	c.add(rect{0.8, 1.3, 0.8, 0.035}, shape{fill: solid(p.secondary)})
	y := photoLead(c, s, 0.75, right-0.75, t.tx("", 14.5, p.muted))

	c.add(rect{0.75, 6.98, right - 0.75, 0.01}, shape{fill: solid(p.line)})
	if s.photo == nil {
		t.footer(c, s, 0.75, right, p.muted)
	} else {
		c.text(rect{0.75, 7.02, right - 2.45, 0.32}, line1(s.topic, 10, p.muted, t.bodyFont, "l"))
		c.text(rect{right - 1.6, 7.02, 1.6, 0.32}, textBody{anchor: "ctr", paras: []para{{align: "r", runs: []run{
			{text: pageLabel(s), size: 10, spc: 1, color: p.primary, font: t.bodyFont}}}}})
	}
	return rect{0.75, y, right - 0.75, 6.8 - y}
}
