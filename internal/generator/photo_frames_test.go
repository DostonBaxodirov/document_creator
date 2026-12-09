package generator

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// photoSideThemes — mazmunli slaydda rasm yon tomonda turadigan rasmli
// dizaynlar (tepadagi bannerli Panorama'dan tashqari).
func photoSideThemes() []*theme {
	var out []*theme
	for _, t := range themes {
		if t.photos && !t.photoBanner {
			out = append(out, t)
		}
	}
	return out
}

var picXfrmRe = regexp.MustCompile(`<p:pic>.*?<a:xfrm(?: rot="(-?\d+)")?><a:off x="(-?\d+)" y="(-?\d+)"/><a:ext cx="(\d+)" cy="(\d+)"/>`)

// slidePics kanvasdagi rasmlar joylashuvi (dyuym) va burilishi (gradus).
func slidePics(c *canvas) (out []rect, rots []float64) {
	in := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v / emuPerInch }
	for _, m := range picXfrmRe.FindAllStringSubmatch(c.b.String(), -1) {
		rot, _ := strconv.ParseFloat(m[1], 64)
		out = append(out, rect{in(m[2]), in(m[3]), in(m[4]), in(m[5])})
		rots = append(rots, rot/60000)
	}
	return out, rots
}

// rotatedBounds burilgan maydonni o'rab turgan to'rtburchak.
func rotatedBounds(r rect, deg float64) rect {
	a := math.Abs(deg) * math.Pi / 180
	w := r.W*math.Cos(a) + r.H*math.Sin(a)
	h := r.W*math.Sin(a) + r.H*math.Cos(a)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	return rect{cx - w/2, cy - h/2, w, h}
}

func overlaps(a, b rect) bool {
	const eps = 0.01
	return a.X < b.right()-eps && b.X < a.right()-eps && a.Y < b.bottom()-eps && b.Y < a.bottom()-eps
}

// TestSideTextWidth — yon rasmli slaydda matn uchun yetarli kenglik qoladi
// (photoFits shu kenglikka mo'ljallangan) va mazmun maydonining balandligi
// rasmsiz slayddagidek; rasm matn maydoni bilan ustma-ust tushmaydi.
func TestSideTextWidth(t *testing.T) {
	photo := SamplePicture(64, 96, "336699", "99CCFF")
	for _, th := range photoSideThemes() {
		for _, lead := range []string{"", "Qisqa kirish matni"} {
			s := slideInfo{title: "Sarlavha", lead: lead, num: 3, total: 12, topic: "Mavzu", university: "Universitet"}
			plain := th.chrome(th, newCanvas(paint{}), s)
			s.photo = photo
			c := newCanvas(paint{})
			body := th.chrome(th, c, s)
			if body.W < 7.3 {
				t.Errorf("%s: rasmli slaydda matn kengligi %.2f < 7.3", th.ID, body.W)
			}
			// Rasm chapda bo'lsa (Shom) matn o'ngga suriladi — x o'zgaradi.
			if math.Abs(body.Y-plain.Y) > 0.01 || math.Abs(body.H-plain.H) > 0.01 {
				t.Errorf("%s: mazmun maydoni rasm bilan o'zgardi: %+v / %+v", th.ID, body, plain)
			}
			if body.right() > slideW-0.3 || body.bottom() > 6.9 {
				t.Errorf("%s: mazmun maydoni slayddan chiqib ketdi: %+v", th.ID, body)
			}
			pics, rots := slidePics(c)
			if len(pics) == 0 {
				t.Errorf("%s: rasm chizilmadi", th.ID)
			}
			for i, r := range pics {
				if r == fullSlide {
					continue // xira fon (Shisha)
				}
				if b := rotatedBounds(r, rots[i]); overlaps(b, body) {
					t.Errorf("%s: rasm %+v matn maydoni %+v bilan ustma-ust", th.ID, b, body)
				}
			}
		}
	}
}

// TestThemeFontsMeasured — dizaynlarda faqat kengligi o'lchangan shriftlar
// ishlatiladi (aks holda matn sig'dirish hisobi noto'g'ri chiqadi).
func TestThemeFontsMeasured(t *testing.T) {
	g := newTestPPTX(t)
	fontRe := regexp.MustCompile(`<a:latin typeface="([^"]+)"`)
	for _, info := range Themes() {
		th := themeByID(info.ID)
		for _, f := range []string{th.headFont, th.bodyFont} {
			if _, ok := fontWidths[f]; !ok {
				t.Errorf("%s: %s shrifti fontWidths da yo'q", info.ID, f)
			}
		}
		if !th.photos || th.ID == ThemeJournal || th.ID == ThemeNature || th.ID == ThemeOcean || th.ID == ThemeSunset || th.ID == ThemePanorama {
			continue
		}
		files := buildAndRead(t, g, SampleDeck(info.ID))
		for name, data := range files {
			if !strings.HasPrefix(name, "ppt/slides/slide") || !strings.HasSuffix(name, ".xml") {
				continue
			}
			for _, m := range fontRe.FindAllStringSubmatch(string(data), -1) {
				if _, ok := fontWidths[m[1]]; !ok {
					t.Errorf("%s %s: %s shrifti o'lchanmagan", info.ID, name, m[1])
				}
			}
		}
	}
}

func TestRotAbout(t *testing.T) {
	r := rotAbout(rect{2, 0, 2, 2}, 0, 0, 90) // markaz (3, 1) -> (-1, 3)
	if math.Abs(r.X+2) > 1e-9 || math.Abs(r.Y-2) > 1e-9 || r.W != 2 || r.H != 2 {
		t.Errorf("rotAbout: %+v", r)
	}
	if r := rotAbout(rect{1, 1, 2, 2}, 2, 2, 37); math.Abs(r.X-1) > 1e-9 || math.Abs(r.Y-1) > 1e-9 {
		t.Errorf("o'z markazi atrofida burilish joyni o'zgartirmasligi kerak: %+v", r)
	}
}

func TestSliceCrops(t *testing.T) {
	// Kvadrat rasm, gorizontal (2:1) maydon: rasm tepa-pastdan qirqiladi,
	// uch tilim yonma-yon — chegaralari bir-biriga ulanadi.
	parts := rect{0, 0, 6, 3}.cols(3, 0)
	crops := sliceCrops(1000, 1000, parts)
	if crops[0][0] != 0 || crops[2][2] != 0 {
		t.Errorf("chetki tilimlar rasm chetidan boshlanishi kerak: %v %v", *crops[0], *crops[2])
	}
	for i := range 2 {
		if d := 100000 - crops[i][2] - crops[i+1][0]; d < -1 || d > 1 {
			t.Errorf("%d-tilim chegarasi qo'shnisi bilan ulanmadi: %v %v", i, *crops[i], *crops[i+1])
		}
	}
	for _, c := range crops {
		if c[1] != 25000 || c[3] != 25000 {
			t.Errorf("tepa-past qirqimi 25%% bo'lishi kerak: %v", *c)
		}
	}
	// Pog'onali tilimlar: pastga siljigan tilim rasmning pastroq qismini ko'rsatadi.
	st := staggered(rect{0, 0, 3, 4}, []float64{0, 0.5}, 0)
	cr := sliceCrops(1000, 1000, st)
	if cr[1][1] <= cr[0][1] || st[0].H != 3.5 {
		t.Errorf("pog'onali tilimlar: %+v %v %v", st, *cr[0], *cr[1])
	}

	c := newCanvas(paint{})
	slicedPhoto(c, SamplePicture(64, 64, "112233", "445566"), parts, picFrame{rot: 3})
	x := c.b.String()
	if strings.Count(x, "<p:pic>") != 3 || len(c.pics) != 1 || strings.Count(x, `rot="180000"`) != 3 || !strings.Contains(x, `<a:srcRect l="0" t="25000" r="66667" b="25000"/>`) {
		t.Errorf("tilimlar XML i noto'g'ri: %s", x)
	}
}

func TestMosaicCells(t *testing.T) {
	area := rect{6, 0, 7, 7.5}
	for n := 1; n <= 5; n++ {
		cells := mosaicCells(area, n, 0.06)
		if len(cells) != n {
			t.Fatalf("n=%d: %d ta katak", n, len(cells))
		}
		for i, a := range cells {
			if a.X < area.X-1e-9 || a.Y < area.Y-1e-9 || a.right() > area.right()+1e-9 || a.bottom() > area.bottom()+1e-9 || a.W <= 0 || a.H <= 0 {
				t.Errorf("n=%d: %d-katak maydondan tashqarida: %+v", n, i, a)
			}
			if a.W*a.H > cells[0].W*cells[0].H+1e-9 {
				t.Errorf("n=%d: birinchi katak eng katta bo'lishi kerak", n)
			}
			for j, b := range cells[i+1:] {
				if overlaps(a, b) {
					t.Errorf("n=%d: %d va %d kataklar ustma-ust", n, i, i+1+j)
				}
			}
		}
	}
}

// TestCollageUsesDeckPhotos — Kollaj titulida slayd rasmlari ham bor
// (qo'shimcha rasm so'ralmaydi), rasm bo'lmasa rangli bloklar.
func TestCollageUsesDeckPhotos(t *testing.T) {
	d := SampleDeck(ThemeCollage)
	c := newCanvas(paint{})
	collageTheme.cover(collageTheme, c, &d)
	if n := len(c.pics); n < 3 || n > 5 || c.pics[0] != d.CoverImage {
		t.Errorf("kollajda %d ta rasm (titul rasmi birinchi bo'lishi kerak)", n)
	}
	empty := sampleDeck(ThemeCollage)
	c = newCanvas(paint{})
	collageTheme.cover(collageTheme, c, &empty)
	if len(c.pics) != 0 || !strings.Contains(c.b.String(), "2026") {
		t.Errorf("rasmsiz kollaj rangli bloklar va yil bilan chiqishi kerak")
	}
}

// testPhoto — ma'lum yorqinlikdagi gradientli JPEG.
func testPhoto(t *testing.T, w, h int) *Picture {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			v := uint8(x * 255 / max(w-1, 1))
			img.SetRGBA(x, y, color.RGBA{v, v / 2, 255 - v, 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return &Picture{Data: buf.Bytes(), Ext: "jpeg", W: w, H: h}
}

func TestPhotoFX(t *testing.T) {
	src := testPhoto(t, 300, 200)

	tone := duotonePicture(src, "1E1A78", "FF4D9D")
	if tone == src || tone.W != 300 || tone.H != 200 || tone.Ext != "jpeg" {
		t.Fatalf("duoton: %+v", tone)
	}
	img, err := decodeRGBA(tone)
	if err != nil {
		t.Fatal(err)
	}
	dark, light := hexColor("1E1A78"), hexColor("FF4D9D")
	// Chap chet — to'q rangga, o'ng chet — och rangga yaqin (kontrast cho'zilgan).
	near := func(a, b color.RGBA) bool {
		d := func(x, y uint8) float64 { return math.Abs(float64(x) - float64(y)) }
		return d(a.R, b.R)+d(a.G, b.G)+d(a.B, b.B) < 60
	}
	if l, r := img.RGBAAt(2, 100), img.RGBAAt(297, 100); !near(l, dark) || !near(r, light) {
		t.Errorf("duoton ranglari: chap %v (kutilgan ~%v), o'ng %v (kutilgan ~%v)", l, dark, r, light)
	}

	big := testPhoto(t, 1200, 800)
	back := backdropPicture(big, "0F1A36", 0.5)
	if back == nil {
		t.Fatal("xira fon yaratilmadi")
	}
	if max(back.W, back.H) > backdropSide || math.Abs(float64(back.W)/float64(back.H)-1.5) > 0.02 {
		t.Fatalf("xira fon o'lchami: %dx%d", back.W, back.H)
	}
	if len(back.Data) >= len(big.Data) {
		t.Errorf("xira fon kichik fayl bo'lishi kerak: %d >= %d", len(back.Data), len(big.Data))
	}
	if bad := duotonePicture(&Picture{Data: []byte("buzilgan"), Ext: "jpeg", W: 10, H: 10}, "000000", "FFFFFF"); bad.Ext != "jpeg" || string(bad.Data) != "buzilgan" {
		t.Errorf("o'qilmagan rasm o'zgarishsiz qolishi kerak")
	}
}

// TestApplyThemeFX — effektlar faqat ko'rinadigan rasmlarga, har biriga bir
// marta qo'llanadi; chaqiruvchining slaydlari o'zgarmaydi.
func TestApplyThemeFX(t *testing.T) {
	for _, id := range []string{ThemeDuet, ThemeGlass} {
		th := themeByID(id)
		d := SampleDeck(id)
		orig := slices.Clone(d.Slides)
		caller := d.Slides // chaqiruvchining massivi
		cover := d.CoverImage
		applyThemeFX(th, &d)
		for i := range orig {
			if caller[i].Image != orig[i].Image {
				t.Fatalf("%s: chaqiruvchining slaydi %d o'zgardi", id, i)
			}
		}
		if id == ThemeDuet {
			if d.CoverImage == cover || d.CoverImage == nil {
				t.Errorf("duet: titul rasmi duotonga o'girilmadi")
			}
			if d.backdrops != nil {
				t.Errorf("duet: xira fon bo'lmasligi kerak")
			}
		} else {
			if d.CoverImage != cover {
				t.Errorf("shisha: titul rasmi o'zgarmasligi kerak")
			}
			if d.backdrops[cover] == nil {
				t.Errorf("shisha: titul rasmining xira nusxasi yo'q")
			}
		}
		for i, s := range d.Slides {
			if s.Image == nil {
				continue
			}
			if id == ThemeDuet && s.Image == orig[i].Image {
				t.Errorf("duet: slayd %d rasmi o'girilmadi", i)
			}
			if id == ThemeGlass && d.backdrops[s.Image] == nil {
				t.Errorf("shisha: slayd %d rasmining xira nusxasi yo'q", i)
			}
		}
	}
}

func TestPicFrameXML(t *testing.T) {
	c := newCanvas(paint{})
	p := SamplePicture(64, 64, "112233", "445566")
	c.pic(rect{1, 1, 2, 3}, p, picFrame{rot: -1.8, crop: &[4]int{1, 2, 3, 4}})
	c.pic(rect{1, 1, 2, 3}, p, picFrame{radius: 1})
	x := c.b.String()
	for _, want := range []string{
		`<a:srcRect l="1" t="2" r="3" b="4"/>`,
		`<a:xfrm rot="-108000">`,
		`<a:prstGeom prst="roundRect"><a:avLst><a:gd name="adj" fmla="val 50000"/></a:avLst></a:prstGeom>`,
		`<a:srcRect l="16667" t="0" r="16667" b="0"/>`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("XML da %s yo'q:\n%s", want, x)
		}
	}
	if len(c.pics) != 1 {
		t.Errorf("bitta rasm bir marta bog'lanishi kerak: %d", len(c.pics))
	}
}
