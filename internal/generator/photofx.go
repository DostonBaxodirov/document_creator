package generator

// photofx.go — dizaynga xos rasm effektlari: duoton (Duet) va xira fon
// (Shisha). Effektlar rasmning o'zida (piksellar ustida, faqat standart
// kutubxona bilan) qilinadi — DrawingML blip effektlarini (<a:duotone>,
// <a:blur>) Keynote va iPhone Quick Look ishonchsiz ko'rsatadi.

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
	"slices"
)

// photoFX — dizayn rasmlariga qo'llanadigan effektlar.
type photoFX struct {
	// duotone — rasm yorqinligi to'q (0) va och (1) ranglar orasiga
	// xaritalanadi; bo'sh bo'lsa rasm o'zgarmaydi.
	duotone [2]string
	// backdrop — har bir rasmning kichraytirilgan, xiralashtirilgan va shu
	// rangga dim ulushda qoraytirilgan nusxasi slayd foniga qo'yiladi
	// (Deck.backdrops); bo'sh bo'lsa — yo'q.
	backdrop string
	dim      float64
}

// fxQuality — effekt qo'llangan rasmlarning JPEG sifati.
const fxQuality = 85

// backdropReserve — xira fon nusxalari uchun rasmlar hajmi chegarasidan
// ajratiladigan zaxira (har biri ~20–40 KB).
const backdropReserve = 1 << 20

// applyThemeFX dizayn effektlarini taqdimot rasmlariga qo'llaydi: faqat
// haqiqatda chiziladigan rasmlarga (titul va rasm qo'yiladigan slaydlar),
// har bir manba rasmga bir marta (titul va yakuniy slayd bitta rasmni
// ishlatadi). Slaydlar ro'yxati nusxalanadi — chaqiruvchining ma'lumotlari
// o'zgarmaydi. Effektni qo'llab bo'lmasa (rasm o'qilmasa) asl rasm qoladi.
func applyThemeFX(t *theme, d *Deck) {
	fx := t.fx
	if fx == nil || !t.photos {
		return
	}
	d.Slides = slices.Clone(d.Slides)
	var used []int // rasm qo'yiladigan slaydlar indekslari
	for i, s := range d.Slides {
		if s.Image != nil && t.takesPhoto(normalizeSlide(s)) {
			used = append(used, i)
		}
	}
	if fx.duotone[0] != "" {
		toned := map[*Picture]*Picture{}
		tone := func(p *Picture) *Picture {
			if p == nil {
				return nil
			}
			if q, ok := toned[p]; ok {
				return q
			}
			q := duotonePicture(p, fx.duotone[0], fx.duotone[1])
			toned[p] = q
			return q
		}
		d.CoverImage = tone(d.CoverImage)
		for _, i := range used {
			d.Slides[i].Image = tone(d.Slides[i].Image)
		}
	}
	if fx.backdrop != "" {
		d.backdrops = map[*Picture]*Picture{}
		add := func(p *Picture) {
			if p == nil || d.backdrops[p] != nil {
				return
			}
			if q := backdropPicture(p, fx.backdrop, fx.dim); q != nil {
				d.backdrops[p] = q
			}
		}
		add(d.CoverImage)
		for _, i := range used {
			add(d.Slides[i].Image)
		}
	}
}

// decodeRGBA rasmni *image.RGBA ko'rinishida o'qiydi.
func decodeRGBA(p *Picture) (*image.RGBA, error) {
	img, _, err := image.Decode(bytes.NewReader(p.Data))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out, nil
}

// encodePicture rasmni JPEG'ga o'giradi.
func encodePicture(img *image.RGBA) *Picture {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: fxQuality}); err != nil {
		return nil
	}
	b := img.Bounds()
	return &Picture{Data: buf.Bytes(), Ext: "jpeg", W: b.Dx(), H: b.Dy()}
}

// luma — pikselning yorqinligi (0..255, Rec. 601).
func luma(r, g, b uint8) float64 {
	return 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
}

// duotonePicture rasmni ikki rangli qiladi: yorqinlik 2–98-persentillar
// oralig'iga cho'zilib (rasm kontrasti oshadi), dark va light ranglar
// orasiga xaritalanadi. Rasm o'qilmasa asl rasm qaytariladi.
func duotonePicture(p *Picture, dark, light string) *Picture {
	img, err := decodeRGBA(p)
	if err != nil {
		return p
	}
	px := img.Pix
	var hist [256]int
	for i := 0; i < len(px); i += 4 {
		hist[int(luma(px[i], px[i+1], px[i+2]))]++
	}
	n := len(px) / 4
	lo, hi := percentile(hist[:], n, 0.02), percentile(hist[:], n, 0.98)
	if hi-lo < 16 {
		lo, hi = 0, 255
	}
	cd, cl := hexColor(dark), hexColor(light)
	for i := 0; i < len(px); i += 4 {
		k := (luma(px[i], px[i+1], px[i+2]) - lo) / (hi - lo)
		c := lerpColor(cd, cl, math.Max(0, math.Min(1, k)))
		px[i], px[i+1], px[i+2], px[i+3] = c.R, c.G, c.B, 255
	}
	if q := encodePicture(img); q != nil {
		return q
	}
	return p
}

// percentile gistogrammadagi q ulushga mos yorqinlik qiymati.
func percentile(hist []int, n int, q float64) float64 {
	want := int(float64(n) * q)
	sum := 0
	for v, c := range hist {
		sum += c
		if sum > want {
			return float64(v)
		}
	}
	return 255
}

// Xira fon parametrlari: rasm kichraytiriladi (fon baribir xira — kichik
// fayl, tez hisoblash), so'ng uch marta quti filtri bilan xiralashtiriladi
// (Gauss xiralashtirishiga yaqin).
const (
	backdropSide   = 400
	backdropRadius = 8
	backdropPasses = 3
)

// backdropPicture rasmning xira fon nusxasini qaytaradi: kichraytirilgan,
// xiralashtirilgan va tint rangiga dim ulushda aralashtirilgan. Rasm
// o'qilmasa nil.
func backdropPicture(p *Picture, tint string, dim float64) *Picture {
	img, err := decodeRGBA(p)
	if err != nil {
		return nil
	}
	small := downscale(img, backdropSide)
	for range backdropPasses {
		boxBlur(small, backdropRadius)
	}
	tc := hexColor(tint)
	px := small.Pix
	for i := 0; i < len(px); i += 4 {
		c := lerpColor(color.RGBA{px[i], px[i+1], px[i+2], 255}, tc, dim)
		px[i], px[i+1], px[i+2], px[i+3] = c.R, c.G, c.B, 255
	}
	return encodePicture(small)
}

// downscale rasmni katta tomoni side dan oshmaydigan qilib kichraytiradi
// (har bir yangi piksel — asl rasmdagi tegishli bloklarning o'rtachasi).
func downscale(src *image.RGBA, side int) *image.RGBA {
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	k := float64(max(sw, sh)) / float64(side)
	if k <= 1 {
		return src
	}
	dw, dh := max(1, int(float64(sw)/k)), max(1, int(float64(sh)/k))
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := range dh {
		y0, y1 := y*sh/dh, max((y+1)*sh/dh, y*sh/dh+1)
		for x := range dw {
			x0, x1 := x*sw/dw, max((x+1)*sw/dw, x*sw/dw+1)
			var r, g, b, n int
			for yy := y0; yy < y1; yy++ {
				o := yy*src.Stride + x0*4
				for xx := x0; xx < x1; xx++ {
					r += int(src.Pix[o])
					g += int(src.Pix[o+1])
					b += int(src.Pix[o+2])
					o += 4
					n++
				}
			}
			o := y*dst.Stride + x*4
			dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = uint8(r/n), uint8(g/n), uint8(b/n), 255
		}
	}
	return dst
}

// boxBlur rasmni radius o'lchamdagi quti filtri bilan (avval gorizontal,
// keyin vertikal) xiralashtiradi; chetlarda chekka piksel takrorlanadi.
func boxBlur(img *image.RGBA, radius int) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	pass := func(n, m int, at func(i, j int) int) {
		line := make([]uint8, n*3)
		for j := range m {
			for i := range n {
				o := at(i, j)
				copy(line[i*3:i*3+3], img.Pix[o:o+3])
			}
			for i := range n {
				var r, g, b int
				for d := -radius; d <= radius; d++ {
					k := min(max(i+d, 0), n-1) * 3
					r += int(line[k])
					g += int(line[k+1])
					b += int(line[k+2])
				}
				o := at(i, j)
				cnt := 2*radius + 1
				img.Pix[o], img.Pix[o+1], img.Pix[o+2] = uint8(r/cnt), uint8(g/cnt), uint8(b/cnt)
			}
		}
	}
	pass(w, h, func(x, y int) int { return y*img.Stride + x*4 })
	pass(h, w, func(y, x int) int { return y*img.Stride + x*4 })
}
