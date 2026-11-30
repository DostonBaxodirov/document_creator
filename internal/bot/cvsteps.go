package bot

// cvsteps.go — rezyume va obyektivka anketasining matnli qadamlari (savol,
// javob tugmalari va tekshiruv). Ular umumiy `steps` jadvaliga init() da
// qo'shiladi — onText ularni boshqa qadamlar kabi boshqaradi; ro'yxat
// qadamlari (ish joylari, mehnat faoliyati, qarindoshlar) uchun — listStep.

import (
	"fmt"
	"html"
	"strings"
	"time"

	"telegram-presentation-bot/internal/config"
	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/lang"
	"telegram-presentation-bot/internal/storage"
	"telegram-presentation-bot/internal/textutil"
)

// listStep — ro'yxat qadami: har bir javob ro'yxatga qo'shiladi.
type listStep struct {
	min   int                          // keyingi qadamga o'tish uchun kamida shuncha yozuv
	count func(s *storage.Session) int // hozirgi yozuvlar soni
	clear func(s *storage.Session)     // ro'yxatni tozalash
	// last — oxirgi qo'shilgan yozuvning qisqa ko'rinishi (tasdiq xabari uchun).
	last func(s *storage.Session) string
	// empty — yozuv yo'qligida «✅ Tayyor» o'rnidagi tugma (masalan, «⏭ Tajribam
	// yo'q»); bo'sh va min > 0 — yozuvsiz o'tib bo'lmaydi.
	empty string
	// unit — yozuv birligi tasdiq xabarida: "ish joyi", "qator" ...
	unit string
}

// buttons ro'yxat qadamining joriy tugmalari.
func (ls *listStep) buttons(s *storage.Session) []string {
	n := ls.count(s)
	switch {
	case n > 0 && n >= ls.min:
		return []string{btnListDone, btnListClear}
	case n > 0:
		return []string{btnListClear}
	case ls.empty != "":
		return []string{ls.empty}
	case ls.min == 0:
		return []string{btnListDone}
	}
	return nil
}

// isDone javob ro'yxatni yakunlashmi. Yozuv yo'qligida «yo'q» yoki
// «o'tkazib yuborish» ham yakunlaydi (empty tugmasi bor qadamlarda).
func (ls *listStep) isDone(s *storage.Session, input string) bool {
	if isAnswer(input, listDoneWords...) {
		return true
	}
	return ls.empty != "" && ls.count(s) == 0 && (isAnswer(input, ls.empty) || isSkip(input) || isNone(input))
}

// inputErr anketa paketidagi xatoni foydalanuvchiga ko'rsatiladigan xatoga aylantiradi.
func inputErr(err error) error {
	if err == nil {
		return nil
	}
	return &inputError{msg: err.Error()}
}

// docLangNote obyektivkada ma'lumotlar hujjat tilida yozilishi kerakligi
// haqida eslatma (o'zbek lotin tilida — bo'sh).
func docLangNote(s *storage.Session) string {
	l := lang.Get(s.Language)
	if l.Code == lang.UzLatn {
		return ""
	}
	return fmt.Sprintf("\n\n🌐 Ma'lumotlarni <b>%s</b> tilida yozing — hujjatga aynan shunday yoziladi.", html.EscapeString(l.Name))
}

// cvLangNote rezyumeda ma'lumotlar istalgan tilda yozilishi mumkinligi haqida eslatma.
func cvLangNote(s *storage.Session) string {
	l := lang.Get(s.Language)
	if l.Code == lang.UzLatn {
		return ""
	}
	return fmt.Sprintf("\n\n🌐 O'zbekcha yozsangiz ham bo'ladi — rezyume <b>%s</b> tilida tayyorlanadi.", html.EscapeString(l.Name))
}

// resumeNeedsPhoto tanlangan rezyume dizaynida rasm o'rni borligini bildiradi
// (maxsus dizaynda rasm ixtiyoriy so'raladi).
func resumeNeedsPhoto(s *storage.Session) bool {
	if s.Design == generator.ResumeThemeCustom {
		return true
	}
	t, ok := generator.FindResumeTheme(s.Design)
	return ok && t.Photo
}

// afterResumeDesign dizayn (va AI istaklari) tanlangandan keyingi qadam:
// saqlangan to'liq rezyume bo'lsa — rasm (kerak bo'lsa) yoki tasdiqlash,
// aks holda — birinchi savol.
func afterResumeDesign(s *storage.Session) State {
	r := resumeOf(s)
	if !r.Complete() {
		return StateCVName
	}
	if resumeNeedsPhoto(s) && r.Photo == "" {
		return StateCVPhoto
	}
	return StateConfirm
}

// resumeLine — rezyumening bitta qatorli maydoni (optional — «⏭» bilan bo'sh qoldirish mumkin).
func resumeLine(field string, maxRunes int, optional bool, set func(r *cv.Resume, v string)) func(config.LimitsConfig, *storage.Session, string) error {
	return func(_ config.LimitsConfig, s *storage.Session, input string) error {
		v := ""
		if !optional || !isSkip(input) {
			var err error
			if v, err = validateText(input, field, 2, maxRunes); err != nil {
				return err
			}
		}
		return editResume(s, func(r *cv.Resume) error { set(r, v); return nil })
	}
}

// objLine — obyektivkaning bitta qatorli maydoni (noneOK — «Yo'q» bilan bo'sh
// qoldirish mumkin; hujjatda "yo'q" deb yoziladi).
func objLine(field string, noneOK bool, set func(o *cv.Objective, v string)) func(config.LimitsConfig, *storage.Session, string) error {
	return func(_ config.LimitsConfig, s *storage.Session, input string) error {
		v := ""
		if !noneOK || !isNone(input) {
			var err error
			if v, err = cv.Line(input, field); err != nil {
				return inputErr(err)
			}
		}
		return editObjective(s, func(o *cv.Objective) error { set(o, v); return nil })
	}
}

// withNone variantlar oxiriga «❌ Yo'q» tugmasini qo'shadi.
func withNone(opts ...string) []string { return append(opts, btnNone) }

// cvSteps — anketa qadamlari (init da steps ga qo'shiladi).
var cvSteps = map[State]step{
	// -----------------------------------------------------------------------
	// Rezyume
	// -----------------------------------------------------------------------
	StateCVWishes: {
		route: afterResumeDesign,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "✨ <b>Maxsus dizayn</b>\n\n" +
				"Lavozimingizga mos noyob dizayn noldan yaratiladi: maket, ranglar va shriftlar.\n\n" +
				"Dizayn bo'yicha istaklaringiz bo'lsa yozing, masalan:\n" +
				"• ko'k va oq ranglarda\n• minimalist, ko'p bo'sh joy\n• rasm doira shaklida, chap tomonda\n\n" +
				"<i>Istak bo'lmasa — «" + btnSkip + "».</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{btnSkip} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			if isSkip(input) {
				s.Requirements = ""
				return nil
			}
			v, err := validateText(input, "Istaklar", 3, maxRequirementsRunes)
			if err != nil {
				return err
			}
			s.Requirements = v
			return nil
		},
	},
	StateCVName: {
		next: StateCVPosition,
		prompt: func(_ config.LimitsConfig, s *storage.Session) string {
			return "👤 <b>Ism-familiyangizni kiriting.</b>\n\n<i>Masalan: Aliyev Vali</i>" + cvLangNote(s)
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string {
			if n := resumeOf(s).Name; n != "" {
				return []string{n}
			}
			return nonEmpty(s.StudentName)
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v, err := validatePersonName(input, "Ism-familiya")
			if err != nil {
				return err
			}
			return editResume(s, func(r *cv.Resume) error { r.Name = v; return nil })
		},
	},
	StateCVPosition: {
		next: StateCVPhone,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "💼 <b>Qaysi lavozimga ariza beryapsiz?</b>\n\n<i>Masalan: Frontend dasturchi, Bosh buxgalter, Sotuv menejeri</i>"
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string { return nonEmpty(resumeOf(s).Position) },
		apply:   resumeLine("Lavozim", 100, false, func(r *cv.Resume, v string) { r.Position = v }),
	},
	StateCVPhone: {
		next: StateCVEmail,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "📞 <b>Telefon raqamingiz?</b>\n\nRaqamni yozing yoki «" + btnSharePhone + "» tugmasini bosing.\n" +
				"<i>Masalan: +998 90 123 45 67</i>"
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string { return nonEmpty(resumeOf(s).Phone) },
		contact: btnSharePhone,
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v, err := cv.NormalizePhone(input)
			if err != nil {
				return inputErr(err)
			}
			return editResume(s, func(r *cv.Resume) error { r.Phone = v; return nil })
		},
	},
	StateCVEmail: {
		next: StateCVCity,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "✉️ <b>Elektron pochtangiz?</b>\n\n<i>Masalan: vali.aliyev@gmail.com</i>\nBo'lmasa — «" + btnSkip + "»."
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string {
			return append(nonEmpty(resumeOf(s).Email), btnSkip)
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v := ""
			if !isSkip(input) {
				var err error
				if v, err = cv.ParseEmail(input); err != nil {
					return inputErr(err)
				}
			}
			return editResume(s, func(r *cv.Resume) error { r.Email = v; return nil })
		},
	},
	StateCVCity: {
		next: StateCVLinks,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "📍 <b>Qaysi shaharda yashaysiz?</b>\n\n<i>Masalan: Toshkent</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string {
			return []string{"Toshkent", "Samarqand", "Buxoro", "Andijon", "Farg'ona", "Namangan", btnSkip}
		},
		apply: resumeLine("Shahar", 80, true, func(r *cv.Resume, v string) { r.City = v }),
	},
	StateCVLinks: {
		next: StateCVJobs,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🔗 <b>Havolalar</b> (ixtiyoriy)\n\nLinkedIn, GitHub, Telegram, portfolio yoki shaxsiy sayt — har birini yangi qatorda yozing.\n" +
				"<i>Masalan: linkedin.com/in/valialiyev</i>\n\nBo'lmasa — «" + btnSkip + "»."
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{btnSkip} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			var links []string
			if !isSkip(input) {
				var err error
				if links, err = cv.ParseLinks(input); err != nil {
					return inputErr(err)
				}
			}
			return editResume(s, func(r *cv.Resume) error { r.Links = links; return nil })
		},
	},
	StateCVJobs: {
		next: StateCVEducation,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🏢 <b>Ish tajribangiz</b>\n\nHar bir ish joyini <b>alohida xabarda</b> yuboring (eng oxirgisidan boshlang):\n" +
				"1-qator — lavozim\n2-qator — kompaniya\n3-qator — qachondan qachongacha\n" +
				"keyingi qatorlar — vazifa va natijalar (raqamlar bilan bo'lsa yaxshi)\n\n<i>Masalan:</i>\n" +
				"<code>Frontend dasturchi\n«Uzum Market» MChJ\n2022 – hozir\nTo'lov sahifasini yaratdim, konversiya 15% oshdi\n3 nafar yosh dasturchiga ustozlik qildim</code>\n\n" +
				"✨ Matn tahrirlanadi va natijalarga yo'naltiriladi, lekin faktlar (kompaniya, sanalar, raqamlar) o'zgarmaydi.\n" +
				"Hammasini yuborgach — «" + btnListDone + "». Tajriba bo'lmasa — «" + btnNoExp + "»."
		},
		list: &listStep{
			empty: btnNoExp, unit: "ish joyi",
			count: func(s *storage.Session) int { return len(resumeOf(s).Jobs) },
			clear: func(s *storage.Session) { _ = editResume(s, func(r *cv.Resume) error { r.Jobs = nil; return nil }) },
			last: func(s *storage.Session) string {
				j := resumeOf(s).Jobs
				if len(j) == 0 {
					return ""
				}
				x := j[len(j)-1]
				return fmt.Sprintf("%s — %s (%s)", x.Position, x.Company, x.Period)
			},
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			j, err := cv.ParseJob(input)
			if err != nil {
				return inputErr(err)
			}
			return editResume(s, func(r *cv.Resume) error {
				if len(r.Jobs) >= cv.MaxJobs {
					return invalid("Ko'pi bilan %d ta ish joyi yozish mumkin. «%s» ni bosing.", cv.MaxJobs, btnListDone)
				}
				r.Jobs = append(r.Jobs, j)
				return nil
			})
		},
	},
	StateCVEducation: {
		next: StateCVSkills,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🎓 <b>Ta'lim</b>\n\nHar bir o'quv yurtini <b>alohida xabarda</b> yuboring:\n" +
				"1-qator — o'quv yurti\n2-qator — yo'nalish va daraja\n3-qator — o'qish yillari\n\n<i>Masalan:</i>\n" +
				"<code>Toshkent axborot texnologiyalari universiteti\nDasturiy injiniring, bakalavr\n2018 – 2022</code>\n\n" +
				"Hammasini yuborgach — «" + btnListDone + "»."
		},
		list: &listStep{
			empty: btnSkip, unit: "o'quv yurti",
			count: func(s *storage.Session) int { return len(resumeOf(s).Education) },
			clear: func(s *storage.Session) {
				_ = editResume(s, func(r *cv.Resume) error { r.Education = nil; return nil })
			},
			last: func(s *storage.Session) string {
				e := resumeOf(s).Education
				if len(e) == 0 {
					return ""
				}
				return e[len(e)-1].Institution
			},
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			st, err := cv.ParseStudy(input)
			if err != nil {
				return inputErr(err)
			}
			return editResume(s, func(r *cv.Resume) error {
				if len(r.Education) >= cv.MaxStudies {
					return invalid("Ko'pi bilan %d ta o'quv yurti yozish mumkin. «%s» ni bosing.", cv.MaxStudies, btnListDone)
				}
				r.Education = append(r.Education, st)
				return nil
			})
		},
	},
	StateCVSkills: {
		next: StateCVLanguages,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🛠 <b>Ko'nikmalaringiz</b>\n\nVergul bilan ajratib yozing: dasturlar, texnologiyalar, kasbiy va shaxsiy ko'nikmalar.\n" +
				"<i>Masalan: Excel, 1C, SQL, muzokaralar olib borish, jamoada ishlash</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{btnSkip} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			var items []string
			if !isSkip(input) {
				var err error
				if items, err = cv.ParseItems(cv.SplitList(input), "Ko'nikmalar", cv.MaxSkills, 60); err != nil {
					return inputErr(err)
				}
			}
			return editResume(s, func(r *cv.Resume) error { r.Skills = items; return nil })
		},
	},
	StateCVLanguages: {
		next: StateCVCourses,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🌍 <b>Qaysi tillarni bilasiz?</b>\n\nHar birini darajasi bilan, vergul bilan ajratib yozing.\n" +
				"<i>Masalan: O'zbek — ona tili, Rus — C1, Ingliz — B2 (IELTS 6.5)</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{btnSkip} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			var items []string
			if !isSkip(input) {
				var err error
				if items, err = cv.ParseItems(cv.SplitList(input), "Tillar", cv.MaxLanguages, 80); err != nil {
					return inputErr(err)
				}
			}
			return editResume(s, func(r *cv.Resume) error { r.Languages = items; return nil })
		},
	},
	StateCVCourses: {
		next: StateCVSummary,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "📜 <b>Sertifikatlar va kurslar</b> (ixtiyoriy)\n\nHar birini yangi qatorda yozing.\n" +
				"<i>Masalan:\nIELTS 7.0, 2024\nGoogle Data Analytics — Coursera, 2023</i>\n\nBo'lmasa — «" + btnSkip + "»."
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{btnSkip} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			var items []string
			if !isSkip(input) {
				var err error
				if items, err = cv.ParseItems(cv.SplitLines(input), "Sertifikatlar", cv.MaxCourses, 200); err != nil {
					return inputErr(err)
				}
			}
			return editResume(s, func(r *cv.Resume) error { r.Courses = items; return nil })
		},
	},
	StateCVSummary: {
		route: func(s *storage.Session) State {
			if resumeNeedsPhoto(s) {
				return StateCVPhoto
			}
			return StateConfirm
		},
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "📝 <b>O'zingiz haqingizda qisqacha</b> (ixtiyoriy)\n\n2–3 gapda: kim ekansiz, tajribangiz va kuchli tomonlaringiz.\n\n" +
				"<i>«" + btnAIWrites + "» tugmasini bossangiz, kiritgan ma'lumotlaringiz asosida yozib beraman.</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{btnAIWrites} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v := ""
			if !isAnswer(input, btnAIWrites) && !isSkip(input) {
				var err error
				if v, err = validateText(input, "Matn", 10, cv.MaxTextRunes); err != nil {
					return err
				}
			}
			return editResume(s, func(r *cv.Resume) error {
				r.Summary, r.Done = v, true
				if !resumeNeedsPhoto(s) {
					r.Photo = ""
				}
				return nil
			})
		},
	},
	StateCVPhoto: {
		next: StateConfirm,
		prompt: func(_ config.LimitsConfig, s *storage.Session) string {
			text := "🖼 <b>Rezyume uchun rasmingizni yuboring</b>\n\n"
			if s.Design == generator.ResumeThemeCustom {
				text += "Rasm ixtiyoriy — yuborsangiz, dizaynga rasm o'rni qo'shiladi. "
			} else {
				text += "Tanlangan dizaynda rasm o'rni bor. "
			}
			return text + "Yorug', neytral fonli portret rasm eng yaxshi chiqadi (selfi yoki bayram rasmi emas).\n\n" +
				"<i>Rasmsiz kerak bo'lsa — «" + btnNoPhoto + "».</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{btnNoPhoto} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			if !isAnswer(input, btnNoPhoto, "rasmsiz", "yo'q") && !isSkip(input) {
				return invalid("Iltimos, rasm yuboring yoki «%s» tugmasini bosing.", btnNoPhoto)
			}
			return editResume(s, func(r *cv.Resume) error { r.Photo = ""; return nil })
		},
	},

	// -----------------------------------------------------------------------
	// Obyektivka
	// -----------------------------------------------------------------------
	StateObjName: {
		next: StateObjPosition,
		prompt: func(_ config.LimitsConfig, s *storage.Session) string {
			return "👤 <b>Familiya, ism va otangizning ismini to'liq yozing.</b>\n\n<i>Masalan: Aliyev Vali Karimovich</i>" + docLangNote(s)
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string {
			if n := objectiveOf(s).Name; n != "" {
				return []string{n}
			}
			return nonEmpty(s.StudentName)
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v, err := validatePersonName(input, "F.I.Sh.")
			if err != nil {
				return err
			}
			return editObjective(s, func(o *cv.Objective) error { o.Name = v; return nil })
		},
	},
	StateObjPosition: {
		next: StateObjBirthDate,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "💼 <b>Hozirgi ish joyingiz va lavozimingiz, qachondan?</b>\n\n" +
				"<i>Masalan: 2021-yil 1-sentabrdan: «Orient Group» MChJ bosh buxgalteri</i>\n\n" +
				"Ishlamasangiz — «" + btnNoJob + "»."
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{btnNoJob} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v := ""
			if !isAnswer(input, btnNoJob, "ishlamayman") && !isNone(input) {
				var err error
				if v, err = cv.Line(input, "Lavozim"); err != nil {
					return inputErr(err)
				}
			}
			return editObjective(s, func(o *cv.Objective) error { o.Position = v; return nil })
		},
	},
	StateObjBirthDate: {
		next: StateObjBirthPlace,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🎂 <b>Tug'ilgan sanangiz?</b>\n\n<i>Kun.oy.yil ko'rinishida, masalan: 15.03.1995</i>"
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v, err := cv.ParseDate(input, time.Now())
			if err != nil {
				return inputErr(err)
			}
			return editObjective(s, func(o *cv.Objective) error { o.BirthDate = v; return nil })
		},
	},
	StateObjBirthPlace: {
		next: StateObjNationality,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "📍 <b>Tug'ilgan joyingiz?</b>\n\n<i>Masalan: Samarqand viloyati, Urgut tumani</i>"
		},
		apply: objLine("Tug'ilgan joy", false, func(o *cv.Objective, v string) { o.BirthPlace = v }),
	},
	StateObjNationality: {
		next: StateObjParty,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🏳️ <b>Millatingiz?</b>\n\nTugmalardan tanlang yoki yozing."
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string { return objOptionsFor(s).nationalities },
		apply:   objLine("Millat", false, func(o *cv.Objective, v string) { o.Nationality = v }),
	},
	StateObjParty: {
		next: StateObjEducation,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🏛 <b>Partiyaviyligingiz?</b>\n\n<i>Partiya a'zosi bo'lmasangiz — «" + btnNoParty + "».</i>"
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string {
			return append([]string{btnNoParty}, objOptionsFor(s).parties...)
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			v := ""
			if !isNoParty(input) {
				var err error
				if v, err = cv.Line(input, "Partiya"); err != nil {
					return inputErr(err)
				}
			}
			return editObjective(s, func(o *cv.Objective) error { o.Party = v; return nil })
		},
	},
	StateObjEducation: {
		next: StateObjGraduated,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🎓 <b>Ma'lumotingiz?</b>\n\nTugmalardan tanlang yoki yozing."
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string { return objOptionsFor(s).education },
		apply:   objLine("Ma'lumot", false, func(o *cv.Objective, v string) { o.Education = v }),
	},
	StateObjGraduated: {
		next: StateObjSpecialty,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🏫 <b>Qaysi o'quv yurtlarini tamomlagansiz?</b>\n\nHar birini yili bilan yangi qatorda yozing (bir xabarda bir nechta bo'lishi mumkin):\n" +
				"<code>2017-y. Toshkent davlat iqtisodiyot universiteti\n2019-y. Toshkent davlat iqtisodiyot universiteti (magistratura)</code>\n\n" +
				"Hammasini yuborgach — «" + btnListDone + "»."
		},
		list: &listStep{
			empty: btnNone, unit: "o'quv yurti",
			count: func(s *storage.Session) int { return len(objectiveOf(s).Graduated) },
			clear: func(s *storage.Session) {
				_ = editObjective(s, func(o *cv.Objective) error { o.Graduated = nil; return nil })
			},
			last: func(s *storage.Session) string {
				g := objectiveOf(s).Graduated
				if len(g) == 0 {
					return ""
				}
				return strings.TrimSpace(g[len(g)-1].Year + " " + g[len(g)-1].Name)
			},
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			var add []cv.Graduation
			for _, l := range cv.Lines(input) {
				g, err := cv.ParseGraduation(l)
				if err != nil {
					return inputErr(err)
				}
				add = append(add, g)
			}
			return editObjective(s, func(o *cv.Objective) error {
				if len(o.Graduated)+len(add) > cv.MaxGraduated {
					return invalid("Ko'pi bilan %d ta o'quv yurti yozish mumkin.", cv.MaxGraduated)
				}
				o.Graduated = append(o.Graduated, add...)
				return nil
			})
		},
	},
	StateObjSpecialty: {
		next: StateObjDegree,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "📘 <b>Ma'lumotingiz bo'yicha mutaxassisligingiz?</b>\n\n<i>Masalan: iqtisodchi, buxgalteriya hisobi va audit</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return withNone() },
		apply:   objLine("Mutaxassislik", true, func(o *cv.Objective, v string) { o.Specialty = v }),
	},
	StateObjDegree: {
		next: StateObjTitle,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🎖 <b>Ilmiy darajangiz?</b>\n\n<i>Masalan: iqtisodiyot fanlari nomzodi, PhD</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return withNone() },
		apply:   objLine("Ilmiy daraja", true, func(o *cv.Objective, v string) { o.Degree = v }),
	},
	StateObjTitle: {
		next: StateObjLanguages,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🏅 <b>Ilmiy unvoningiz?</b>\n\n<i>Masalan: dotsent, professor</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return withNone() },
		apply:   objLine("Ilmiy unvon", true, func(o *cv.Objective, v string) { o.Title = v }),
	},
	StateObjLanguages: {
		next: StateObjMilitary,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🌍 <b>Qaysi chet tillarini bilasiz?</b>\n\nTugmalardan tanlang yoki yozing."
		},
		suggest: func(_ config.LimitsConfig, s *storage.Session) []string {
			return withNone(objOptionsFor(s).languages...)
		},
		apply: objLine("Chet tillari", true, func(o *cv.Objective, v string) { o.Languages = v }),
	},
	StateObjMilitary: {
		next: StateObjAwards,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🎗 <b>Harbiy (maxsus) unvoningiz?</b>\n\n<i>Masalan: zaxiradagi leytenant</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return withNone() },
		apply:   objLine("Harbiy unvon", true, func(o *cv.Objective, v string) { o.Military = v }),
	},
	StateObjAwards: {
		next: StateObjDeputy,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🏆 <b>Davlat mukofotlari bilan taqdirlanganmisiz?</b>\n\nQanday mukofot va qachon — yozing.\n" +
				"<i>Masalan: «Shuhrat» medali (2020)</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return withNone() },
		apply:   objLine("Mukofotlar", true, func(o *cv.Objective, v string) { o.Awards = v }),
	},
	StateObjDeputy: {
		next: StateObjWork,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🗳 <b>Xalq deputatlari Kengashi deputatimisiz yoki boshqa saylanadigan organ a'zosimisiz?</b>\n\n" +
				"Bo'lsangiz — to'liq yozing.\n<i>Masalan: Toshkent shahar Kengashi deputati (2020–2025)</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return withNone() },
		apply:   objLine("Saylanadigan organ", true, func(o *cv.Objective, v string) { o.Deputy = v }),
	},
	StateObjWork: {
		next: StateObjRelatives,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🏢 <b>Mehnat faoliyatingiz</b>\n\nHar bir davrni yangi qatorda, <b>eskisidan yangisiga</b> qarab yozing. " +
				"O'qish (OTM, kollej) va harbiy xizmat ham kiradi; tashkilot nomini o'sha paytdagi nomi bilan yozing.\n\n<i>Masalan:</i>\n" +
				"<code>2013-2017 yy. – Toshkent davlat iqtisodiyot universiteti talabasi\n" +
				"2017-2021 yy. – «Orient Group» MChJ buxgalteri\n2021-y. – h.v. – «Orient Group» MChJ bosh buxgalteri</code>\n\n" +
				"Bir xabarda bir nechta qator yuborish mumkin. Hammasini yuborgach — «" + btnListDone + "»."
		},
		list: &listStep{
			min: 1, unit: "qator",
			count: func(s *storage.Session) int { return len(objectiveOf(s).Work) },
			clear: func(s *storage.Session) {
				_ = editObjective(s, func(o *cv.Objective) error { o.Work = nil; return nil })
			},
			last: func(s *storage.Session) string {
				w := objectiveOf(s).Work
				if len(w) == 0 {
					return ""
				}
				return generator.ObjectivePeriod(w[len(w)-1], lang.Get(s.Language).Labels.Obj) + " – " + w[len(w)-1].Text
			},
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			var add []cv.WorkLine
			for _, l := range cv.Lines(input) {
				w, err := cv.ParseWorkLine(l)
				if err != nil {
					return inputErr(err)
				}
				add = append(add, w)
			}
			return editObjective(s, func(o *cv.Objective) error {
				if len(o.Work)+len(add) > cv.MaxWork {
					return invalid("Ko'pi bilan %d ta qator yozish mumkin.", cv.MaxWork)
				}
				o.Work = append(o.Work, add...)
				return nil
			})
		},
	},
	StateObjRelatives: {
		next: StateObjPhoto,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "👨‍👩‍👧 <b>Yaqin qarindoshlaringiz</b>\n\nHar bir qarindoshni yangi qatorda, 5 qismni «;» bilan ajratib yozing:\n" +
				"<b>qarindoshligi; F.I.Sh.; tug'ilgan yili va joyi; ish joyi va lavozimi; turar joyi</b>\n\n<i>Masalan:</i>\n" +
				"<code>Otasi; Aliyev Karim Valiyevich; 1965-y., Samarqand vil.; Urgut tumani 12-maktab o'qituvchisi; Samarqand vil., Urgut t.\n" +
				"Onasi; Aliyeva Dilnoza Rahimovna; 1968-y., Samarqand vil.; nafaqada; Samarqand vil., Urgut t.</code>\n\n" +
				"Odatda yoziladi: otasi, onasi, aka-uka va opa-singillari, turmush o'rtog'i, farzandlari, qaynota va qaynonasi. " +
				"Vafot etgan bo'lsa — ish joyi o'rniga «vafot etgan (yili)» deb yozing.\n" +
				"Hammasini yuborgach — «" + btnListDone + "»."
		},
		list: &listStep{
			empty: btnSkip, unit: "qarindosh",
			count: func(s *storage.Session) int { return len(objectiveOf(s).Relatives) },
			clear: func(s *storage.Session) {
				_ = editObjective(s, func(o *cv.Objective) error { o.Relatives = nil; return nil })
			},
			last: func(s *storage.Session) string {
				r := objectiveOf(s).Relatives
				if len(r) == 0 {
					return ""
				}
				return r[len(r)-1].Relation + " — " + r[len(r)-1].Name
			},
		},
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			var add []cv.Relative
			for _, l := range cv.Lines(input) {
				r, err := cv.ParseRelative(l)
				if err != nil {
					return inputErr(err)
				}
				add = append(add, r)
			}
			return editObjective(s, func(o *cv.Objective) error {
				if len(o.Relatives)+len(add) > cv.MaxRelatives {
					return invalid("Ko'pi bilan %d ta qarindosh yozish mumkin.", cv.MaxRelatives)
				}
				o.Relatives = append(o.Relatives, add...)
				return nil
			})
		},
	},
	StateObjPhoto: {
		next: StateConfirm,
		prompt: func(config.LimitsConfig, *storage.Session) string {
			return "🖼 <b>3×4 rasmingizni yuboring</b>\n\nRasm obyektivkaning o'ng yuqori burchagiga qo'yiladi. " +
				"Rasmiy, oq yoki och fonli portret rasm yuboring.\n\n" +
				"<i>Rasmsiz kerak bo'lsa — «" + btnNoPhoto + "» (o'rnida rasm yopishtirish uchun bo'sh ramka qoladi).</i>"
		},
		suggest: func(config.LimitsConfig, *storage.Session) []string { return []string{btnNoPhoto} },
		apply: func(_ config.LimitsConfig, s *storage.Session, input string) error {
			if !isAnswer(input, btnNoPhoto, "rasmsiz", "yo'q") && !isSkip(input) {
				return invalid("Iltimos, rasm yuboring yoki «%s» tugmasini bosing.", btnNoPhoto)
			}
			return editObjective(s, func(o *cv.Objective) error { o.Photo, o.Answered = "", true; return nil })
		},
	},
}

func init() {
	for state, st := range cvSteps {
		if _, dup := steps[state]; dup {
			panic("bot: qadam ikki marta e'lon qilingan: " + string(state))
		}
		steps[state] = st
	}
}

// listAdded ro'yxatga yozuv qo'shilgandan keyingi xabar.
func listAdded(st step, s *storage.Session, before int) string {
	ls := st.list
	n := ls.count(s)
	var b strings.Builder
	if added := n - before; added > 1 {
		fmt.Fprintf(&b, "✅ %d ta %s qo'shildi (jami %d ta).", added, ls.unit, n)
	} else {
		fmt.Fprintf(&b, "✅ Qo'shildi: <b>%s</b> (jami %d ta).", html.EscapeString(textutil.TruncateHard(ls.last(s), 120)), n)
	}
	if n < ls.min {
		b.WriteString("\nKeyingisini yuboring.")
	} else {
		b.WriteString("\nYana qo'shish uchun keyingisini yuboring yoki «" + btnListDone + "» ni bosing.")
	}
	return b.String()
}
