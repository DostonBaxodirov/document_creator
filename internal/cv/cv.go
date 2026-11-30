// Package cv — rezyume va obyektivka anketalari: foydalanuvchi bot orqali
// kiritgan ma'lumotlar modeli, ularni sessiyada saqlash (JSON) va
// foydalanuvchi yozgan matnni o'qish (parse.go).
//
// Paket Telegram, baza va AI ga bog'liq emas: bot ma'lumotlarni yig'adi,
// generation va generator ulardan tayyor .docx yaratadi.
//
// Obyektivkada bo'sh maydon "yo'q" (partiyaviylikda — "partiyasiz") degani:
// hujjatda bu qiymatlar hujjat tilida yoziladi (lang.ObjLabels).
package cv

import (
	"encoding/json"
	"strings"
)

// Ro'yxatlar chegaralari (bitta anketada).
const (
	MaxJobs      = 10 // rezyume: ish joylari
	MaxStudies   = 6  // rezyume: ta'lim
	MaxDetails   = 8  // rezyume: bitta ish joyidagi vazifa/natijalar
	MaxSkills    = 30 // rezyume: ko'nikmalar
	MaxLanguages = 12 // rezyume: tillar
	MaxCourses   = 15 // rezyume: sertifikat va kurslar
	MaxLinks     = 5  // rezyume: havolalar
	MaxGraduated = 6  // obyektivka: tamomlagan o'quv yurtlari
	MaxWork      = 40 // obyektivka: mehnat faoliyati qatorlari
	MaxRelatives = 20 // obyektivka: yaqin qarindoshlar

	// MaxLineRunes — bitta qator (bitta yozuv) uzunligi chegarasi.
	MaxLineRunes = 300
	// MaxTextRunes — erkin matn (o'zim haqimda) uzunligi chegarasi.
	MaxTextRunes = 800
)

// Resume — rezyume ma'lumotlari.
type Resume struct {
	Name     string   `json:"name,omitempty"`     // ism-familiya
	Position string   `json:"position,omitempty"` // maqsadli lavozim
	Phone    string   `json:"phone,omitempty"`
	Email    string   `json:"email,omitempty"`
	City     string   `json:"city,omitempty"`
	Links    []string `json:"links,omitempty"` // LinkedIn, GitHub, Telegram, portfolio
	// Summary — "O'zim haqimda" (bo'sh bo'lsa, AI ma'lumotlardan yozadi).
	Summary   string   `json:"summary,omitempty"`
	Jobs      []Job    `json:"jobs,omitempty"`
	Education []Study  `json:"education,omitempty"`
	Skills    []string `json:"skills,omitempty"`
	Languages []string `json:"languages,omitempty"` // "Ingliz tili — B2"
	Courses   []string `json:"courses,omitempty"`   // sertifikatlar va kurslar
	// Photo — rasmning Telegram file_id si (bo'sh — rasmsiz).
	Photo string `json:"photo,omitempty"`
	// Done — barcha savollarga javob berilgan (chala qolgan anketa qayta
	// foydalanishga taklif qilinmaydi).
	Done bool `json:"done,omitempty"`
}

// Job — rezyumedagi bitta ish joyi.
type Job struct {
	Position string   `json:"position"`
	Company  string   `json:"company,omitempty"`
	Period   string   `json:"period,omitempty"`  // "2022 – hozir"
	Details  []string `json:"details,omitempty"` // vazifa va natijalar
}

// Study — rezyumedagi bitta ta'lim yozuvi.
type Study struct {
	Institution string `json:"institution"`
	Degree      string `json:"degree,omitempty"` // yo'nalish va daraja
	Period      string `json:"period,omitempty"`
}

// Complete rezyumening majburiy maydonlari to'ldirilganini bildiradi
// (oldingi ma'lumotlardan qayta foydalanish mumkinmi).
func (r *Resume) Complete() bool {
	return r != nil && r.Done && r.Name != "" && r.Position != "" && r.Phone != ""
}

// Objective — obyektivka (ma'lumotnoma) ma'lumotlari. Bo'sh maydon — "yo'q"
// (Party bo'sh — "partiyasiz").
type Objective struct {
	Name string `json:"name,omitempty"` // familiya, ism, otasining ismi
	// Position — hozirgi ish joyi va lavozimi, qachondan (erkin matn:
	// "2021-yil 1-sentabrdan: «...» MChJ bosh buxgalteri"); bo'sh — ishlamaydi.
	Position    string       `json:"position,omitempty"`
	BirthDate   string       `json:"birth_date,omitempty"` // "15.03.1995"
	BirthPlace  string       `json:"birth_place,omitempty"`
	Nationality string       `json:"nationality,omitempty"`
	Party       string       `json:"party,omitempty"`
	Education   string       `json:"education,omitempty"` // ma'lumoti: oliy, o'rta maxsus ...
	Graduated   []Graduation `json:"graduated,omitempty"`
	Specialty   string       `json:"specialty,omitempty"`
	Degree      string       `json:"degree,omitempty"`    // ilmiy darajasi
	Title       string       `json:"title,omitempty"`     // ilmiy unvoni
	Languages   string       `json:"languages,omitempty"` // qaysi chet tillarini biladi
	Military    string       `json:"military,omitempty"`  // harbiy (maxsus) unvoni
	Awards      string       `json:"awards,omitempty"`    // davlat mukofotlari
	Deputy      string       `json:"deputy,omitempty"`    // saylanadigan organlar a'zoligi
	Work        []WorkLine   `json:"work,omitempty"`      // mehnat faoliyati
	Relatives   []Relative   `json:"relatives,omitempty"`
	Photo       string       `json:"photo,omitempty"` // 3x4 rasmning Telegram file_id si
	// Answered — ixtiyoriy savollar javob berilgani (bo'sh qiymat "yo'q"
	// degani bo'lgani uchun alohida belgilanadi): to'liqlikni tekshirishda.
	Answered bool `json:"answered,omitempty"`
}

// Complete obyektivkaning majburiy qismlari to'ldirilganini bildiradi.
func (o *Objective) Complete() bool {
	return o != nil && o.Answered && o.Name != "" && o.BirthDate != "" && len(o.Work) > 0
}

// Graduation — tamomlagan o'quv yurti: yili va nomi (yil topilmasa — bo'sh).
type Graduation struct {
	Year string `json:"year,omitempty"`
	Name string `json:"name"`
}

// WorkLine — mehnat faoliyatining bitta qatori: davr va matn. To bo'sh va
// Present false bo'lsa — bitta yil (yoki oy.yil).
type WorkLine struct {
	From    string `json:"from"`
	To      string `json:"to,omitempty"`
	Present bool   `json:"present,omitempty"` // hozirgi vaqtgacha
	Text    string `json:"text"`
}

// Relative — yaqin qarindosh (obyektivkaning ikkinchi sahifasidagi jadval qatori).
type Relative struct {
	Relation string `json:"relation"` // qarindoshligi: otasi, onasi ...
	Name     string `json:"name"`     // familiyasi, ismi va otasining ismi
	Birth    string `json:"birth"`    // tug'ilgan yili va joyi
	Work     string `json:"work"`     // ish joyi va lavozimi
	Address  string `json:"address"`  // turar joyi
}

// Form — sessiyada saqlanadigan anketalar. Rezyume va obyektivka alohida
// saqlanadi: buyurtma yetkazilgach ham qoladi — keyingi safar foydalanuvchi
// ma'lumotlarni qayta kiritmasdan boshqa dizaynda olishi mumkin.
type Form struct {
	Resume    *Resume    `json:"resume,omitempty"`
	Objective *Objective `json:"objective,omitempty"`
}

// Decode sessiyadagi JSON ni o'qiydi. Bo'sh yoki buzilgan qiymat — bo'sh anketa
// (sessiya ishlashda davom etadi, foydalanuvchi ma'lumotlarni qayta kiritadi).
func Decode(raw string) Form {
	var f Form
	if strings.TrimSpace(raw) == "" {
		return f
	}
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		return Form{}
	}
	return f
}

// Encode anketani sessiyada saqlash uchun JSON ga aylantiradi (bo'sh anketa —
// bo'sh satr).
func (f Form) Encode() string {
	if f.Resume == nil && f.Objective == nil {
		return ""
	}
	b, err := json.Marshal(f)
	if err != nil {
		return "" // faqat satr va ro'yxatlar — xato bo'lmaydi
	}
	return string(b)
}

// ResumeOrNew rezyumeni qaytaradi (yo'q bo'lsa — yangisini yaratadi).
func (f *Form) ResumeOrNew() *Resume {
	if f.Resume == nil {
		f.Resume = &Resume{}
	}
	return f.Resume
}

// ObjectiveOrNew obyektivkani qaytaradi (yo'q bo'lsa — yangisini yaratadi).
func (f *Form) ObjectiveOrNew() *Objective {
	if f.Objective == nil {
		f.Objective = &Objective{}
	}
	return f.Objective
}
