package cv

// parse.go — foydalanuvchi bot orqali yozgan matnni anketa maydonlariga
// aylantirish. O'qishda iloji boricha bag'rikenglik qilinadi (turli chiziqcha,
// "yy." / "гг." qo'shimchalari, "hozirgacha" / "н.в." ...); tushunib bo'lmasa —
// foydalanuvchiga ko'rsatiladigan o'zbekcha xato qaytariladi.

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"telegram-presentation-bot/internal/textutil"
)

// Clean bo'sh joylarni siqadi va apostroflarni bir xil ko'rinishga keltirmaydi
// (foydalanuvchi yozganicha qoladi) — faqat chetdagi bo'shliqlar va ketma-ket
// probellar olib tashlanadi.
func Clean(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// Line bitta qatorli qiymatni tekshiradi: bo'sh emas, kamida bitta harf yoki
// raqam bor va MaxLineRunes dan uzun emas.
func Line(s, field string) (string, error) {
	v := Clean(s)
	switch {
	case v == "":
		return "", fmt.Errorf("%s bo'sh bo'lmasligi kerak.", field)
	case utf8.RuneCountInString(v) > MaxLineRunes:
		return "", fmt.Errorf("%s juda uzun (ko'pi bilan %d ta belgi).", field, MaxLineRunes)
	case !hasAlnum(v):
		return "", fmt.Errorf("%s harf yoki raqamlardan iborat bo'lishi kerak.", field)
	}
	return v, nil
}

func hasAlnum(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

// Lines matnni bo'sh bo'lmagan qatorlarga ajratadi (har biri Clean qilinadi).
func Lines(text string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		if l = Clean(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// bulletPrefix — qator boshidagi ro'yxat belgilari: "- ", "• ", "1. ", "2) ".
var bulletPrefix = regexp.MustCompile(`^(?:[-–—•*·▪●◦✓✔➤>]+|\d{1,2}[.)])\s*`)

// stripBullet qator boshidagi ro'yxat belgisini olib tashlaydi.
func stripBullet(s string) string {
	return strings.TrimSpace(bulletPrefix.ReplaceAllString(s, ""))
}

// SplitList vergul, nuqtali vergul yoki yangi qator bilan ajratilgan
// ro'yxatni o'qiydi: bo'sh va takrorlangan qiymatlar tashlab yuboriladi.
func SplitList(text string) []string {
	f := func(r rune) bool { return r == ',' || r == ';' || r == '\n' || r == '•' || r == '|' }
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.FieldsFunc(text, f) {
		v := stripBullet(Clean(part))
		key := strings.ToLower(v)
		if v == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, v)
	}
	return out
}

// SplitLines yangi qator yoki nuqtali vergul bilan ajratilgan yozuvlarni
// o'qiydi (vergul yozuv ichida qolishi mumkin: "IELTS 7.0, 2024").
func SplitLines(text string) []string {
	var out []string
	for _, l := range Lines(text) {
		for _, part := range strings.Split(l, ";") {
			if v := stripBullet(Clean(part)); v != "" {
				out = append(out, v)
			}
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Sanalar va davrlar
// ---------------------------------------------------------------------------

// presentWords — "hozirgi vaqtgacha" ma'nosidagi so'zlar (kichik harflarda,
// nuqta va bo'shliqlarsiz solishtiriladi).
var presentWords = []string{
	"hv", "hozir", "hozirgacha", "hozirgivaqtgacha", "hozirgikungacha", "hozirgivaqt", "shuvaqtgacha",
	"ҳв", "хв", "ҳозир", "ҳозиргача", "ҳозиргивақтгача", "ҳозиргикунгача",
	"нв", "понв", "нвр", "понвр", "настоящеевремя", "понастоящеевремя", "наствремя", "понаствр", "наствр", "сейчас", "посейдень",
	"present", "now", "current", "tillnow", "todate", "tilldate",
}

// IsPresent so'z "hozirgi vaqtgacha" ma'nosida ekanini bildiradi.
func IsPresent(s string) bool {
	key := strings.Map(func(r rune) rune {
		if r == '.' || r == ' ' || r == '/' || r == '-' || r == '\'' || r == '’' || r == 'ʻ' || r == 'ʼ' || r == '‘' {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
	for _, w := range presentWords {
		if key == w {
			return true
		}
	}
	return false
}

const (
	// yearRe — yil yoki oy.yil: "2017", "09.2017", "9/2017".
	yearRe = `(?:\d{1,2}[./])?(?:19|20)\d{2}`
	// yearSuffix — yildan keyingi qo'shimchalar: "-y.", "yil", "yy.", "гг.", "йил".
	yearSuffix = `(?:\s*-?\s*(?:yillar|yildan|yilgacha|yil|yy|y|йиллар|йилдан|йилгача|йил|йй|й|годы|года|год|гг|г|yrs?)\.?)?`
	// dashRe — davr chegaralari orasidagi ajratuvchi.
	dashRe = `\s*(?:[-–—]+|gacha|по|to|until|dan)\s*`
)

var (
	// workLineRe — mehnat faoliyati qatori: davr va matn.
	workLineRe = regexp.MustCompile(`(?i)^\s*(?:с\s*|from\s+)?(` + yearRe + `)` + yearSuffix +
		`(?:` + dashRe + `(` + yearRe + `|[^\d\s–—-][^–—-]{0,30}?)` + yearSuffix + `)?` +
		`\s*[-–—:.,]?\s+(.+)$`)
	// gradLeadRe — "2017-y. Toshkent davlat universiteti".
	gradLeadRe = regexp.MustCompile(`(?i)^\s*((?:19|20)\d{2})` + yearSuffix + `\s*[-–—:.,]?\s*(.+)$`)
	// gradTailRe — "Toshkent davlat universiteti, 2017-y." yoki "(2017)".
	gradTailRe = regexp.MustCompile(`(?i)^(.+?)[\s,(–—-]+((?:19|20)\d{2})` + yearSuffix + `\)?\.?\s*$`)
	// anyYearRe — matnda yil bor-yo'qligini tekshirish uchun.
	anyYearRe = regexp.MustCompile(`(?:19|20)\d{2}`)
)

// errWorkLine — mehnat faoliyati qatorini o'qib bo'lmaganda.
const workLineHelp = "Har bir qator yillardan boshlansin, masalan:\n" +
	"2013-2017 yy. – Toshkent davlat iqtisodiyot universiteti talabasi\n" +
	"2021-y. – h.v. – «Orient» MChJ bosh buxgalteri"

// ParseWorkLine mehnat faoliyatining bitta qatorini o'qiydi:
// "2013-2017 yy. – TDIU talabasi", "2021 – h.v. «X» MChJ direktori",
// "09.2018 – 06.2020 – ...".
func ParseWorkLine(line string) (WorkLine, error) {
	line = Clean(stripBulletKeepYear(line))
	if utf8.RuneCountInString(line) > MaxLineRunes {
		return WorkLine{}, fmt.Errorf("Qator juda uzun (ko'pi bilan %d ta belgi): %s", MaxLineRunes, textutil.Truncate(line, 40))
	}
	m := workLineRe.FindStringSubmatch(line)
	if m == nil {
		return WorkLine{}, fmt.Errorf("«%s» qatorini tushunmadim. %s", textutil.Truncate(line, 60), workLineHelp)
	}
	w := WorkLine{From: normalizeYear(m[1]), Text: cleanWorkText(m[3])}
	if to := strings.TrimSpace(m[2]); to != "" {
		switch {
		case anyYearRe.MatchString(to):
			w.To = normalizeYear(to)
		case IsPresent(to):
			w.Present = true
		default:
			// Ikkinchi qism davr emas — u matnning boshi ("2019 – Bank direktori").
			w.Text = cleanWorkText(to + " " + m[3])
		}
	}
	if w.To == "" && !w.Present {
		// "2021 yildan hozirgacha «X» direktori": "hozirgacha" matn boshida qolgan.
		w.Present, w.Text = cutPresent(w.Text)
	}
	if w.Text == "" || !hasLetter(w.Text) {
		return WorkLine{}, fmt.Errorf("«%s» qatorida lavozim va ish joyi yozilmagan. %s", textutil.Truncate(line, 60), workLineHelp)
	}
	return w, nil
}

// cutPresent matn boshidagi "hozirgacha", "по н.в.", "hozirgi vaqtgacha"
// kabi so'zlarni (1–3 so'z) ajratib oladi.
func cutPresent(text string) (bool, string) {
	words := strings.Fields(text)
	for n := min(3, len(words)-1); n >= 1; n-- {
		if IsPresent(strings.Join(words[:n], " ")) {
			return true, cleanWorkText(strings.Join(words[n:], " "))
		}
	}
	return false, text
}

// leadingYearRe — qator boshidagi yil yoki oy.yil ("2017", "09.2018").
var leadingYearRe = regexp.MustCompile(`^` + yearRe)

// stripBulletKeepYear ro'yxat belgisini olib tashlaydi, lekin yil bilan
// boshlangan qatorga tegmaydi ("2017." yoki "09.2018" raqamli ro'yxat emas).
func stripBulletKeepYear(s string) string {
	t := strings.TrimSpace(s)
	if leadingYearRe.MatchString(t) {
		return t
	}
	return stripBullet(t)
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// cleanWorkText matn boshidagi ajratuvchilarni olib tashlaydi.
func cleanWorkText(s string) string {
	return strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(s), "-–—:.,"))
}

// normalizeYear "9/2017" → "09.2017", "2017" → "2017".
func normalizeYear(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "./"); i > 0 {
		mon, year := s[:i], s[i+1:]
		if len(mon) == 1 {
			mon = "0" + mon
		}
		return mon + "." + year
	}
	return s
}

// ParseGraduation tamomlagan o'quv yurti qatorini o'qiydi: "2017-y. TDIU",
// "TDIU, 2017". Yil topilmasa, butun qator nom sifatida olinadi.
func ParseGraduation(line string) (Graduation, error) {
	line = Clean(stripBulletKeepYear(line))
	if _, err := Line(line, "O'quv yurti"); err != nil {
		return Graduation{}, err
	}
	if m := gradLeadRe.FindStringSubmatch(line); m != nil && hasLetter(m[2]) {
		return Graduation{Year: m[1], Name: cleanWorkText(m[2])}, nil
	}
	if m := gradTailRe.FindStringSubmatch(line); m != nil && hasLetter(m[1]) {
		return Graduation{Year: m[2], Name: strings.TrimRight(strings.TrimSpace(m[1]), ",;–—-")}, nil
	}
	return Graduation{Name: line}, nil
}

// relativeHelp — qarindosh qatori namunasi.
const relativeHelp = "Har bir qarindoshni alohida qatorda, 5 qismni «;» bilan ajratib yozing:\n" +
	"qarindoshligi; F.I.Sh.; tug'ilgan yili va joyi; ish joyi va lavozimi; turar joyi\n\n" +
	"Masalan:\nOtasi; Aliyev Karim Valiyevich; 1965-y., Toshkent sh.; «Orient» MChJ direktori; Toshkent sh., Chilonzor t."

// ParseRelative qarindosh qatorini o'qiydi: 5 qism «;» yoki «|» bilan ajratilgan.
func ParseRelative(line string) (Relative, error) {
	line = Clean(stripBullet(line))
	sep := ";"
	if strings.Count(line, "|") > strings.Count(line, ";") {
		sep = "|"
	}
	parts := strings.Split(line, sep)
	for i := range parts {
		parts[i] = Clean(parts[i])
	}
	// Oxiridagi ortiqcha ajratuvchi: "...; Toshkent sh.;"
	for len(parts) > 5 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	if len(parts) != 5 {
		return Relative{}, fmt.Errorf("«%s» qatorida %d ta qism bor, 5 ta kerak. %s", textutil.Truncate(line, 60), len(parts), relativeHelp)
	}
	for i, p := range parts {
		if p == "" {
			return Relative{}, fmt.Errorf("«%s» qatorida %d-qism bo'sh. %s", textutil.Truncate(line, 60), i+1, relativeHelp)
		}
		if utf8.RuneCountInString(p) > 150 {
			return Relative{}, fmt.Errorf("«%s» qatorida %d-qism juda uzun (ko'pi bilan 150 ta belgi).", textutil.Truncate(line, 40), i+1)
		}
	}
	return Relative{Relation: capitalize(parts[0]), Name: parts[1], Birth: parts[2], Work: parts[3], Address: parts[4]}, nil
}

// capitalize birinchi harfni bosh harfga aylantiradi ("otasi" → "Otasi").
func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

// dateSuffixRe — sanadan keyingi "y.", "-yil", "г." qo'shimchalari.
var dateSuffixRe = regexp.MustCompile(`(?i)[\s.-]*(?:yil|y|йил|й|года|год|г)\.?\s*$`)

// ParseDate tug'ilgan sanani o'qiydi: "15.03.1995", "15/03/1995",
// "1995-03-15", "15.03.1995-yil" → "15.03.1995".
func ParseDate(s string, now time.Time) (string, error) {
	v := dateSuffixRe.ReplaceAllString(strings.TrimSpace(s), "")
	v = strings.Join(strings.FieldsFunc(v, func(r rune) bool { return r == '/' || r == '-' || r == ' ' || r == '.' }), ".")
	var t time.Time
	var err error
	for _, layout := range []string{"02.01.2006", "2.1.2006", "2006.01.02", "2006.1.2"} {
		if t, err = time.Parse(layout, v); err == nil {
			break
		}
	}
	if err != nil {
		return "", errors.New("Sanani kun.oy.yil ko'rinishida yozing, masalan: 15.03.1995")
	}
	if y := t.Year(); y < 1920 || t.After(now) {
		return "", errors.New("Sana noto'g'ri. Kun.oy.yil ko'rinishida yozing, masalan: 15.03.1995")
	}
	return t.Format("02.01.2006"), nil
}

// ---------------------------------------------------------------------------
// Rezyume
// ---------------------------------------------------------------------------

// looksLikePeriod qator davr (sanalar) ekanini taxmin qiladi: yil bor va
// harflar kam ("2022 – hozir", "2018–2022", "sentabr 2020 – may 2022").
func looksLikePeriod(s string) bool {
	if IsPresent(s) {
		return true
	}
	if !anyYearRe.MatchString(s) {
		return false
	}
	return utf8.RuneCountInString(s) <= 40
}

// periodDashRe — davr ichidagi chiziqcha (atrofidagi bo'shliqlar bilan).
var periodDashRe = regexp.MustCompile(`\s*[-–—]+\s*`)

// NormalizePeriod davr ichidagi chiziqchani bir xil ko'rinishga keltiradi:
// "2022-hozir" → "2022 – hozir", "2018 - 2022" → "2018 – 2022".
func NormalizePeriod(s string) string {
	return periodDashRe.ReplaceAllString(Clean(s), " – ")
}

// jobHelp — ish joyi yozuvi namunasi.
const jobHelp = "Har bir ish joyini alohida xabarda yuboring:\n" +
	"1-qator — lavozim, 2-qator — kompaniya, 3-qator — davr, keyingi qatorlar — vazifa va natijalar.\n\n" +
	"Masalan:\nFrontend dasturchi\n«Uzum Market» MChJ\n2022 – hozir\nTo'lov sahifasini yaratdim, konversiya 15% oshdi\n3 nafar yosh dasturchiga ustozlik qildim"

// splitHead birinchi qatorni «|» yoki «;» (bo'lmasa — vergul, agar oxirgi
// qism davr bo'lsa) bo'yicha qismlarga ajratadi.
func splitHead(line string) []string {
	for _, sep := range []string{"|", ";"} {
		if strings.Contains(line, sep) {
			return trimAll(strings.Split(line, sep))
		}
	}
	parts := trimAll(strings.Split(line, ","))
	if len(parts) >= 3 && looksLikePeriod(parts[len(parts)-1]) {
		head := strings.Join(parts[1:len(parts)-1], ", ")
		return []string{parts[0], head, parts[len(parts)-1]}
	}
	return []string{line}
}

func trimAll(parts []string) []string {
	out := parts[:0]
	for _, p := range parts {
		if p = Clean(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ParseJob bitta ish joyi yozuvini o'qiydi (bir xabar — bir ish joyi):
//
//	Frontend dasturchi
//	«Uzum Market» MChJ
//	2022 – hozir
//	- To'lov sahifasini yaratdim
//
// yoki birinchi qatorda «|» / «;» bilan: "Frontend dasturchi | Uzum | 2022 – hozir".
func ParseJob(text string) (Job, error) {
	lines := Lines(text)
	if len(lines) == 0 {
		return Job{}, errors.New(jobHelp)
	}
	var j Job
	rest := lines[1:]
	if head := splitHead(lines[0]); len(head) > 1 {
		j.Position, j.Company = head[0], head[1]
		if len(head) > 2 {
			j.Period = strings.Join(head[2:], " ")
		}
	} else {
		j.Position = lines[0]
		if len(rest) > 0 {
			j.Company, rest = rest[0], rest[1:]
		}
	}
	if j.Period == "" && len(rest) > 0 && looksLikePeriod(rest[0]) {
		j.Period, rest = rest[0], rest[1:]
	}
	// Davr kompaniya o'rnida yozilgan bo'lsa ("Dasturchi\n2022 – hozir\nUzum").
	if j.Period == "" && looksLikePeriod(j.Company) && len(rest) > 0 {
		j.Period, j.Company, rest = j.Company, rest[0], rest[1:]
	}
	j.Position = stripBullet(j.Position)
	switch {
	case j.Position == "" || j.Company == "":
		return Job{}, errors.New("Lavozim va kompaniya nomini alohida qatorlarda yozing.\n\n" + jobHelp)
	case j.Period == "":
		return Job{}, errors.New("Qachondan qachongacha ishlaganingizni ham yozing (masalan: 2022 – hozir).\n\n" + jobHelp)
	}
	for _, f := range []*string{&j.Position, &j.Company, &j.Period} {
		v, err := Line(*f, "Ish joyi")
		if err != nil {
			return Job{}, err
		}
		*f = v
	}
	j.Period = NormalizePeriod(j.Period)
	for _, l := range rest {
		if d := stripBullet(l); d != "" {
			if utf8.RuneCountInString(d) > MaxLineRunes {
				return Job{}, fmt.Errorf("Vazifa qatori juda uzun (ko'pi bilan %d ta belgi).", MaxLineRunes)
			}
			if len(j.Details) == MaxDetails {
				return Job{}, fmt.Errorf("Bitta ish joyiga ko'pi bilan %d ta vazifa yozing.", MaxDetails)
			}
			j.Details = append(j.Details, d)
		}
	}
	return j, nil
}

// studyHelp — ta'lim yozuvi namunasi.
const studyHelp = "Har bir o'quv yurtini alohida xabarda yuboring:\n" +
	"1-qator — o'quv yurti, 2-qator — yo'nalish va daraja, 3-qator — o'qish yillari.\n\n" +
	"Masalan:\nToshkent axborot texnologiyalari universiteti\nDasturiy injiniring, bakalavr\n2018 – 2022"

// ParseStudy bitta ta'lim yozuvini o'qiydi (bir xabar — bir o'quv yurti).
func ParseStudy(text string) (Study, error) {
	lines := Lines(text)
	if len(lines) == 0 {
		return Study{}, errors.New(studyHelp)
	}
	var s Study
	parts := splitHead(lines[0])
	if len(parts) > 1 {
		s.Institution = parts[0]
		if len(parts) > 2 {
			s.Degree, s.Period = parts[1], strings.Join(parts[2:], " ")
		} else if looksLikePeriod(parts[1]) {
			s.Period = parts[1]
		} else {
			s.Degree = parts[1]
		}
		lines = lines[1:]
	} else {
		s.Institution, lines = lines[0], lines[1:]
	}
	for _, l := range lines {
		switch {
		case s.Period == "" && looksLikePeriod(l):
			s.Period = l
		case s.Degree == "":
			s.Degree = l
		default:
			s.Degree += ", " + l
		}
	}
	for _, f := range []*string{&s.Institution, &s.Degree, &s.Period} {
		if *f == "" {
			continue
		}
		v, err := Line(*f, "Ta'lim")
		if err != nil {
			return Study{}, err
		}
		*f = v
	}
	if s.Institution == "" {
		return Study{}, errors.New(studyHelp)
	}
	s.Period = NormalizePeriod(s.Period)
	return s, nil
}

// phoneDigitsMin / phoneDigitsMax — telefon raqamidagi raqamlar soni chegaralari.
const (
	phoneDigitsMin = 7
	phoneDigitsMax = 15
)

// NormalizePhone telefon raqamini tekshiradi va chiroyli ko'rinishga
// keltiradi: "901234567" → "+998 90 123 45 67", "+998901234567" → shunday.
func NormalizePhone(s string) (string, error) {
	v := strings.TrimSpace(s)
	for _, r := range v {
		if !unicode.IsDigit(r) && !strings.ContainsRune("+ ()-.", r) {
			return "", errors.New("Telefon raqamini faqat raqamlar bilan yozing, masalan: +998 90 123 45 67")
		}
	}
	d := textutil.Digits(v)
	switch {
	case len(d) == 9:
		d = "998" + d
	case len(d) < phoneDigitsMin || len(d) > phoneDigitsMax:
		return "", errors.New("Telefon raqami noto'g'ri. Masalan: +998 90 123 45 67")
	}
	if len(d) == 12 && strings.HasPrefix(d, "998") {
		return fmt.Sprintf("+998 %s %s %s %s", d[3:5], d[5:8], d[8:10], d[10:12]), nil
	}
	return "+" + d, nil
}

var emailRe = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)

// ParseEmail elektron pochtani tekshiradi.
func ParseEmail(s string) (string, error) {
	v := strings.TrimSpace(s)
	if !emailRe.MatchString(v) || len(v) > 100 {
		return "", errors.New("Elektron pochta noto'g'ri. Masalan: vali.aliyev@gmail.com")
	}
	return v, nil
}

// ParseLinks havolalarni o'qiydi (har biri alohida qatorda yoki vergul bilan).
func ParseLinks(text string) ([]string, error) {
	var out []string
	for _, l := range SplitList(strings.ReplaceAll(text, " ", "\n")) {
		l = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(l, "https://"), "http://"), "/")
		l = strings.TrimPrefix(l, "www.")
		if l == "" {
			continue
		}
		if utf8.RuneCountInString(l) > 120 {
			return nil, errors.New("Havola juda uzun (ko'pi bilan 120 ta belgi).")
		}
		out = append(out, l)
	}
	if len(out) > MaxLinks {
		return nil, fmt.Errorf("Ko'pi bilan %d ta havola yozing.", MaxLinks)
	}
	if len(out) == 0 {
		return nil, errors.New("Havolani yozing, masalan: linkedin.com/in/valialiyev")
	}
	return out, nil
}

// ParseItems ro'yxat qiymatlarini tekshiradi: har biri maxRunes dan uzun
// emas, soni max dan oshmaydi.
func ParseItems(items []string, field string, max, maxRunes int) ([]string, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%s ro'yxati bo'sh.", field)
	}
	if len(items) > max {
		return nil, fmt.Errorf("%s: ko'pi bilan %d ta yozing.", field, max)
	}
	for _, it := range items {
		if utf8.RuneCountInString(it) > maxRunes {
			return nil, fmt.Errorf("%s: «%s» juda uzun (ko'pi bilan %d ta belgi).", field, textutil.Truncate(it, 30), maxRunes)
		}
	}
	return items, nil
}

// Initials ism-familiyaning bosh harflari (ko'pi bilan 2 ta): "Aliyev Vali" → "AV".
func Initials(name string) string {
	var out []rune
	for _, w := range strings.Fields(name) {
		if r, _ := utf8.DecodeRuneInString(w); unicode.IsLetter(r) {
			out = append(out, unicode.ToUpper(r))
		}
		if len(out) == 2 {
			break
		}
	}
	return string(out)
}
