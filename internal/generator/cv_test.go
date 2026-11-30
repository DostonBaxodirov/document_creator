package generator

import (
	"context"
	"strings"
	"testing"

	"go.uber.org/zap"

	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/design"
	"telegram-presentation-bot/internal/lang"
)

func newTestDOCX(t *testing.T) *DOCX {
	t.Helper()
	g, err := NewDOCX(t.TempDir(), "", zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// checkCVPackage paketning majburiy qismlari borligini va barcha XML
// to'g'ri tuzilganini tekshiradi; document.xml matnini qaytaradi.
func checkCVPackage(t *testing.T, path string, wantPhoto bool) string {
	t.Helper()
	files := readPackage(t, path)
	checkWellFormed(t, files)
	for _, part := range []string{docContentTypes, docRelsPath, docDocumentPath, docDocumentRels, docStylesPath, docSettingsPath, docFontTablePath} {
		if _, ok := files[part]; !ok {
			t.Fatalf("%s yo'q", part)
		}
	}
	doc := string(files[docDocumentPath])
	hasPhoto := false
	for name := range files {
		if strings.HasPrefix(name, "word/media/photo.") {
			hasPhoto = true
		}
	}
	if hasPhoto != wantPhoto || strings.Contains(doc, cvPhotoRelID) != wantPhoto ||
		strings.Contains(string(files[docDocumentRels]), cvPhotoRelID) != wantPhoto {
		t.Errorf("rasm: paketda %v, kutilgan %v", hasPhoto, wantPhoto)
	}
	return doc
}

func TestResumeThemesBuild(t *testing.T) {
	themes := ResumeThemes()
	if len(themes) != 8 {
		t.Fatalf("8 ta tayyor rezyume dizayni bo'lishi kerak, %d ta", len(themes))
	}
	g := newTestDOCX(t)
	seen := map[string]bool{}
	for _, th := range themes {
		if seen[th.ID] || !strings.HasPrefix(th.ID, "cv_") || th.Name == "" || th.Emoji == "" || th.Description == "" {
			t.Errorf("dizayn ma'lumotlari noto'g'ri: %+v", th)
		}
		seen[th.ID] = true
		if got, ok := FindResumeTheme(th.ID); !ok || got != th {
			t.Errorf("FindResumeTheme(%q) = %+v, %v", th.ID, got, ok)
		}
		r := SampleResume(th.ID, nil)
		if th.Photo != (len(r.Photo) > 0) {
			t.Errorf("%s: dizaynda rasm o'rni %v, namunada rasm %v", th.ID, th.Photo, len(r.Photo) > 0)
		}
		path, err := g.BuildResume(context.Background(), r)
		if err != nil {
			t.Fatalf("%s: %v", th.ID, err)
		}
		doc := checkCVPackage(t, path, th.Photo)
		for _, want := range []string{"Aliyev Vali", "Frontend dasturchi", "«Uzum Market» MChJ", "2022 – hozir",
			"Ish tajribasi", "Ta'lim", "Ko'nikmalar", "TypeScript", "Ingliz tili — B2 (IELTS 6.5)"} {
			// Texno dizaynida sarlavhalar kichik harflarda: "// ish tajribasi".
			if !strings.Contains(strings.ToLower(doc), strings.ToLower(xmlEscape(want))) {
				t.Errorf("%s: hujjatda %q yo'q", th.ID, want)
			}
		}
		tables := strings.Count(doc, "<w:tbl>")
		if th.ID == ResumeThemeATS && (tables > 0 || strings.Contains(doc, "<w:shd ")) {
			t.Errorf("ATS dizaynida jadval (%d) yoki rangli fon bo'lmasligi kerak", tables)
		}
	}
	if _, ok := FindResumeTheme(ResumeThemeCustom); ok {
		t.Error("maxsus dizayn tayyor dizaynlar ro'yxatida bo'lmasligi kerak")
	}
}

func TestResumeLabelsFollowLanguage(t *testing.T) {
	g := newTestDOCX(t)
	r := SampleResume(ResumeThemeModern, nil)
	r.Lang = string(lang.Ru)
	path, err := g.BuildResume(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	doc := checkCVPackage(t, path, true)
	for _, want := range []string{"Опыт работы", "Образование", "Навыки", "Контакты"} {
		if !strings.Contains(doc, want) {
			t.Errorf("ruscha rezyumeda %q yo'q", want)
		}
	}
	if strings.Contains(doc, "Ish tajribasi") {
		t.Error("ruscha rezyumeda o'zbekcha sarlavha qolgan")
	}
}

func TestResumeOptionalSections(t *testing.T) {
	g := newTestDOCX(t)
	r := Resume{Theme: ResumeThemeClassic, Name: "Karimova Dilnoza", Phone: "+998 90 000 00 00"}
	path, err := g.BuildResume(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	doc := checkCVPackage(t, path, false)
	for _, absent := range []string{"Ish tajribasi", "Ko'nikmalar", "Sertifikatlar"} {
		if strings.Contains(doc, absent) {
			t.Errorf("bo'sh bo'lim %q chiqmasligi kerak", absent)
		}
	}
	if _, err := g.BuildResume(context.Background(), Resume{}); err == nil {
		t.Error("ismsiz rezyume rad etilishi kerak")
	}
	// Buzilgan rasm — rezyume rasmsiz yaratiladi.
	r = SampleResume(ResumeThemeModern, nil)
	r.Photo = []byte("rasm emas")
	path, err = g.BuildResume(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	checkCVPackage(t, path, false)
}

func TestResumeCustomSpec(t *testing.T) {
	g := newTestDOCX(t)
	for _, spec := range SampleResumeSpecs() {
		r := SampleResume(ResumeThemeCustom, &spec)
		path, err := g.BuildResume(context.Background(), r)
		if err != nil {
			t.Fatal(err)
		}
		checkCVPackage(t, path, true)
	}
	// AI noto'g'ri qiymat qaytarsa — standart qiymatlar, ranglar o'qiladigan qilinadi.
	st := resumeSpecStyle(&ResumeSpec{Layout: "tri-column", Heading: "BAR", Primary: "#FFFF00", Accent: "zzz", Panel: "#FFFFFF", HeadingFont: "Comic Sans"})
	if st.layout != design.ResumeLayoutSidebar || st.heading != design.ResumeHeadingBar || st.headFont != "Calibri" {
		t.Errorf("standart qiymatlar: %+v", st)
	}
	if contrast(st.primary, "FFFFFF") < 4.5 {
		t.Errorf("sariq rang oq qog'ozda o'qilmaydi: %s", st.primary)
	}
	if st.panelDark() || contrast(st.panelText(), st.panel) < 7 {
		t.Errorf("och panelda matn to'q bo'lishi kerak: panel %s, matn %s", st.panel, st.panelText())
	}
	dark := resumeSpecStyle(&ResumeSpec{Panel: "#0B2A43", Primary: "#0B2A43", Accent: "#0B2A43"})
	if !dark.panelDark() || dark.panelText() != "FFFFFF" || contrast(dark.panelAccent(), dark.panel) < 4.5 {
		t.Errorf("to'q panel ranglari: matn %s, urg'u %s", dark.panelText(), dark.panelAccent())
	}
}

func TestPhotoCrop(t *testing.T) {
	sq := SamplePhoto() // 480×640 (tik)
	p, err := newCVPhoto(sq, 3, 3, photoEllipse, "")
	if err != nil {
		t.Fatal(err)
	}
	// Tik rasm kvadratga: 25% balandlik kesiladi, asosan pastdan.
	if p.crop[0] != 0 || p.crop[2] != 0 || p.crop[1]+p.crop[3] != 25000 || p.crop[3] <= p.crop[1] {
		t.Errorf("kesish: %v", p.crop)
	}
	if !strings.Contains(p.inline(), `prst="ellipse"`) || !strings.Contains(p.inline(), `<a:srcRect`) {
		t.Error("doira shakli yoki kesish yozilmagan")
	}
	p, err = newCVPhoto(sq, 3, 4, photoRect, "")
	if err != nil || p.crop != [4]int{} {
		t.Errorf("3×4 rasm kesilmasligi kerak: %v, %v", p.crop, err)
	}
	if _, err := newCVPhoto([]byte("x"), 3, 4, photoRect, ""); err == nil {
		t.Error("buzilgan rasm rad etilishi kerak")
	}
}

func TestObjectiveBuild(t *testing.T) {
	g := newTestDOCX(t)
	o := SampleObjective()
	path, err := g.BuildObjective(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	doc := checkCVPackage(t, path, true)
	for _, want := range []string{"MA'LUMOTNOMA", "Aliyev Vali Karimovich", "Tug'ilgan yili:", "15.03.1995",
		"partiyasiz", "2017-y. Toshkent davlat iqtisodiyot universiteti (bakalavr)", "MEHNAT FAOLIYATI",
		"2013-2017 yy. –", "2021-y. – h.v. –", "Aliyev Vali Karimovichning yaqin qarindoshlari haqida",
		"Qarindoshligi", "Turmush o'rtog'i"} {
		if !strings.Contains(doc, xmlEscape(want)) {
			t.Errorf("obyektivkada %q yo'q", want)
		}
	}
	for _, tag := range []string{"<w:pageBreakBefore/>", "<w:tblHeader/>"} {
		if !strings.Contains(doc, tag) {
			t.Errorf("obyektivkada %s yo'q (qarindoshlar jadvali yangi sahifada, sarlavha qatori takrorlanadi)", tag)
		}
	}
	// Ilmiy daraja kiritilmagan — "yo'q".
	if !strings.Contains(doc, xmlEscape("yo'q")) {
		t.Error("bo'sh maydon «yo'q» deb yozilmagan")
	}

	// Rasmsiz va qarindoshlarsiz: rasm o'rnida ramka, ikkinchi sahifa yo'q.
	o.Photo, o.Data.Relatives = nil, nil
	o.Lang = string(lang.Ru)
	path, err = g.BuildObjective(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	doc = checkCVPackage(t, path, false)
	for _, want := range []string{"СПРАВКА", "фото 3×4", "беспартийный(ая)", "ТРУДОВАЯ ДЕЯТЕЛЬНОСТЬ", "2013-2017 гг. –"} {
		if !strings.Contains(doc, want) {
			t.Errorf("ruscha obyektivkada %q yo'q", want)
		}
	}
	if strings.Contains(doc, "<w:pageBreakBefore/>") {
		t.Error("qarindoshlarsiz obyektivkada ikkinchi sahifa bo'lmasligi kerak")
	}
	if _, err := g.BuildObjective(context.Background(), Objective{}); err == nil {
		t.Error("F.I.Sh. siz obyektivka rad etilishi kerak")
	}
}

func TestObjectivePeriod(t *testing.T) {
	uz, ru, en := lang.Get("uz").Labels.Obj, lang.Get("ru").Labels.Obj, lang.Get("en").Labels.Obj
	cases := []struct {
		w    cv.WorkLine
		l    lang.ObjLabels
		want string
	}{
		{cv.WorkLine{From: "2013", To: "2017"}, uz, "2013-2017 yy."},
		{cv.WorkLine{From: "2021", Present: true}, uz, "2021-y. – h.v."},
		{cv.WorkLine{From: "2019"}, uz, "2019-y."},
		{cv.WorkLine{From: "09.2018", To: "06.2020"}, uz, "09.2018 – 06.2020"},
		{cv.WorkLine{From: "09.2018", Present: true}, ru, "09.2018 – н.в."},
		{cv.WorkLine{From: "2013", To: "2017"}, ru, "2013-2017 гг."},
		{cv.WorkLine{From: "2021", Present: true}, en, "2021 – present"},
	}
	for _, c := range cases {
		if got := ObjectivePeriod(c.w, c.l); got != c.want {
			t.Errorf("%+v: %q, kutilgan %q", c.w, got, c.want)
		}
	}
}
