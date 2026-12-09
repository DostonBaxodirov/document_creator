package generator

// picture.go — slaydlarga joylanadigan rasmlar (AI chizgan fotosuratlar):
// formatni tekshirish, "cover" usulida qirqish va rasm promptini mavzu
// uslubiga moslash.

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // DecodeConfig uchun formatlarni ro'yxatdan o'tkazish
	_ "image/png"
	"math"
)

// Picture — slaydga joylanadigan rasm. Bitta Picture bir nechta slaydda
// ishlatilsa (masalan, titul va yakuniy slayd), .pptx ichida bir marta saqlanadi.
type Picture struct {
	Data []byte
	Ext  string // "jpeg" yoki "png" — ppt/media/ ichidagi fayl kengaytmasi
	W, H int    // piksellarda
}

// minPictureSide — juda kichik (buzilgan) rasmlarni rad etish chegarasi.
const minPictureSide = 32

// NewPicture rasm baytlarini tekshiradi: faqat JPEG va PNG qabul qilinadi.
func NewPicture(data []byte) (*Picture, error) {
	if len(data) == 0 {
		return nil, errors.New("rasm bo'sh")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("rasmni o'qib bo'lmadi: %w", err)
	}
	if format != "jpeg" && format != "png" {
		return nil, fmt.Errorf("rasm formati qo'llab-quvvatlanmaydi: %s", format)
	}
	if cfg.Width < minPictureSide || cfg.Height < minPictureSide {
		return nil, fmt.Errorf("rasm juda kichik: %dx%d", cfg.Width, cfg.Height)
	}
	return &Picture{Data: data, Ext: format, W: cfg.Width, H: cfg.Height}, nil
}

func (p *Picture) contentType() string { return "image/" + p.Ext }

// coverCrop rasmni box maydonini to'liq qoplaydigan qilib (proporsiyani
// saqlagan holda) markazdan qirqish uchun srcRect qiymatlarini qaytaradi:
// chap, yuqori, o'ng, past — 1/100000 ulushlarda.
func coverCrop(imgW, imgH int, box rect) (l, t, r, b int) {
	if imgW <= 0 || imgH <= 0 || box.W <= 0 || box.H <= 0 {
		return 0, 0, 0, 0
	}
	ia := float64(imgW) / float64(imgH)
	ba := box.W / box.H
	switch {
	case ia > ba*1.001: // rasm kengroq — yon tomonlari qirqiladi
		side := int(math.Round((1 - ba/ia) / 2 * 100000))
		return side, 0, side, 0
	case ia < ba/1.001: // rasm balandroq — yuqori va pasti qirqiladi
		side := int(math.Round((1 - ia/ba) / 2 * 100000))
		return 0, side, 0, side
	}
	return 0, 0, 0, 0
}

// photoSuffix — barcha rasm promptlariga qo'shiladigan talablar.
const photoSuffix = "High-quality realistic photograph, natural composition, " +
	"absolutely no text, letters, numbers, captions, signs, watermarks or logos."

// PhotoPrompt AI yozgan rasm tavsifiga dizayn uslubini va umumiy talablarni
// qo'shadi — shunda bitta taqdimotdagi rasmlar dizayn ruhiga mos chiqadi.
func PhotoPrompt(themeID, desc string) string {
	return Design{themeByID(themeID)}.PhotoPrompt(desc)
}

// photoFits slayd maketi yonida rasm uchun joy bor-yo'qligini bildiradi
// (normalizeSlide dan keyin chaqiriladi). Keng maketlar (jarayon, taqqoslash,
// faktlar, xulosa) rasmsiz qoladi — aks holda matn haddan tashqari kichrayadi.
func photoFits(s Slide) bool {
	n := len(s.Items)
	switch s.Layout {
	case LayoutBullets:
		// Asosiy fikr (highlight) tor maydonda pastki qatorga tushadi —
		// punktlar ko'p bo'lsa ular uchun balandlik yetmaydi.
		if s.Highlight != "" {
			return n <= 3
		}
		return n <= 5
	case LayoutAgenda:
		return n <= 6
	case LayoutDefinition:
		return n <= 3
	case LayoutCards:
		return n <= 4
	case LayoutStatement:
		return n <= 3
	}
	return false
}

// layoutFitsPhoto — photoFits ning faqat maketga qarab taxmini (elementlar
// soni hali noma'lum): odatdagi hajmda yon panelga sig'adigan maketlar.
func layoutFitsPhoto(layout string) bool {
	switch layout {
	case LayoutAgenda, LayoutBullets, LayoutCards, LayoutDefinition, LayoutStatement:
		return true
	}
	return false
}

// PhotoShape — slaydga chiziladigan rasm shakli (rasm xizmatidan shu
// proporsiyada so'raladi; slaydda rasm "cover" usulida qirqiladi).
type PhotoShape int

const (
	// PhotoAuto — dizaynda shakl berilmagan: mazmunli slaydda tik rasm
	// (tepadagi bannerli dizaynda — yotiq), titulda — yotiq.
	PhotoAuto PhotoShape = iota
	PhotoPortrait
	PhotoLandscape
	PhotoSquare
)

// Size rasm xizmatidan so'raladigan o'lcham (piksellarda; namunaviy
// rasmlar ham shu proporsiyada chiziladi). PhotoAuto — tik.
func (sh PhotoShape) Size() (w, h int) {
	switch sh {
	case PhotoLandscape:
		return 1536, 1024
	case PhotoSquare:
		return 1024, 1024
	}
	return 1024, 1536
}

// takesPhoto slayd (normalizeSlide dan keyin) rasm bilan chizilishini
// bildiradi. Tayyor rasmli dizaynda rasm faqat matnli, yon tomonida rasm
// uchun joy bor slaydlarga qo'yiladi (photoFits): sxema va diagrammalar
// (jarayon, vaqt chizig'i, taqqoslash, faktlar va h.k.) to'liq maydonda,
// rasmsiz qoladi. AI maxsus dizaynda keng maketlarga ham rasm qo'yiladi —
// tepadagi bannerda (tarif va'da qilgan rasmlar soni saqlanadi).
func (t *theme) takesPhoto(s Slide) bool {
	return t.photos && (t.custom != nil || photoFits(s))
}

// slidePhoto mazmunli slayd rasmini va u tepadagi bannerda chizilishini
// qaytaradi (normalizeSlide dan keyin chaqiriladi).
func (t *theme) slidePhoto(s Slide) (photo *Picture, banner bool) {
	if s.Image == nil || !t.takesPhoto(s) {
		return nil, false
	}
	return s.Image, t.photoBanner || (t.custom != nil && !photoFits(s))
}

// SlideTakesPhoto slayd berilgan dizaynda rasm bilan chizilishini bildiradi
// (Design.SlideTakesPhoto).
func SlideTakesPhoto(themeID string, s Slide) bool {
	return DesignFor(themeID, nil).SlideTakesPhoto(s)
}

// ThemeHasPhotos dizayn rasmli ekanini bildiradi.
func ThemeHasPhotos(themeID string) bool {
	return DesignFor(themeID, nil).Photos()
}

// limitPictures rasmlar umumiy hajmini chegaralaydi (Telegram bot yuboradigan
// fayl hajmi chegarasi 50 MB): sig'magan rasmlar olib tashlanadi.
// Slaydlar ro'yxati nusxalanadi — chaqiruvchining ma'lumotlari o'zgarmaydi.
func limitPictures(d *Deck, limit int) {
	seen := make(map[*Picture]bool)
	total := 0
	keep := func(p *Picture) *Picture {
		if p == nil || seen[p] {
			return p
		}
		if total+len(p.Data) > limit {
			return nil
		}
		seen[p] = true
		total += len(p.Data)
		return p
	}
	d.CoverImage = keep(d.CoverImage)
	slides := make([]Slide, len(d.Slides))
	copy(slides, d.Slides)
	for i := range slides {
		slides[i].Image = keep(slides[i].Image)
	}
	d.Slides = slides
}
