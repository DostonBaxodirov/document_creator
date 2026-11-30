package generator

// Namunaviy rezyume va obyektivka: dizaynlarni AI va Telegram'siz ko'rish
// (cmd/preview -cv, scripts/resume_preview.py) va testlar uchun. Rasm o'rnida
// koddan chizilgan siluet — haqiqiy shaxs rasmi ishlatilmaydi.

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"

	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/design"
)

// SampleResumeSpecs — AI maxsus rezyume dizayni namunalari (AI qaytaradigan kabi).
func SampleResumeSpecs() []ResumeSpec {
	return []ResumeSpec{
		{Name: "Tungi okean", Layout: design.ResumeLayoutSidebarRight, Header: design.ResumeHeaderLeft,
			Heading: design.ResumeHeadingBar, Skills: design.ResumeSkillsTags, Photo: design.ResumePhotoCircle,
			HeadingFont: "Trebuchet MS", BodyFont: "Calibri", Primary: "#123B5D", Accent: "#0E9AA7", Panel: "#0B2A43"},
		{Name: "Bordo klassika", Layout: design.ResumeLayoutBanner, Header: design.ResumeHeaderLeft,
			Heading: design.ResumeHeadingCenter, Skills: design.ResumeSkillsInline, Photo: design.ResumePhotoCircle,
			HeadingFont: "Palatino Linotype", BodyFont: "Georgia", Primary: "#6D1A2A", Accent: "#B08D57", Panel: "#6D1A2A"},
	}
}

// SampleResume — namunaviy rezyume (o'zbekcha). Rasm o'rni bor dizaynda
// siluet rasm qo'yiladi.
func SampleResume(theme string, custom *ResumeSpec) Resume {
	r := Resume{
		Theme:    theme,
		Custom:   custom,
		Name:     "Aliyev Vali",
		Position: "Frontend dasturchi",
		Phone:    "+998 90 123 45 67",
		Email:    "vali.aliyev@gmail.com",
		City:     "Toshkent",
		Links:    []string{"linkedin.com/in/valialiyev", "github.com/valialiyev"},
		Summary: "4 yillik tajribaga ega frontend dasturchi. React va TypeScript yordamida tez va qulay veb-ilovalar yarataman, " +
			"mahsulot jamoasi bilan birga foydalanuvchilar ehtiyojidan kelib chiqib ishlayman.",
		Jobs: []ResumeJob{
			{Position: "Frontend dasturchi", Company: "«Uzum Market» MChJ", Period: "2022 – hozir", Bullets: []string{
				"To'lov sahifasini qayta yaratdim — buyurtmani yakunlash ulushi 15% oshdi",
				"Dizayn tizimini (40+ komponent) ishlab chiqib, yangi sahifalar yaratish vaqtini ikki barobar qisqartirdim",
				"3 nafar yosh dasturchiga ustozlik qildim",
			}},
			{Position: "Kichik veb-dasturchi", Company: "«Najot Ta'lim» o'quv markazi", Period: "2020 – 2022", Bullets: []string{
				"O'quvchilar shaxsiy kabinetini React'da yaratdim (5 000+ foydalanuvchi)",
				"Sahifalar yuklanish tezligini 40% ga yaxshiladim",
			}},
		},
		Education: []ResumeStudy{
			{Institution: "Toshkent axborot texnologiyalari universiteti", Degree: "Dasturiy injiniring, bakalavr", Period: "2016 – 2020"},
		},
		Skills:    []string{"JavaScript", "TypeScript", "React", "Next.js", "Redux", "HTML / CSS", "Git", "REST API", "Figma"},
		Languages: []string{"O'zbek tili — ona tili", "Rus tili — C1", "Ingliz tili — B2 (IELTS 6.5)"},
		Courses:   []string{"Meta Front-End Developer — Coursera, 2023", "Algoritmlar va ma'lumotlar tuzilmalari — Stepik, 2021"},
	}
	st := resumeStyleFor(theme, custom)
	if st.photo != "" && !st.plain {
		r.Photo = SamplePhoto()
	}
	return r
}

// SampleObjective — namunaviy obyektivka (o'zbekcha, siluet rasm bilan).
func SampleObjective() Objective {
	return Objective{
		Photo: SamplePhoto(),
		Data: cv.Objective{
			Name:        "Aliyev Vali Karimovich",
			Position:    "2021-yil 1-sentabrdan: «Orient Group» MChJ bosh buxgalteri",
			BirthDate:   "15.03.1995",
			BirthPlace:  "Samarqand viloyati, Urgut tumani",
			Nationality: "o'zbek",
			Education:   "oliy",
			Graduated: []cv.Graduation{
				{Year: "2017", Name: "Toshkent davlat iqtisodiyot universiteti (bakalavr)"},
				{Year: "2019", Name: "Toshkent davlat iqtisodiyot universiteti (magistr)"},
			},
			Specialty: "iqtisodchi, buxgalteriya hisobi va audit",
			Languages: "rus, ingliz",
			Work: []cv.WorkLine{
				{From: "2013", To: "2017", Text: "Toshkent davlat iqtisodiyot universiteti talabasi"},
				{From: "2017", To: "2019", Text: "Toshkent davlat iqtisodiyot universiteti magistranti"},
				{From: "2019", To: "2021", Text: "«Orient Group» MChJ buxgalteri"},
				{From: "2021", Present: true, Text: "«Orient Group» MChJ bosh buxgalteri"},
			},
			Relatives: []cv.Relative{
				{Relation: "Otasi", Name: "Aliyev Karim Valiyevich", Birth: "1965-y., Samarqand viloyati, Urgut tumani",
					Work: "Urgut tumani 12-maktab o'qituvchisi", Address: "Samarqand viloyati, Urgut tumani"},
				{Relation: "Onasi", Name: "Aliyeva Dilnoza Rahimovna", Birth: "1968-y., Samarqand viloyati, Urgut tumani",
					Work: "Nafaqada", Address: "Samarqand viloyati, Urgut tumani"},
				{Relation: "Turmush o'rtog'i", Name: "Aliyeva Madina Sobirovna", Birth: "1997-y., Toshkent shahri",
					Work: "«Kapitalbank» ATB operatsionisti", Address: "Toshkent shahri, Chilonzor tumani"},
				{Relation: "Ukasi", Name: "Aliyev Jasur Karimovich", Birth: "2000-y., Samarqand viloyati, Urgut tumani",
					Work: "Samarqand davlat universiteti talabasi", Address: "Samarqand shahri"},
			},
			Answered: true,
		},
	}
}

// SamplePhoto — rasm o'rni uchun koddan chizilgan siluet (PNG, 480×640).
func SamplePhoto() []byte {
	const w, h = 480, 640
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	top, bottom := color.RGBA{0xE3, 0xE9, 0xEF, 0xFF}, color.RGBA{0xC3, 0xCD, 0xD8, 0xFF}
	fig := color.RGBA{0x7F, 0x8D, 0x9C, 0xFF}
	lerp := func(a, b uint8, k float64) uint8 { return uint8(math.Round(float64(a) + (float64(b)-float64(a))*k)) }
	for y := 0; y < h; y++ {
		k := float64(y) / float64(h-1)
		bg := color.RGBA{lerp(top.R, bottom.R, k), lerp(top.G, bottom.G, k), lerp(top.B, bottom.B, k), 0xFF}
		for x := 0; x < w; x++ {
			c := bg
			dx, dy := float64(x-w/2), float64(y-250)
			// Bosh — doira, yelkalar — pastdagi katta ellips.
			if dx*dx+dy*dy <= 105*105 || (dx*dx)/(210*210)+math.Pow(float64(y-640), 2)/(250*250) <= 1 {
				c = fig
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
