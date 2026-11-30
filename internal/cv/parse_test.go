package cv

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseWorkLine(t *testing.T) {
	cases := []struct {
		in   string
		want WorkLine
	}{
		{"2013-2017 yy. – Toshkent davlat iqtisodiyot universiteti talabasi",
			WorkLine{From: "2013", To: "2017", Text: "Toshkent davlat iqtisodiyot universiteti talabasi"}},
		{"2021-y. – h.v. – «Orient» MChJ bosh buxgalteri",
			WorkLine{From: "2021", Present: true, Text: "«Orient» MChJ bosh buxgalteri"}},
		{"2013 - 2017 TDIU talabasi", WorkLine{From: "2013", To: "2017", Text: "TDIU talabasi"}},
		{"2019 – Bank direktori", WorkLine{From: "2019", Text: "Bank direktori"}},
		{"2005- н.вр. – генеральный директор ООО «САТА аудит»",
			WorkLine{From: "2005", Present: true, Text: "генеральный директор ООО «САТА аудит»"}},
		{"1982-1989 гг. - студент политехнического института",
			WorkLine{From: "1982", To: "1989", Text: "студент политехнического института"}},
		{"09.2018 – 6/2020 – muhandis", WorkLine{From: "09.2018", To: "06.2020", Text: "muhandis"}},
		{"2021 yildan hozirgacha «X» MChJ direktori", WorkLine{From: "2021", Present: true, Text: "«X» MChJ direktori"}},
		{"- 2010-2012 йй. ҳарбий хизмат", WorkLine{From: "2010", To: "2012", Text: "ҳарбий хизмат"}},
	}
	for _, c := range cases {
		got, err := ParseWorkLine(c.in)
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q:\n got %+v\nwant %+v", c.in, got, c.want)
		}
	}
	for _, bad := range []string{"TDIU talabasi", "2017", "2013-2017", "hozir direktor"} {
		if _, err := ParseWorkLine(bad); err == nil {
			t.Errorf("%q rad etilishi kerak edi", bad)
		}
	}
}

func TestParseGraduation(t *testing.T) {
	cases := map[string]Graduation{
		"2017-y. Toshkent davlat iqtisodiyot universiteti": {Year: "2017", Name: "Toshkent davlat iqtisodiyot universiteti"},
		"1989 г. Ташкентский политехнический институт":     {Year: "1989", Name: "Ташкентский политехнический институт"},
		"TATU, 2022":      {Year: "2022", Name: "TATU"},
		"TATU (2022-yil)": {Year: "2022", Name: "TATU"},
		"Akademik litsey": {Name: "Akademik litsey"},
	}
	for in, want := range cases {
		got, err := ParseGraduation(in)
		if err != nil || got != want {
			t.Errorf("%q: got %+v, %v; want %+v", in, got, err, want)
		}
	}
}

func TestParseRelative(t *testing.T) {
	got, err := ParseRelative("otasi; Aliyev Karim Valiyevich; 1965-y., Toshkent sh.; «Orient» MChJ direktori; Toshkent sh., Chilonzor t.")
	want := Relative{Relation: "Otasi", Name: "Aliyev Karim Valiyevich", Birth: "1965-y., Toshkent sh.",
		Work: "«Orient» MChJ direktori", Address: "Toshkent sh., Chilonzor t."}
	if err != nil || got != want {
		t.Fatalf("got %+v, %v", got, err)
	}
	if got, err := ParseRelative("Onasi | Aliyeva Dilnoza | 1968, Toshkent | Uy bekasi | Toshkent sh.;"); err != nil || got.Address != "Toshkent sh.;" && got.Address != "Toshkent sh." {
		t.Errorf("«|» bilan: %+v, %v", got, err)
	}
	if _, err := ParseRelative("Otasi; Aliyev Karim; 1965"); err == nil || !strings.Contains(err.Error(), "5 ta kerak") {
		t.Errorf("kam qism: %v", err)
	}
	if _, err := ParseRelative("Otasi; ; 1965; direktor; Toshkent"); err == nil {
		t.Error("bo'sh qism rad etilishi kerak")
	}
}

func TestParseDate(t *testing.T) {
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	for _, in := range []string{"15.03.1995", "15/03/1995", "1995-03-15", "15.03.1995 y.", "15.3.1995", "15.03.1995-yil", "15 03 1995"} {
		if got, err := ParseDate(in, now); err != nil || got != "15.03.1995" {
			t.Errorf("%q: %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"1995", "31.02.1995", "15.03.2030", "01.01.1900", "kecha"} {
		if _, err := ParseDate(bad, now); err == nil {
			t.Errorf("%q rad etilishi kerak edi", bad)
		}
	}
}

func TestParseJob(t *testing.T) {
	want := Job{Position: "Frontend dasturchi", Company: "«Uzum Market» MChJ", Period: "2022 – hozir",
		Details: []string{"To'lov sahifasini yaratdim, konversiya 15% oshdi", "Ustozlik qildim"}}
	inputs := []string{
		"Frontend dasturchi\n«Uzum Market» MChJ\n2022-hozir\n- To'lov sahifasini yaratdim, konversiya 15% oshdi\n• Ustozlik qildim",
		"Frontend dasturchi | «Uzum Market» MChJ | 2022 - hozir\nTo'lov sahifasini yaratdim, konversiya 15% oshdi\nUstozlik qildim",
		"Frontend dasturchi; «Uzum Market» MChJ; 2022 – hozir\n1. To'lov sahifasini yaratdim, konversiya 15% oshdi\n2) Ustozlik qildim",
		"Frontend dasturchi\n2022 – hozir\n«Uzum Market» MChJ\nTo'lov sahifasini yaratdim, konversiya 15% oshdi\nUstozlik qildim",
	}
	for _, in := range inputs {
		got, err := ParseJob(in)
		if err != nil {
			t.Errorf("%q: %v", in, err)
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q:\n got %+v\nwant %+v", in, got, want)
		}
	}
	if got, err := ParseJob("Sotuvchi, «Korzinka», Toshkent filiali, 2019-2021"); err != nil ||
		got.Company != "«Korzinka», Toshkent filiali" || got.Period != "2019 – 2021" {
		t.Errorf("vergulli qator: %+v, %v", got, err)
	}
	for _, bad := range []string{"Dasturchi", "Dasturchi\nUzum", ""} {
		if _, err := ParseJob(bad); err == nil {
			t.Errorf("%q rad etilishi kerak edi", bad)
		}
	}
}

func TestParseStudy(t *testing.T) {
	want := Study{Institution: "TATU", Degree: "Dasturiy injiniring, bakalavr", Period: "2018 – 2022"}
	for _, in := range []string{
		"TATU\nDasturiy injiniring, bakalavr\n2018-2022",
		"TATU | Dasturiy injiniring, bakalavr | 2018 – 2022",
		"TATU\n2018 - 2022\nDasturiy injiniring, bakalavr",
	} {
		if got, err := ParseStudy(in); err != nil || got != want {
			t.Errorf("%q: %+v, %v", in, got, err)
		}
	}
	if got, err := ParseStudy("1-maktab"); err != nil || got.Institution != "1-maktab" {
		t.Errorf("faqat nom: %+v, %v", got, err)
	}
}

func TestNormalizePhone(t *testing.T) {
	for in, want := range map[string]string{
		"901234567":           "+998 90 123 45 67",
		"+998901234567":       "+998 90 123 45 67",
		"+998 (90) 123-45-67": "+998 90 123 45 67",
		"+7 916 123 45 67":    "+79161234567",
	} {
		if got, err := NormalizePhone(in); err != nil || got != want {
			t.Errorf("%q: %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"12345", "telefon", "+998 90 12a"} {
		if _, err := NormalizePhone(bad); err == nil {
			t.Errorf("%q rad etilishi kerak edi", bad)
		}
	}
}

func TestListsAndMisc(t *testing.T) {
	if got := SplitList("Go, SQL;\nDocker • Go\n- Git"); !reflect.DeepEqual(got, []string{"Go", "SQL", "Docker", "Git"}) {
		t.Errorf("SplitList = %q", got)
	}
	if got := SplitLines("IELTS 7.0, 2024\nGoogle Data Analytics; Coursera SQL"); !reflect.DeepEqual(got,
		[]string{"IELTS 7.0, 2024", "Google Data Analytics", "Coursera SQL"}) {
		t.Errorf("SplitLines = %q", got)
	}
	if got, err := ParseLinks("https://linkedin.com/in/vali/ github.com/vali"); err != nil ||
		!reflect.DeepEqual(got, []string{"linkedin.com/in/vali", "github.com/vali"}) {
		t.Errorf("ParseLinks = %q, %v", got, err)
	}
	if _, err := ParseEmail("vali@gmail"); err == nil {
		t.Error("noto'g'ri email qabul qilindi")
	}
	if got := Initials("Aliyev Vali Karimovich"); got != "AV" {
		t.Errorf("Initials = %q", got)
	}
	if got := Initials("Алиев Вали"); got != "АВ" {
		t.Errorf("Initials (kirill) = %q", got)
	}
	for _, p := range []string{"h.v.", "Hozirgacha", "н.в.", "по настоящее время", "present", "ҳ.в."} {
		if !IsPresent(p) {
			t.Errorf("IsPresent(%q) = false", p)
		}
	}
}

func TestFormEncodeDecode(t *testing.T) {
	if got := (Form{}).Encode(); got != "" {
		t.Errorf("bo'sh anketa = %q", got)
	}
	f := Form{Resume: &Resume{Name: "Aliyev Vali", Jobs: []Job{{Position: "Dasturchi", Company: "Uzum", Period: "2022 – hozir"}}}}
	back := Decode(f.Encode())
	if !reflect.DeepEqual(back, f) {
		t.Errorf("qaytib o'qilgan anketa farq qiladi: %+v", back)
	}
	if got := Decode("{buzilgan"); got.Resume != nil || got.Objective != nil {
		t.Errorf("buzilgan JSON bo'sh anketa berishi kerak: %+v", got)
	}
	if (&Resume{Name: "A", Position: "B", Done: true}).Complete() {
		t.Error("telefonsiz rezyume to'liq emas")
	}
	if (&Resume{Name: "A", Position: "B", Phone: "+998"}).Complete() {
		t.Error("chala qolgan rezyume to'liq emas")
	}
	if !(&Resume{Name: "A", Position: "B", Phone: "+998", Done: true}).Complete() {
		t.Error("rezyume to'liq bo'lishi kerak")
	}
	o := &Objective{Name: "A", BirthDate: "01.01.2000", Work: []WorkLine{{From: "2020", Text: "x"}}}
	if o.Complete() {
		t.Error("javob berilmagan obyektivka to'liq emas")
	}
	o.Answered = true
	if !o.Complete() {
		t.Error("obyektivka to'liq bo'lishi kerak")
	}
}
