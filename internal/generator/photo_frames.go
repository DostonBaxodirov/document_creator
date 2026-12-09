package generator

// photo_frames.go — rasmli dizaynlar uchun umumiy rasm ramkalari va
// geometriya: polaroid (burilgan, skotch bilan), tilimlarga bo'lingan rasm,
// rasmlar mozaikasi, qiya kesilgan rasm, ravoq va sakkiz qirrali yulduz.
//
// Faqat barcha ko'ruvchilarda (PowerPoint, Keynote, iPhone va macOS Quick
// Look) bir xil chiqadigan vositalar ishlatiladi: to'rtburchak, roundRect va
// ellips shakllari, burilish (rot) va rasmning aniq qirqimi (srcRect).
// Murakkab shakllar (round2SameRect, custGeom) Quick Look'da ko'rinmaydi —
// ravoq slayd chetidan chiqib ketgan roundRect bilan, qiya qirra esa fon
// rangidagi burilgan to'rtburchak (niqob) bilan chiziladi.

import "math"

// rotAbout r maydonni (cx, cy) nuqta atrofida deg gradusga (soat mili
// bo'yicha) burilgandagi yangi joyini qaytaradi. Maydon o'z markazi atrofida
// ham shuncha burib chizilsa (rot: deg), bir nechta shakl yaxlit bo'lib
// buriladi — polaroid ramkasi va uning ichidagi rasm kabi.
func rotAbout(r rect, cx, cy, deg float64) rect {
	a := deg * math.Pi / 180
	mx, my := r.X+r.W/2-cx, r.Y+r.H/2-cy
	nx := mx*math.Cos(a) - my*math.Sin(a)
	ny := mx*math.Sin(a) + my*math.Cos(a)
	return rect{cx + nx - r.W/2, cy + ny - r.H/2, r.W, r.H}
}

// boundsOf maydonlarni o'rab turgan eng kichik to'rtburchak.
func boundsOf(rs []rect) rect {
	if len(rs) == 0 {
		return rect{}
	}
	x0, y0, x1, y1 := rs[0].X, rs[0].Y, rs[0].right(), rs[0].bottom()
	for _, r := range rs[1:] {
		x0, y0 = min(x0, r.X), min(y0, r.Y)
		x1, y1 = max(x1, r.right()), max(y1, r.bottom())
	}
	return rect{x0, y0, x1 - x0, y1 - y0}
}

// sliceCrops bitta rasmni bir nechta maydonga (tilimlarga) bo'lib chizish
// uchun har bir maydonning srcRect qiymatlarini qaytaradi: rasm barcha
// maydonlarni o'rab turgan to'rtburchakka "cover" usulida joylangandek,
// har bir maydonda o'sha to'rtburchakning aynan tegishli qismi ko'rinadi.
func sliceCrops(imgW, imgH int, parts []rect) []*[4]int {
	box := boundsOf(parts)
	out := make([]*[4]int, len(parts))
	if box.W <= 0 || box.H <= 0 {
		for i := range out {
			out[i] = &[4]int{}
		}
		return out
	}
	l, t, r, b := coverCrop(imgW, imgH, box)
	visW, visH := float64(100000-l-r), float64(100000-t-b)
	at := func(base int, frac, vis float64) int { return base + int(math.Round(frac*vis)) }
	for i, p := range parts {
		x0 := at(l, (p.X-box.X)/box.W, visW)
		x1 := at(l, (p.right()-box.X)/box.W, visW)
		y0 := at(t, (p.Y-box.Y)/box.H, visH)
		y1 := at(t, (p.bottom()-box.Y)/box.H, visH)
		out[i] = &[4]int{x0, y0, 100000 - x1, 100000 - y1}
	}
	return out
}

// slicedPhoto bitta rasmni parts maydonlariga bo'lib chizadi (sliceCrops).
func slicedPhoto(c *canvas, p *Picture, parts []rect, f picFrame) {
	if p == nil {
		return
	}
	for i, crop := range sliceCrops(p.W, p.H, parts) {
		f.crop = crop
		c.pic(parts[i], p, f)
	}
}

// staggered — r maydonda n ta vertikal tilim: oraliq gap, har biri offs[i]
// ga pastga siljigan (tilimlar r ichida qoladi — balandligi eng katta
// siljishga qisqaradi).
func staggered(r rect, offs []float64, gap float64) []rect {
	top := 0.0
	for _, o := range offs {
		top = max(top, o)
	}
	cols := r.cols(len(offs), gap)
	for i := range cols {
		cols[i].Y += offs[i]
		cols[i].H -= top
	}
	return cols
}

// mosaicCells r maydonni n ta (1–5) rasm katagiga bo'ladi; birinchi katak
// eng katta (titul rasmi uchun).
func mosaicCells(r rect, n int, gap float64) []rect {
	if n <= 1 {
		return []rect{r}
	}
	top, bottom := r.splitY(math.Round(r.H*0.58*100)/100, gap)
	switch n {
	case 2:
		return []rect{top, bottom}
	case 3:
		return append([]rect{top}, bottom.cols(2, gap)...)
	case 4:
		return append([]rect{top}, bottom.cols(3, gap)...)
	}
	big, side := top.splitX(math.Round(top.W*0.62*100)/100, gap)
	out := append([]rect{big}, side.rows(2, gap)...)
	return append(out, bottom.cols(2, gap)...)
}

// deckPhotos titul rasmi va mazmunli slaydlarda ko'rinadigan rasmlardan
// ko'pi bilan n tasini (takrorlarsiz) qaytaradi — kollaj uchun.
func deckPhotos(t *theme, d *Deck, n int) []*Picture {
	var out []*Picture
	seen := map[*Picture]bool{}
	add := func(p *Picture) {
		if p != nil && !seen[p] && len(out) < n {
			seen[p] = true
			out = append(out, p)
		}
	}
	add(d.CoverImage)
	for _, s := range d.Slides {
		if s.Image != nil && t.takesPhoto(normalizeSlide(s)) {
			add(s.Image)
		}
	}
	return out
}

// slantMask qiya chiziqning (yuqorida xTop, pastda xBottom) bir tomonini
// (left — chap tomonini) fon rangidagi burilgan to'rtburchak bilan yopadi —
// ostidagi rasm yoki panelning qirrasi qiya bo'lib ko'rinadi.
func slantMask(c *canvas, xTop, xBottom float64, left bool, color string) {
	slantBand(c, xTop, xBottom, 6, left, solid(color))
}

// slantStripe qiya chiziq bo'ylab w kenglikdagi tasma chizadi.
func slantStripe(c *canvas, xTop, xBottom, w float64, fill paint) {
	slantBand(c, xTop+w/2, xBottom+w/2, w, true, fill)
}

// slantBand qiya chiziqning bir tomonida unga yopishgan w kenglikdagi
// burilgan to'rtburchak chizadi (slayd balandligidan uzunroq — uchlari
// slayd tashqarisida qoladi).
func slantBand(c *canvas, xTop, xBottom, w float64, left bool, fill paint) {
	deg := math.Atan2(xTop-xBottom, slideH) * 180 / math.Pi
	a := deg * math.Pi / 180
	mx, my := (xTop+xBottom)/2, slideH/2
	side := 1.0 // to'rtburchak chiziqning o'ng tomonida
	if left {
		side = -1
	}
	cx := mx + side*w/2*math.Cos(a)
	cy := my + side*w/2*math.Sin(a)
	h := slideH/math.Cos(a) + 2*w + 1
	c.add(rect{cx - w/2, cy - h/2, w, h}, shape{fill: fill, rot: deg})
}

// archPhoto rasmni ravoq shaklida chizadi: tepasi yarim doira, pasti esa
// slaydning pastki chetigacha (roundRect slayd tashqarisiga chiqib ketadi —
// pastki yumaloqligi ko'rinmaydi). r.H e'tiborga olinmaydi: ravoq r.Y dan
// slayd pastigacha. p nil bo'lsa fill bilan bo'yalgan ravoq chiziladi.
func archPhoto(c *canvas, r rect, p *Picture, fill paint) rect {
	a := rect{r.X, r.Y, r.W, slideH - r.Y + r.W/2}
	if p != nil {
		c.pic(a, p, picFrame{radius: r.W / 2})
	} else {
		c.add(a, shape{geom: "roundRect", adj: []int{50000}, fill: fill})
	}
	return a
}

// archShape — archPhoto bilan bir xil shakldagi (d ga kengaytirilgan) ravoq:
// ramka yoki kontur uchun.
func archShape(c *canvas, r rect, d float64, s shape) {
	a := rect{r.X - d, r.Y - d, r.W + 2*d, slideH - r.Y + d + r.W/2 + d}
	s.geom, s.adj = "roundRect", []int{50000}
	c.add(a, s)
}

// khatam — sakkiz qirrali yulduz (sharq naqshi): ustma-ust tushgan ikki
// kvadrat, ikkinchisi 45° burilgan.
func khatam(c *canvas, cx, cy, r float64, s shape) {
	side := r * math.Sqrt2
	sq := rect{cx - side/2, cy - side/2, side, side}
	c.add(sq, s)
	s.rot = 45
	c.add(sq, s)
}

// polaroid oq ramkali, deg gradusga burilgan fotosurat chizadi: rasm
// ramkaning yuqori qismida (kvadrat oyna), pastida — izoh (caption, bo'sh
// bo'lishi mumkin). tape — ramkaning ikki yuqori burchagida skotch. Rasm
// bo'lmasa oynaga fallback chiziladi (nil bo'lsa — och kulrang).
func polaroid(c *canvas, frame rect, deg float64, p *Picture, caption *run, tape bool, fallback func(c *canvas, win rect, deg float64)) {
	cx, cy := frame.X+frame.W/2, frame.Y+frame.H/2
	c.add(frame, shape{fill: solid("FFFFFF"), rot: deg,
		shadow: &shadow{blur: 14, dist: 4, dir: 100, color: "3B2A18", alpha: 30}})
	m := math.Round(frame.W*0.06*100) / 100
	win := rect{frame.X + m, frame.Y + m, frame.W - 2*m, frame.W - 2*m}
	if win.bottom() > frame.bottom()-m {
		win.H = frame.bottom() - m - win.Y
	}
	at := rotAbout(win, cx, cy, deg)
	switch {
	case p != nil:
		c.pic(at, p, picFrame{rot: deg})
	case fallback != nil:
		fallback(c, at, deg)
	default:
		c.add(at, shape{fill: solid("ECE7DD"), rot: deg})
	}
	if caption != nil && frame.bottom()-win.bottom() > 0.3 {
		capR := rect{win.X, win.bottom(), win.W, frame.bottom() - win.bottom()}
		c.add(rotAbout(capR, cx, cy, deg), shape{rot: deg, text: &textBody{anchor: "ctr", fit: true, minFit: 0.6,
			inset: [4]float64{0.05, 0.02, 0.05, 0.02}, paras: []para{{align: "ctr", runs: []run{*caption}}}}})
	}
	if tape {
		const tw, th = 1.15, 0.36
		for i, x := range []float64{frame.X - 0.12, frame.right() - tw + 0.12} {
			tr := rect{x, frame.Y - th/2, tw, th}
			rot := deg - 38
			if i == 1 {
				rot = deg + 38
			}
			c.add(rotAbout(tr, cx, cy, deg), shape{fill: solidA("F4E6BE", 78), rot: rot,
				line: &stroke{color: "D9C79A", width: 0.5, alpha: 60}})
		}
	}
}
