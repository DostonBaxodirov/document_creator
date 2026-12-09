package generator

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	picEmbedRe = regexp.MustCompile(`<p:pic>.*?r:embed="(rId\d+)"`)
	imageRelRe = regexp.MustCompile(`<Relationship Id="(rId\d+)" Type="` + regexp.QuoteMeta(relTypeImage) + `" Target="\.\./media/([^"]+)"/>`)
)

// checkPictures slayddagi har bir <p:pic> uchun .rels da rasm bog'lanishi va
// ppt/media/ ichida fayl borligini tekshiradi; slayddagi turli rasm
// fayllari sonini va ularning nomlarini qaytaradi (bitta rasm slaydda bir
// necha marta chizilishi mumkin — masalan, tilimlarga bo'lingan rasm).
func checkPictures(t *testing.T, files map[string][]byte, slide string) (pics int, media []string) {
	t.Helper()
	x := string(files[slide])
	rels := string(files[slideRelsPath(slide)])
	relTargets := map[string]string{}
	for _, m := range imageRelRe.FindAllStringSubmatch(rels, -1) {
		relTargets[m[1]] = m[2]
		if _, ok := files["ppt/media/"+m[2]]; !ok {
			t.Errorf("%s: ppt/media/%s topilmadi", slide, m[2])
		}
	}
	embedded := map[string]bool{}
	for _, m := range picEmbedRe.FindAllStringSubmatch(x, -1) {
		target, ok := relTargets[m[1]]
		if !ok {
			t.Errorf("%s: %s uchun rasm bog'lanishi yo'q", slide, m[1])
		}
		if !embedded[m[1]] {
			embedded[m[1]] = true
			media = append(media, target)
		}
	}
	if len(relTargets) != len(embedded) {
		t.Errorf("%s: %d ta rasm bog'lanishi, %d ta turli rasm", slide, len(relTargets), len(embedded))
	}
	return len(embedded), media
}

func TestPhotoThemes(t *testing.T) {
	t.Parallel()
	g := newTestPPTX(t)
	for _, info := range Themes() {
		if !info.Photos {
			continue
		}
		t.Run(info.ID, func(t *testing.T) {
			t.Parallel()
			d := SampleDeck(info.ID)
			files := buildAndRead(t, g, d)
			checkWellFormed(t, files)
			checkStructure(t, files, len(d.Slides)+extraSlides)
			if !regexp.MustCompile(`<Default Extension="jpeg" ContentType="image/jpeg"/>`).Match(files[contentTypesPath]) {
				t.Errorf("[Content_Types].xml da jpeg yozuvi yo'q")
			}
			// Xira fonli dizaynda (Shisha) har bir rasmning xira nusxasi ham bor.
			th := themeByID(info.ID)
			perPhoto := 1
			if th.fx != nil && th.fx.backdrop != "" {
				perPhoto = 2
			}

			total := len(d.Slides) + extraSlides
			_, coverMedia := checkPictures(t, files, "ppt/slides/slide1.xml")
			_, closingMedia := checkPictures(t, files, "ppt/slides/slide"+itoa(total)+".xml")
			// Yakuniy slayd titul rasmini (kollajda — titul rasmlarini) ishlatadi.
			if len(coverMedia) == 0 || len(closingMedia) == 0 {
				t.Errorf("titul va yakuniy slaydda rasm bo'lishi kerak: %v %v", coverMedia, closingMedia)
			}
			for _, m := range closingMedia {
				if !slices.Contains(coverMedia, m) {
					t.Errorf("yakuniy slayddagi %s titulda yo'q: %v %v", m, coverMedia, closingMedia)
				}
			}
			if info.ID != ThemeCollage && len(coverMedia) != perPhoto {
				t.Errorf("titulda %d ta rasm, kutilgan %d: %v", len(coverMedia), perPhoto, coverMedia)
			}

			withPhoto := 0
			for i, s := range d.Slides {
				n, _ := checkPictures(t, files, "ppt/slides/slide"+itoa(i+2)+".xml")
				want := 0
				if SlideTakesPhoto(info.ID, s) {
					want = perPhoto
					withPhoto++
				}
				if n != want {
					t.Errorf("slayd %d (%s): %d ta rasm, kutilgan %d", i+2, s.Layout, n, want)
				}
			}
			if withPhoto < 3 {
				t.Errorf("namunada faqat %d ta mazmunli slaydda rasm", withPhoto)
			}
			media := 0
			for name := range files {
				if strings.HasPrefix(name, "ppt/media/") {
					media++
				}
			}
			if media != (withPhoto+1)*perPhoto {
				t.Errorf("ppt/media da %d ta fayl, kutilgan %d", media, (withPhoto+1)*perPhoto)
			}
		})
	}
}

// TestPhotoThemeWithoutPictures — rasm chizilmagan holat (kalit yo'q, xato):
// taqdimot rasmsiz, lekin to'g'ri tuzilgan bo'lishi kerak.
func TestPhotoThemeWithoutPictures(t *testing.T) {
	g := newTestPPTX(t)
	for _, info := range Themes() {
		if !info.Photos {
			continue
		}
		d := sampleDeck(info.ID)
		d.Theme = info.ID
		files := buildAndRead(t, g, d)
		checkWellFormed(t, files)
		checkStructure(t, files, len(d.Slides)+extraSlides)
		for name, data := range files {
			if strings.HasPrefix(name, "ppt/media/") || strings.HasPrefix(name, "ppt/slides/slide") && strings.Contains(string(data), "<p:pic>") {
				t.Errorf("%s: rasmsiz taqdimotda %s bo'lmasligi kerak", info.ID, name)
			}
		}
	}
}

// TestOldThemesIgnorePictures — oddiy dizaynlarga rasm berilsa ham chizilmaydi.
func TestOldThemesIgnorePictures(t *testing.T) {
	g := newTestPPTX(t)
	d := SampleDeck(ThemeJournal)
	d.Theme = ThemeAcademic
	files := buildAndRead(t, g, d)
	for name := range files {
		if strings.HasPrefix(name, "ppt/media/") {
			t.Errorf("akademik dizaynda rasm bo'lmasligi kerak: %s", name)
		}
	}
}

func TestLimitPictures(t *testing.T) {
	a := &Picture{Data: make([]byte, 600)}
	b := &Picture{Data: make([]byte, 600)}
	slides := []Slide{{Image: a}, {Image: b}, {Image: a}}
	d := Deck{CoverImage: a, Slides: slides}
	limitPictures(&d, 1000)
	if d.CoverImage != a || d.Slides[0].Image != a || d.Slides[2].Image != a {
		t.Errorf("takrorlangan rasm hajmi bir marta hisoblanishi kerak")
	}
	if d.Slides[1].Image != nil {
		t.Errorf("chegaradan oshgan rasm olib tashlanishi kerak")
	}
	if slides[1].Image != b {
		t.Errorf("chaqiruvchining slaydlari o'zgarmasligi kerak")
	}
}

func TestCoverCrop(t *testing.T) {
	cases := []struct {
		w, h       int
		box        rect
		l, t, r, b int
	}{
		{1536, 1024, rect{0, 0, 13.333, 7.5}, 0, 7813, 0, 7813}, // 3:2 rasm 16:9 maydonda — yuqori/past qirqiladi
		{1024, 1536, rect{0, 0, 4, 4.5}, 0, 12500, 0, 12500},    // tik rasm
		{1536, 1024, rect{0, 0, 3, 4.5}, 27778, 0, 27778, 0},    // yotiq rasm tik maydonda — yonlari
		{1600, 900, rect{0, 0, 16, 9}, 0, 0, 0, 0},              // proporsiya bir xil
	}
	for _, tc := range cases {
		l, tp, r, b := coverCrop(tc.w, tc.h, tc.box)
		if abs(l-tc.l) > 2 || abs(tp-tc.t) > 2 || abs(r-tc.r) > 2 || abs(b-tc.b) > 2 {
			t.Errorf("coverCrop(%d,%d,%v) = %d %d %d %d, kutilgan %d %d %d %d", tc.w, tc.h, tc.box, l, tp, r, b, tc.l, tc.t, tc.r, tc.b)
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func TestNewPicture(t *testing.T) {
	p := SamplePicture(120, 80, "1B2A49", "C9A227")
	got, err := NewPicture(p.Data)
	if err != nil || got.Ext != "jpeg" || got.W != 120 || got.H != 80 {
		t.Fatalf("NewPicture = %+v, %v", got, err)
	}
	for name, data := range map[string][]byte{
		"bo'sh":    nil,
		"matn":     []byte("<html>xato</html>"),
		"gif":      []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"),
		"kichkina": SamplePicture(8, 8, "000000", "FFFFFF").Data,
	} {
		if _, err := NewPicture(data); err == nil {
			t.Errorf("%s: xato kutilgan edi", name)
		}
	}
}

// TestSamplePictureCache — bir xil argumentlar bilan chaqirilganda JPEG
// baytlari keshdan olinadi (umumiy), lekin har safar yangi *Picture
// qaytadi: .pptx da rasmlar ko'rsatkich bo'yicha birlashtiriladi.
func TestSamplePictureCache(t *testing.T) {
	a := SamplePicture(64, 48, "0B4F6C", "F4A259")
	b := SamplePicture(64, 48, "0B4F6C", "F4A259")
	if a == nil || b == nil {
		t.Fatal("SamplePicture nil qaytardi")
	}
	if a == b {
		t.Fatal("har chaqiruvda yangi *Picture qaytishi kerak")
	}
	if len(a.Data) == 0 || &a.Data[0] != &b.Data[0] {
		t.Error("bir xil argumentlar uchun JPEG baytlari keshdan olinishi kerak")
	}
	if a.Ext != "jpeg" || b.W != 64 || b.H != 48 {
		t.Errorf("rasm maydonlari noto'g'ri: %+v", b)
	}
	if c := SamplePicture(48, 64, "0B4F6C", "F4A259"); &c.Data[0] == &a.Data[0] || c.W != 48 || c.H != 64 {
		t.Error("boshqa o'lcham uchun alohida rasm kerak")
	}
	if got, err := NewPicture(b.Data); err != nil || got.W != 64 || got.H != 48 {
		t.Errorf("keshdagi baytlar yaroqli JPEG emas: %+v, %v", got, err)
	}
}

func TestSlideTakesPhoto(t *testing.T) {
	items := func(n int) []Item {
		out := make([]Item, n)
		for i := range out {
			out[i] = Item{Heading: "h", Text: "t"}
		}
		return out
	}
	facts := []Item{{Value: "1", Heading: "a"}, {Value: "2", Heading: "b"}}
	// Tayyor rasmli dizaynda rasm faqat matnli, yon tomonida rasm uchun joy
	// bor slaydlarga qo'yiladi; sxema va diagrammalar to'liq maydonda, rasmsiz.
	cases := []struct {
		name  string
		theme string
		s     Slide
		take  bool
	}{
		{"bullets", ThemeOcean, Slide{Layout: LayoutBullets, Items: items(4)}, true},
		{"bullets+highlight 3", ThemeOcean, Slide{Layout: LayoutBullets, Items: items(3), Highlight: "h"}, true},
		{"bullets+highlight 4", ThemeOcean, Slide{Layout: LayoutBullets, Items: items(4), Highlight: "h"}, false},
		{"agenda 6", ThemeJournal, Slide{Layout: LayoutAgenda, Items: items(6)}, true},
		{"agenda 7", ThemeJournal, Slide{Layout: LayoutAgenda, Items: items(7)}, false},
		{"cards 4", ThemeNature, Slide{Layout: LayoutCards, Items: items(4)}, true},
		{"cards 5", ThemeNature, Slide{Layout: LayoutCards, Items: items(5)}, false},
		{"definition", ThemeSunset, Slide{Layout: LayoutDefinition, Highlight: "d", Items: items(3)}, true},
		{"statement", ThemeSunset, Slide{Layout: LayoutStatement, Highlight: "d", Items: items(3)}, true},
		{"process", ThemeSunset, Slide{Layout: LayoutProcess, Items: items(3)}, false},
		{"facts", ThemeSunset, Slide{Layout: LayoutFacts, Items: facts}, false},
		{"comparison", ThemeSunset, Slide{Layout: LayoutComparison, Items: items(2)}, false},
		{"conclusion", ThemeSunset, Slide{Layout: LayoutConclusion, Items: items(3)}, false},
		{"timeline", ThemeJournal, Slide{Layout: LayoutTimeline, Items: items(4)}, false},
		{"panorama bullets", ThemePanorama, Slide{Layout: LayoutBullets, Items: items(3)}, true},
		{"panorama process", ThemePanorama, Slide{Layout: LayoutProcess, Items: items(3)}, false},
		{"old theme", ThemeAcademic, Slide{Layout: LayoutBullets, Items: items(3)}, false},
		{"unknown theme", "mavjud-emas", Slide{Layout: LayoutBullets, Items: items(3)}, false},
		// normalizeSlide: ta'rifsiz "definition" -> bullets (yon panelga sig'adi)
		{"normalized", ThemeOcean, Slide{Layout: LayoutDefinition, Items: items(2)}, true},
	}
	for _, tc := range cases {
		if got := SlideTakesPhoto(tc.theme, tc.s); got != tc.take {
			t.Errorf("%s: SlideTakesPhoto %v, kutilgan %v", tc.name, got, tc.take)
		}
	}
	// Maxsus dizaynda keng maketlarga ham rasm qo'yiladi (tepadagi bannerda).
	if !DesignFor(ThemeCustom, nil).SlideTakesPhoto(Slide{Layout: LayoutProcess, Items: items(3)}) {
		t.Error("maxsus dizaynda jarayon slaydiga ham rasm qo'yilishi kerak")
	}
}

// TestPhotoShapes — rasm shakllari: yon panel — tik, titul — yotiq, tepadagi
// bannerli dizaynda — yotiq, maxsus dizaynda — kvadrat.
func TestPhotoShapes(t *testing.T) {
	cases := []struct {
		d            Design
		slide, cover PhotoShape
	}{
		{DesignFor(ThemeOcean, nil), PhotoPortrait, PhotoLandscape},
		{DesignFor(ThemePanorama, nil), PhotoLandscape, PhotoLandscape},
		{DesignFor(ThemeCustom, nil), PhotoSquare, PhotoSquare},
	}
	for _, c := range cases {
		if got := c.d.SlideShape(); got != c.slide {
			t.Errorf("%s: SlideShape %v, kutilgan %v", c.d.t.ID, got, c.slide)
		}
		if got := c.d.CoverShape(); got != c.cover {
			t.Errorf("%s: CoverShape %v, kutilgan %v", c.d.t.ID, got, c.cover)
		}
	}
	for sh, want := range map[PhotoShape][2]int{PhotoPortrait: {1024, 1536}, PhotoLandscape: {1536, 1024}, PhotoSquare: {1024, 1024}, PhotoAuto: {1024, 1536}} {
		if w, h := sh.Size(); w != want[0] || h != want[1] {
			t.Errorf("%v.Size() = %dx%d", sh, w, h)
		}
	}
}

func TestPhotoPrompt(t *testing.T) {
	p := PhotoPrompt(ThemeSunset, "  A lighthouse on a cliff at dusk. ")
	if !strings.HasPrefix(p, "A lighthouse on a cliff at dusk. Style: cinematic") || !strings.Contains(p, "no text") {
		t.Errorf("PhotoPrompt = %q", p)
	}
	if p := PhotoPrompt("mavjud-emas", "X"); strings.Contains(p, "Style:") || !strings.Contains(p, "no text") {
		t.Errorf("noma'lum mavzu = %q", p)
	}
}

// TestDiagramSlidesWithoutPhotos — tayyor rasmli dizaynda sxema va diagrammali
// slaydlarga rasm berilsa ham chizilmaydi (to'liq maydonda, rasmsiz);
// Panorama'da rasm matnli slaydlarda tepadagi bannerda chiziladi.
func TestDiagramSlidesWithoutPhotos(t *testing.T) {
	t.Parallel()
	g := newTestPPTX(t)
	for _, info := range ThemesFor(true) {
		d := SampleDeck(info.ID)
		pic := SamplePicture(1024, 1536, "334455", "AABBCC")
		for i := range d.Slides {
			d.Slides[i].Image = pic // diagrammalarga ham rasm "berilgan"
		}
		files := buildAndRead(t, g, d)
		for i, s := range d.Slides {
			slide := string(files["ppt/slides/slide"+itoa(i+2)+".xml"])
			has := strings.Contains(slide, "<p:pic>")
			if want := SlideTakesPhoto(info.ID, s); has != want {
				t.Errorf("%s: slayd %d (%s): rasm bor = %v, kutilgan %v", info.ID, i+2, normalizeSlide(s).Layout, has, want)
			}
		}
	}
	d := SampleDeck(ThemePanorama)
	files := buildAndRead(t, g, d)
	banner := `<a:off x="0" y="0"/><a:ext cx="` + strconv.FormatInt(emu(slideW), 10) + `"`
	for i, s := range d.Slides {
		if SlideTakesPhoto(ThemePanorama, s) && !strings.Contains(string(files["ppt/slides/slide"+itoa(i+2)+".xml"]), banner) {
			t.Errorf("panorama: slayd %d (%s) da slayd kengligidagi banner rasm yo'q", i+2, s.Layout)
		}
	}
}

// TestFadeOverlayDirection — qoplama ikkala yo'nalishda ham to'g'ri: from > to
// bo'lganda ham boshlang'ich chet to'q, oxirgi chet och bo'ladi (oldin bu
// holatda butun maydon bir tekis from% qoplama bilan yopilib, rasm ko'rinmasdi).
func TestFadeOverlayDirection(t *testing.T) {
	shapeRe := regexp.MustCompile(`<a:off x="(\d+)" y="(\d+)"/><a:ext cx="(\d+)" cy="(\d+)"/>.*?<a:alpha val="(\d+)"/>`)
	// opacity — (px, py) nuqtadagi ustma-ust qatlamlarning umumiy to'qligi, %.
	opacity := func(xml string, px, py float64) float64 {
		clear := 1.0
		for _, m := range shapeRe.FindAllStringSubmatch(xml, -1) {
			v := make([]float64, 5)
			for i := range v {
				n, _ := strconv.ParseFloat(m[i+1], 64)
				v[i] = n
			}
			x, y, w, h := v[0]/emuPerInch, v[1]/emuPerInch, v[2]/emuPerInch, v[3]/emuPerInch
			if px >= x && px <= x+w && py >= y && py <= y+h {
				clear *= 1 - v[4]/100000
			}
		}
		return (1 - clear) * 100
	}
	r := rect{1, 1, 10, 4}
	cases := []struct {
		name       string
		from, to   int
		vertical   bool
		start, end [2]float64 // boshlang'ich va oxirgi chet yaqinidagi nuqtalar
	}{
		{"chapdan o'ngga ochiladi", 85, 20, false, [2]float64{1.05, 3}, [2]float64{10.95, 3}},
		{"chapdan o'ngga quyuqlashadi", 20, 85, false, [2]float64{1.05, 3}, [2]float64{10.95, 3}},
		{"yuqoridan pastga ochiladi", 80, 10, true, [2]float64{6, 1.02}, [2]float64{6, 4.98}},
		{"yuqoridan pastga quyuqlashadi", 10, 80, true, [2]float64{6, 1.02}, [2]float64{6, 4.98}},
	}
	for _, tc := range cases {
		c := newCanvas(paint{})
		fadeOverlay(c, r, "000000", tc.from, tc.to, tc.vertical)
		xml := c.b.String()
		s, e := opacity(xml, tc.start[0], tc.start[1]), opacity(xml, tc.end[0], tc.end[1])
		if math.Abs(s-float64(tc.from)) > 4 || math.Abs(e-float64(tc.to)) > 4 {
			t.Errorf("%s: boshida %.0f%% (kutilgan %d), oxirida %.0f%% (kutilgan %d)", tc.name, s, tc.from, e, tc.to)
		}
	}
}
