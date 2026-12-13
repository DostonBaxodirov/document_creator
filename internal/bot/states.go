package bot

import (
	"fmt"
	"html"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/config"
	"telegram-presentation-bot/internal/generation"
	"telegram-presentation-bot/internal/lang"
	"telegram-presentation-bot/internal/storage"
	"telegram-presentation-bot/internal/textutil"
)

// State — foydalanuvchining FSM (Finite State Machine) dagi holati.
// Qiymatlar bazada saqlanadi, shuning uchun ularni o'zgartirmang.
type State string

const (
	StateIdle         State = "idle"               // hech narsa kutilmayapti
	StateWorkType     State = "await_work_type"    // ish turi tanlanishi kutilmoqda (inline tugmalar)
	StateLanguage     State = "await_language"     // ish tili tanlanishi kutilmoqda (inline tugmalar)
	StateTopic        State = "await_topic"        // mavzu
	StateVolume       State = "await_volume"       // hajm: slaydlar (taqdimot) yoki sahifalar (hujjat) soni
	StatePhotos       State = "await_photos"       // taqdimot: rasmli yoki rasmsiz (oddiy) — inline tugmalar (photos.go)
	StateDesign       State = "await_design"       // taqdimot yoki Word ish dizayni tanlanishi kutilmoqda (inline tugmalar)
	StateTariff       State = "await_tariff"       // AI maxsus dizayn tarifi tanlanishi kutilmoqda (inline tugmalar)
	StateStudent      State = "await_student"      // talabaning F.I.Sh.
	StateUniversity   State = "await_university"   // universitet nomi
	StateTeacher      State = "await_teacher"      // tekshiruvchi (o'qituvchi) F.I.Sh.
	StateRequirements State = "await_requirements" // qo'shimcha talablar (ixtiyoriy)
	StateReferences   State = "await_references"   // taqdimot: foydalanilgan adabiyotlar kerakmi (ha/yo'q)
	StateGlossary     State = "await_glossary"     // taqdimot: izohli lug'at kerakmi va qaysi tilda — inline tugmalar (glossary.go)
	StateConfirm      State = "await_confirm"      // yig'ilgan ma'lumotlarni tasdiqlash
	StatePayment      State = "await_payment"      // to'lov cheki (rasm) kutilmoqda
	StateReview       State = "payment_review"     // chek tekshirilmoqda (AI yoki admin)
	StateGenerating   State = "generating"         // AI + fayl (PPTX/DOCX) generatsiyasi ketmoqda
	StateFeedback     State = "await_feedback"     // fikr-mulohaza yoki adminga murojaat matni kutilmoqda (feedback.go)
)

// FSM ketma-ketligi:
//
//	/start → WorkType → Language → Topic → Volume → [Photos] → [Design → [Tariff]] → Student → University → Teacher → Requirements → [References] → [Glossary] → Confirm → Generating → Idle
//
// Photos (rasmli yoki rasmsiz taqdimot; dizaynlar galereyasi shu bo'yicha
// filtrlanadi) — faqat taqdimotda va rasm xizmati ulangan bo'lsa (photos.go).
// Tariff qadami faqat "✨ Maxsus dizayn" tanlanganda (custom.go), References
// (foydalanilgan adabiyotlar slaydi kerakmi) — faqat taqdimotda, Glossary
// (izohli lug'at kerakmi va qaysi tilda) — faqat o'zbekchadan boshqa tildagi
// taqdimotda (glossary.go).
//
// To'lov yoqilgan bo'lsa (bepul urinishlar hozircha o'chirilgan), tasdiqlashdan keyin:
//
//	Confirm → Payment (chek kutiladi) → Review (AI/admin tekshiradi) → Generating
//
// Design qadami faqat taqdimot uchun. Matnli qadamlar (Topic..Requirements)
// quyidagi `steps` jadvalida tavsiflangan; WorkType, Language, Photos, Design, Tariff,
// Glossary, Confirm va Generating holatlari inline tugmalar orqali boshqariladi.

// Inline tugmalar uchun callback identifikatorlari (telebot "unique" maydoni).
const (
	cbWorkType = "worktype"
	cbLanguage = "lang"
	cbDesign   = "design"
	cbConfirm  = "confirm"
	cbRestart  = "restart"
	cbCancel   = "cancel"

	cbConfirmBonus = "confirm_b" // tasdiqlash taklif bonusi hisobidan
	cbReferral     = "ref"       // do'stlarni taklif qilish ekrani (havola va bonuslar)

	cbBcStart  = "bc_go"   // admin: taklif e'lonini hammaga yuborish
	cbBcCancel = "bc_no"   // admin: e'lonni yubormaslik
	cbBcStop   = "bc_stop" // admin: yuborilayotgan e'lonni to'xtatish (data — e'lon ID)

	cbPayApprove   = "pay_ok"  // admin: shubhali chekni tasdiqlash (data — payment ID)
	cbPayReject    = "pay_no"  // admin: shubhali chekni rad etish (data — payment ID)
	cbReportPeriod = "rep_per" // admin: hisobot davri (data — reportPeriod)
	cbReportFormat = "rep_fmt" // admin: hisobot formati (data — davr|format)
	cbUsersPeriod  = "usr_per" // admin: foydalanuvchilar ro'yxati davri (data — reportPeriod)
	cbUsersFormat  = "usr_fmt" // admin: foydalanuvchilar ro'yxati formati (data — davr|format)
)

// workTypeOption — ish turining foydalanuvchi interfeysidagi ko'rinishi.
// Taqdimot .pptx, mustaqil ish, referat va amaliy topshiriq esa .docx bo'lib
// chiqadi (ai.WorkType.IsDocument).
type workTypeOption struct {
	Type   ai.WorkType
	Button string // tugmadagi matn
	Name   string // xulosada ko'rinadigan nom (fayl izohidagi bilan bir xil — generation)
}

var workTypes = []workTypeOption{
	{Type: ai.WorkPresentation, Button: "📊 Slayd (taqdimot) — PowerPoint", Name: generation.WorkTypeName(ai.WorkPresentation)},
	{Type: ai.WorkIndependent, Button: "📚 Mustaqil ish — Word", Name: generation.WorkTypeName(ai.WorkIndependent)},
	{Type: ai.WorkReferat, Button: "📝 Referat — Word", Name: generation.WorkTypeName(ai.WorkReferat)},
	{Type: ai.WorkPractical, Button: "🛠 Amaliy topshiriq — Word", Name: generation.WorkTypeName(ai.WorkPractical)},
	{Type: ai.WorkResume, Button: "📄 Rezyume (CV) — 8 ta dizayn", Name: generation.WorkTypeName(ai.WorkResume)},
	{Type: ai.WorkObjective, Button: "🗂 Obyektivka (ma'lumotnoma)", Name: generation.WorkTypeName(ai.WorkObjective)},
}

func findWorkType(t ai.WorkType) (workTypeOption, bool) {
	for _, o := range workTypes {
		if o.Type == t {
			return o, true
		}
	}
	return workTypeOption{}, false
}

// volumeSpec — ish turiga mos hajm birligi va chegaralari.
type volumeSpec struct {
	unit     string // "slayd" yoki "sahifa"
	min, max int
}

func volumeFor(l config.LimitsConfig, s *storage.Session) volumeSpec {
	if isDoc(s) {
		return volumeSpec{unit: "sahifa", min: l.MinPages, max: l.MaxPages}
	}
	return volumeSpec{unit: "slayd", min: l.MinSlides, max: l.MaxSlides}
}

// inputError — foydalanuvchiga ko'rsatiladigan validatsiya xatosi.
type inputError struct{ msg string }

func (e *inputError) Error() string { return e.msg }

func invalid(format string, args ...any) error {
	return &inputError{msg: fmt.Sprintf(format, args...)}
}

// step — matnli javob kutiladigan bitta FSM qadami.
type step struct {
	next State
	// route — keyingi qadam sessiyaga bog'liq bo'lsa (ixtiyoriy; next o'rniga).
	route func(s *storage.Session) State
	// prompt foydalanuvchiga beriladigan savol (HTML).
	prompt func(l config.LimitsConfig, s *storage.Session) string
	// suggest javob tugmalari (reply keyboard). nil yoki bo'sh bo'lsa — klaviatura olib tashlanadi.
	suggest func(l config.LimitsConfig, s *storage.Session) []string
	// apply javobni tekshiradi va sessiyaga yozadi; noto'g'ri bo'lsa *inputError qaytaradi.
	apply func(l config.LimitsConfig, s *storage.Session, input string) error
	// list — ro'yxat qadami (ixtiyoriy, cvsteps.go): har bir javob ro'yxatga
	// qo'shiladi va foydalanuvchi shu qadamda qoladi; «✅ Tayyor» — keyingi qadam.
	list *listStep
	// contact — telefon raqamini Telegram kontakti bilan yuborish tugmasi
	// (suggest dagi variantlar ostida).
	contact string
}

// steps — matnli qadamlar jadvali. Yangi qadam qo'shish uchun yangi State
// e'lon qilib, shu yerga yozuv qo'shish va oldingi qadamning `next` ini o'zgartirish kifoya.
var steps = map[State]step{
	StateTopic: {
		next: StateVolume,
		prompt: func(_ config.LimitsConfig, s *storage.Session) string {
			text := "📝 <b>Mavzuni kiriting.</b>\n\n<i>Masalan: Raqamli iqtisodiyotning rivojlanish istiqbollari</i>"
			if l := lang.Get(s.Language); l.Code != lang.UzLatn {
				text += fmt.Sprintf("\n\n🌐 Mavzuni <b>%s</b> tilida yozing — u titulda aynan shunday chiqadi.", html.EscapeString(l.Name))
			}
			return text
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v, err := validateText(input, "Mavzu", 3, maxTopicRunes)
			if err != nil {
				return err
			}
			s.Topic = v
			return nil
		},
	},
	StateVolume: {
		next: StateStudent,
		// Taqdimot, mustaqil ish va referatda hajmdan keyin dizayn tanlanadi
		// (amaliy topshiriq — doim Klassik uslubda). Taqdimotda dizayndan oldin
		// rasmli yoki rasmsiz ekani so'raladi (rasm xizmati ulanmagan bo'lsa,
		// onText bu savolni o'tkazib yuboradi).
		route: func(s *storage.Session) State {
			w := ai.WorkType(s.WorkType)
			switch {
			case w == ai.WorkPresentation:
				return StatePhotos
			case w.IsDocument() && !w.HasDesigns():
				return StateStudent
			}
			return StateDesign
		},
		prompt: func(l config.LimitsConfig, s *storage.Session) string {
			v := volumeFor(l, s)
			if v.unit == "sahifa" {
				return fmt.Sprintf("📄 <b>Necha sahifa bo'lsin?</b>\n\n"+
					"%d dan %d gacha son kiriting yoki tugmalardan tanlang.\n"+
					"<i>Titul varaq, reja va adabiyotlar ro'yxati ham shu songa kiradi. "+
					"Rasmiylashtirish: Times New Roman 14, interval 1,5.</i>", v.min, v.max)
			}
			return fmt.Sprintf("🔢 <b>Nechta slayd bo'lsin?</b>\n\n"+
				"%d dan %d gacha son kiriting yoki tugmalardan tanlang.\n"+
				"<i>Titul va yakuniy slayd ham shu songa kiradi.</i>", v.min, v.max)
		},
		suggest: func(l config.LimitsConfig, s *storage.Session) []string {
			v := volumeFor(l, s)
			var out []string
			for _, n := range []int{5, 8, 10, 12, 15, 20, 25, 30, 40, 50} {
				if n >= v.min && n <= v.max {
					out = append(out, strconv.Itoa(n))
				}
			}
			return out
		},
		apply: func(l config.LimitsConfig, s *storage.Session, input string) error {
			v := volumeFor(l, s)
			n, err := strconv.Atoi(strings.TrimSpace(input))
			if err != nil {
				return invalid("Iltimos, faqat son kiriting (masalan: 10).")
			}
			if n < v.min || n > v.max {
				return invalid("%s soni %d dan %d gacha bo'lishi kerak.", capitalize(v.unit)+"lar", v.min, v.max)
			}
			s.Volume = n
			return nil
		},
	},
	StateStudent: {
		next: StateUniversity,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "👤 <b>Ism-familiyangizni kiriting.</b>\n\n<i>Masalan: Aliyev Vali</i>"
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string { return nonEmpty(s.StudentName) },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v, err := validatePersonName(input, "Ism-familiya")
			if err != nil {
				return err
			}
			s.StudentName = v
			return nil
		},
	},
	StateUniversity: {
		next: StateTeacher,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🏛 <b>Universitet (o'quv yurti) nomini kiriting.</b>\n\n<i>Masalan: Toshkent axborot texnologiyalari universiteti</i>"
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string { return nonEmpty(s.University) },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v, err := validateText(input, "Universitet nomi", 2, 150)
			if err != nil {
				return err
			}
			s.University = v
			return nil
		},
	},
	StateTeacher: {
		next: StateRequirements,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "👨‍🏫 <b>Tekshiruvchi (o'qituvchi) F.I.Sh. ni kiriting.</b>\n\n<i>Masalan: Karimova Dilnoza</i>"
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string { return nonEmpty(s.TeacherName) },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v, err := validatePersonName(input, "Tekshiruvchi F.I.Sh.")
			if err != nil {
				return err
			}
			s.TeacherName = v
			return nil
		},
	},
	StateRequirements: {
		next: StateConfirm,
		// Taqdimotda talablardan keyin adabiyotlar slaydi kerakligi so'raladi
		// (Word ishlarda adabiyotlar ro'yxati doim bor).
		route: func(s *storage.Session) State {
			if ai.WorkType(s.WorkType) == ai.WorkPresentation {
				return StateReferences
			}
			return StateConfirm
		},
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "✍️ <b>Qo'shimcha talablaringiz bormi?</b>\n\n" +
				"Ishga qo'yiladigan maxsus talablarni yozing — ular albatta hisobga olinadi. Masalan:\n" +
				"• ko'proq amaliy misollar bo'lsin\n" +
				"• formulalar va hisob-kitoblar bilan\n" +
				"• O'zbekiston misolida yoritilsin\n" +
				"• 2-bobda SWOT tahlili bo'lsin\n" +
				"• atamalar inglizcha tarjimasi bilan berilsin\n\n" +
				"<i>Talab bo'lmasa — «" + skipRequirements + "» tugmasini bosing.</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{skipRequirements} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			if isSkipAnswer(input) {
				s.Requirements = ""
				return nil
			}
			v, err := validateText(input, "Qo'shimcha talablar", 3, maxRequirementsRunes)
			if err != nil {
				return err
			}
			s.Requirements = v
			return nil
		},
	},
	StateReferences: {
		next: StateConfirm,
		// O'zbekchadan boshqa tildagi taqdimotda keyin izohli lug'at so'raladi.
		route: func(s *storage.Session) State {
			if glossaryOffered(s) {
				return StateGlossary
			}
			return StateConfirm
		},
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "📚 <b>Foydalanilgan adabiyotlar kerakmi?</b>\n\n" +
				"«Ha» desangiz, yakuniy slayddan oldin alohida slaydda mavzuga oid manbalar ro'yxati " +
				"(qonunlar, darsliklar, monografiyalar) beriladi.\n" +
				"<i>Bu slayd ham buyurtma qilingan slaydlar soniga kiradi.</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{referencesYes, referencesNo} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			yes, ok := parseYesNo(input)
			if !ok {
				return invalid("Iltimos, «%s» yoki «%s» tugmasini bosing.", referencesYes, referencesNo)
			}
			s.WithReferences = yes
			return nil
		},
	},
}

// Adabiyotlar qadami tugmalari.
const (
	referencesYes = "✅ Ha, kerak"
	referencesNo  = "❌ Yo'q, kerak emas"
)

// yesAnswers va noAnswers — tugmasiz yozilgan "ha"/"yo'q" javoblari (kichik
// harflarda, apostrof "'" ga keltirilgan, vergulsiz). "Yo'q" ma'nosida
// skipAnswers ham qabul qilinadi.
var (
	yesAnswers = map[string]bool{
		"ha": true, "xa": true, "ha kerak": true, "kerak": true,
		"ҳа": true, "ха": true, "керак": true, "да": true, "нужно": true, "yes": true,
	}
	noAnswers = map[string]bool{
		"kerak emas": true, "yo'q kerak emas": true, "yoq kerak emas": true, "kerakmas": true,
		"керак эмас": true, "йўқ керак эмас": true, "не нужно": true,
	}
)

// parseYesNo ha/yo'q javobini o'qiydi; ok false — javob tushunarsiz.
func parseYesNo(input string) (yes, ok bool) {
	v := strings.ToLower(normalizeSpaces(input))
	switch v {
	case strings.ToLower(referencesYes):
		return true, true
	case strings.ToLower(referencesNo):
		return false, true
	}
	v = strings.Trim(strings.ReplaceAll(textutil.NormalizeApostrophes(v), ",", ""), ".! ")
	switch {
	case yesAnswers[v]:
		return true, true
	case noAnswers[v] || skipAnswers[v]:
		return false, true
	}
	return false, false
}

// skipRequirements — qo'shimcha talablar qadamini o'tkazib yuborish tugmasi.
const skipRequirements = "⏭ O'tkazib yuborish"

// maxRequirementsRunes — qo'shimcha talablar uzunligi chegarasi
// (bazada Session.Requirements — varchar(1024)).
const maxRequirementsRunes = 800

// skipAnswers — "talab yo'q" ma'nosidagi javoblar (kichik harflarda).
// Apostrof variantlari skipAnswers ga solishtirishdan oldin "'" ga keltiriladi.
var skipAnswers = map[string]bool{
	"yo'q": true, "yoq": true, "-": true, "—": true,
	"йўқ": true, "нет": true, "no": true, "none": true, "o'tkazib yuborish": true,
}

// isSkipAnswer javob qo'shimcha talablar qadamini o'tkazib yuborishni bildiradimi.
func isSkipAnswer(input string) bool {
	v := strings.ToLower(normalizeSpaces(input))
	if v == strings.ToLower(skipRequirements) {
		return true
	}
	return skipAnswers[strings.TrimRight(textutil.NormalizeApostrophes(v), ".!")]
}

// nextState javobdan keyingi qadamni qaytaradi.
func (st step) nextState(s *storage.Session) State {
	if st.route != nil {
		return st.route(s)
	}
	return st.next
}

// resetDraft joriy buyurtma maydonlarini tozalaydi. Profil maydonlari
// (talaba, universitet, tekshiruvchi) va anketalar (rezyume, obyektivka —
// Form) keyingi safar taklif qilish uchun qoladi.
func resetDraft(s *storage.Session) {
	s.WorkType = ""
	s.Language = ""
	s.Topic = ""
	s.Volume = 0
	s.Requirements = ""
	s.Tariff = ""
	s.WithReferences = false
	s.WithPhotos = false
	s.Glossary = ""
	s.OrderID = nil
	s.FeedbackKind = ""
	s.FeedbackOrderID = nil
}

// ---------------------------------------------------------------------------
// Validatsiya
// ---------------------------------------------------------------------------

// normalizeSpaces ketma-ket bo'sh joy va qator ko'chirishlarni bitta bo'sh joyga aylantiradi.
func normalizeSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// maxTopicRunes — mavzu uzunligi chegarasi (bazada Session.Topic — varchar(512)).
const maxTopicRunes = 500

// validateText umumiy matn maydonini tekshiradi: uzunlik va kamida 2 ta harf.
func validateText(input, field string, minRunes, maxRunes int) (string, error) {
	v := normalizeSpaces(input)
	n := utf8.RuneCountInString(v)
	switch {
	case n < minRunes:
		return "", invalid("%s juda qisqa (kamida %d ta belgi).", field, minRunes)
	case n > maxRunes:
		return "", invalid("%s juda uzun (ko'pi bilan %d ta belgi).", field, maxRunes)
	case countLetters(v) < 2:
		return "", invalid("%s harflardan iborat bo'lishi kerak.", field)
	}
	return v, nil
}

// validatePersonName F.I.Sh. ni tekshiradi: havola va @username siz — harflar,
// bo'sh joy, apostrof (O'tkir, G'ulom), nuqta (initsiallar), chiziqcha, vergul,
// qavs va raqamlar (ilmiy daraja, guruh raqami); kamida 3 ta harf.
func validatePersonName(input, field string) (string, error) {
	v, err := validateText(input, field, 3, 100)
	if err != nil {
		return "", err
	}
	for _, r := range v {
		switch {
		case unicode.IsLetter(r), r == ' ', r == '.', r == '-':
		case r == '\'', r == '`', r == '’', r == 'ʻ', r == 'ʼ', r == '‘':
		// Ilmiy daraja va lavozim ("i.f.n., dotsent"), bir nechta talaba,
		// guruh raqami ("301-21 guruh") ham titulda yoziladi.
		case r == ',', r == '(', r == ')', unicode.IsDigit(r):
		default:
			return "", invalid("%s faqat harflar, raqamlar va . , - ( ) belgilaridan iborat bo'lishi kerak.", field)
		}
	}
	if countLetters(v) < 3 {
		return "", invalid("%s harflardan iborat bo'lishi kerak.", field)
	}
	return v, nil
}

func countLetters(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n
}

// capitalize birinchi harfni bosh harfga aylantiradi.
func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func nonEmpty(v string) []string {
	if v == "" {
		return nil
	}
	return []string{v}
}
