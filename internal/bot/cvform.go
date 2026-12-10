package bot

// cvform.go — rezyume va obyektivka anketalari: FSM holatlari, sessiyadagi
// anketani o'qish/yozish, ro'yxat qadamlari va hujjat tiliga mos javob
// variantlari. Qadamlar jadvali — cvsteps.go, Telegram bilan ishlash (dizayn
// albomi, rasm, kontakt, oldingi ma'lumotlar) — cvflow.go.

import (
	"strings"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/lang"
	"telegram-presentation-bot/internal/storage"
	"telegram-presentation-bot/internal/textutil"
)

// Anketa holatlari (bazada saqlanadi — o'zgartirmang).
const (
	// StateFormReuse — oldingi anketa ma'lumotlaridan foydalanish so'ralmoqda (inline tugmalar).
	StateFormReuse State = "await_form_reuse"

	// Rezyume. Dizayn (StateDesign) ma'lumotlardan oldin tanlanadi.
	StateCVWishes    State = "await_cv_wishes" // maxsus dizayn bo'yicha istaklar (ixtiyoriy)
	StateCVName      State = "await_cv_name"
	StateCVPosition  State = "await_cv_position"
	StateCVPhone     State = "await_cv_phone"
	StateCVEmail     State = "await_cv_email"
	StateCVCity      State = "await_cv_city"
	StateCVLinks     State = "await_cv_links"
	StateCVJobs      State = "await_cv_jobs"      // ro'yxat: har bir xabar — bitta ish joyi
	StateCVEducation State = "await_cv_education" // ro'yxat: har bir xabar — bitta o'quv yurti
	StateCVSkills    State = "await_cv_skills"
	StateCVLanguages State = "await_cv_languages"
	StateCVCourses   State = "await_cv_courses"
	StateCVSummary   State = "await_cv_summary"
	StateCVPhoto     State = "await_cv_photo"

	// Obyektivka.
	StateObjName        State = "await_obj_name"
	StateObjPosition    State = "await_obj_position"
	StateObjBirthDate   State = "await_obj_birth_date"
	StateObjBirthPlace  State = "await_obj_birth_place"
	StateObjNationality State = "await_obj_nationality"
	StateObjParty       State = "await_obj_party"
	StateObjEducation   State = "await_obj_education"
	StateObjGraduated   State = "await_obj_graduated" // ro'yxat
	StateObjSpecialty   State = "await_obj_specialty"
	StateObjDegree      State = "await_obj_degree"
	StateObjTitle       State = "await_obj_title"
	StateObjLanguages   State = "await_obj_languages"
	StateObjMilitary    State = "await_obj_military"
	StateObjAwards      State = "await_obj_awards"
	StateObjDeputy      State = "await_obj_deputy"
	StateObjWork        State = "await_obj_work"      // ro'yxat
	StateObjRelatives   State = "await_obj_relatives" // ro'yxat
	StateObjPhoto       State = "await_obj_photo"
)

// Anketa FSM ketma-ketligi:
//
//	Rezyume:    WorkType → Language → [FormReuse] → Design → [CVWishes] → CVName → CVPosition → CVPhone →
//	            CVEmail → CVCity → CVLinks → CVJobs → CVEducation → CVSkills → CVLanguages → CVCourses →
//	            CVSummary → [CVPhoto] → Confirm
//	Obyektivka: WorkType → Language → [FormReuse] → ObjName → ObjPosition → ObjBirthDate → ObjBirthPlace →
//	            ObjNationality → ObjParty → ObjEducation → ObjGraduated → ObjSpecialty → ObjDegree → ObjTitle →
//	            ObjLanguages → ObjMilitary → ObjAwards → ObjDeputy → ObjWork → ObjRelatives → ObjPhoto → Confirm
//
// FormReuse — saqlangan to'liq anketa bo'lsa: «Ha» bosilsa rezyumeda dizayn
// tanlashga (so'ng tasdiqlashga), obyektivkada — darhol tasdiqlashga o'tiladi.
// CVPhoto — dizaynda rasm o'rni bo'lsa (yoki maxsus dizaynda).

// isForm buyurtma anketa (rezyume yoki obyektivka) ekanini bildiradi.
func isForm(s *storage.Session) bool { return ai.WorkType(s.WorkType).IsForm() }

// isResume buyurtma rezyume ekanini bildiradi.
func isResume(s *storage.Session) bool { return ai.WorkType(s.WorkType) == ai.WorkResume }

// formOf sessiyadagi anketalarni o'qiydi.
func formOf(s *storage.Session) cv.Form { return cv.Decode(s.Form) }

// resumeOf sessiyadagi rezyumeni qaytaradi (yo'q bo'lsa — bo'sh).
func resumeOf(s *storage.Session) cv.Resume {
	if r := formOf(s).Resume; r != nil {
		return *r
	}
	return cv.Resume{}
}

// objectiveOf sessiyadagi obyektivkani qaytaradi (yo'q bo'lsa — bo'sh).
func objectiveOf(s *storage.Session) cv.Objective {
	if o := formOf(s).Objective; o != nil {
		return *o
	}
	return cv.Objective{}
}

// editResume sessiyadagi rezyumeni o'zgartiradi (fn xato qaytarsa — o'zgarmaydi).
func editResume(s *storage.Session, fn func(r *cv.Resume) error) error {
	f := formOf(s)
	r := *f.ResumeOrNew()
	if err := fn(&r); err != nil {
		return err
	}
	f.Resume = &r
	s.Form = f.Encode()
	return nil
}

// editObjective sessiyadagi obyektivkani o'zgartiradi (fn xato qaytarsa — o'zgarmaydi).
func editObjective(s *storage.Session, fn func(o *cv.Objective) error) error {
	f := formOf(s)
	o := *f.ObjectiveOrNew()
	if err := fn(&o); err != nil {
		return err
	}
	f.Objective = &o
	s.Form = f.Encode()
	return nil
}

// resetFormPart joriy ish turining anketasini tozalaydi (ikkinchisi qoladi).
func resetFormPart(s *storage.Session) {
	f := formOf(s)
	if isResume(s) {
		f.Resume = &cv.Resume{}
	} else {
		f.Objective = &cv.Objective{}
	}
	s.Form = f.Encode()
}

// formSaved joriy ish turining saqlangan anketasi to'liqligini bildiradi.
func formSaved(s *storage.Session) bool {
	f := formOf(s)
	if isResume(s) {
		return f.Resume.Complete()
	}
	return f.Objective.Complete()
}

// formTitle anketaning qisqa nomi (buyurtma va xabarlar uchun):
// "Aliyev Vali — Frontend dasturchi" yoki "Aliyev Vali Karimovich".
func formTitle(s *storage.Session) string {
	switch ai.WorkType(s.WorkType) {
	case ai.WorkResume:
		r := resumeOf(s)
		if r.Position != "" {
			return r.Name + " — " + r.Position
		}
		return r.Name
	case ai.WorkObjective:
		return objectiveOf(s).Name
	}
	return ""
}

// formName anketa egasining ismi.
func formName(s *storage.Session) string {
	if isResume(s) {
		return resumeOf(s).Name
	}
	return objectiveOf(s).Name
}

// formPhoto anketa rasmining Telegram file_id si (bo'sh — rasmsiz).
func formPhoto(s *storage.Session) string {
	switch ai.WorkType(s.WorkType) {
	case ai.WorkResume:
		return resumeOf(s).Photo
	case ai.WorkObjective:
		return objectiveOf(s).Photo
	}
	return ""
}

// sessionTopic buyurtma mavzusi: anketada — ism va lavozim.
func sessionTopic(s *storage.Session) string {
	if isForm(s) {
		return formTitle(s)
	}
	return s.Topic
}

// ---------------------------------------------------------------------------
// Javob tugmalari
// ---------------------------------------------------------------------------

// Anketa qadamlari tugmalari.
const (
	btnListDone    = "✅ Tayyor"
	btnListClear   = "🗑 Tozalash"
	btnNoExp       = "⏭ Tajribam yo'q"
	btnSkip        = "⏭ O'tkazib yuborish"
	btnNone        = "❌ Yo'q"
	btnNoPhoto     = "⏭ Rasmsiz"
	btnNoJob       = "⏭ Hozir ishlamayman"
	btnAIWrites    = "✨ O'zingiz yozib bering"
	btnSharePhone  = "📱 Raqamimni yuborish"
	btnNoParty     = "Partiyasiz"
	cbFormReuse    = "form_reuse" // data: yes | no
	formReuseYes   = "yes"
	formReuseNo    = "no"
	maxFormPhotoMB = 10
)

// answerKey javobni solishtirish uchun: kichik harflar, apostroflar bir xil,
// chetdagi tinish belgilari va emoji tugma belgilarisiz.
func answerKey(input string) string {
	v := strings.ToLower(normalizeSpaces(textutil.NormalizeApostrophes(input)))
	v = strings.TrimLeft(v, "✅🗑⏭❌✨📱\ufe0f ")
	return strings.Trim(v, ".!,; ")
}

// isAnswer javob tugma matniga (yoki uning so'z bilan yozilganiga) tengligini bildiradi.
func isAnswer(input string, variants ...string) bool {
	k := answerKey(input)
	for _, v := range variants {
		if k == answerKey(v) {
			return true
		}
	}
	return false
}

// listDoneWords — ro'yxatni yakunlash ma'nosidagi so'zlar.
var listDoneWords = []string{btnListDone, "tayyor", "bo'ldi", "boldi", "hammasi", "тайёр", "бўлди", "готово", "всё", "все", "done", "finish"}

// noneWords — "yo'q" ma'nosidagi javoblar (obyektivkada bo'sh maydon).
var noneWords = []string{btnNone, "yo'q", "yoq", "йўқ", "нет", "не имею", "no", "none", "-", "—", "mavjud emas", "yo'q mavjud emas"}

// isNone javob "yo'q" ekanini bildiradi.
func isNone(input string) bool { return isAnswer(input, noneWords...) }

// isSkip javob "o'tkazib yuborish" ekanini bildiradi.
func isSkip(input string) bool { return isAnswer(input, btnSkip) || isSkipAnswer(input) }

// ---------------------------------------------------------------------------
// Hujjat tiliga mos javob variantlari (obyektivka)
// ---------------------------------------------------------------------------

// objOptions — obyektivka tugmalaridagi qiymatlar hujjat tilida (tugma bosilsa,
// aynan shu matn hujjatga yoziladi).
type objOptions struct {
	nationalities []string
	education     []string
	parties       []string
	languages     []string
}

var objOptionsByLang = map[lang.Code]objOptions{
	lang.UzLatn: {
		nationalities: []string{"o'zbek", "rus", "tojik", "qozoq", "qoraqalpoq", "tatar", "qirg'iz", "turkman"},
		education:     []string{"oliy", "tugallanmagan oliy", "o'rta maxsus", "o'rta"},
		parties:       []string{"O'zLiDeP", "XDP", "«Milliy tiklanish» DP", "«Adolat» SDP", "O'zbekiston Ekologik partiyasi"},
		languages:     []string{"rus", "ingliz", "rus, ingliz"},
	},
	lang.UzCyrl: {
		nationalities: []string{"ўзбек", "рус", "тожик", "қозоқ", "қорақалпоқ", "татар", "қирғиз", "туркман"},
		education:     []string{"олий", "тугалланмаган олий", "ўрта махсус", "ўрта"},
		parties:       []string{"ЎзЛиДеП", "ХДП", "«Миллий тикланиш» ДП", "«Адолат» СДП", "Ўзбекистон Экологик партияси"},
		languages:     []string{"рус", "инглиз", "рус, инглиз"},
	},
	lang.Ru: {
		nationalities: []string{"узбек", "узбечка", "русский", "русская", "таджик", "казах", "каракалпак", "татарин"},
		education:     []string{"высшее", "неоконченное высшее", "среднее специальное", "среднее"},
		parties:       []string{"УзЛиДеП", "НДПУ", "ДП «Миллий тикланиш»", "СДПУ «Адолат»", "Экологическая партия Узбекистана"},
		languages:     []string{"русский", "английский", "русский, английский"},
	},
	lang.En: {
		nationalities: []string{"Uzbek", "Russian", "Tajik", "Kazakh", "Karakalpak", "Tatar", "Kyrgyz", "Turkmen"},
		education:     []string{"higher", "incomplete higher", "secondary specialized", "secondary"},
		parties:       []string{"UzLiDeP", "PDP", "Milliy Tiklanish DP", "Adolat SDP", "Ecological Party of Uzbekistan"},
		languages:     []string{"Russian", "English", "Russian, English"},
	},
	lang.De: {
		nationalities: []string{"usbekisch", "russisch", "tadschikisch", "kasachisch", "karakalpakisch", "tatarisch", "kirgisisch", "turkmenisch"},
		education:     []string{"Hochschulbildung", "unvollendete Hochschulbildung", "mittlere Fachbildung", "Sekundarbildung"},
		parties:       []string{"UzLiDeP", "VDPU", "DP «Milliy Tiklanish»", "SDP «Adolat»", "Ökologische Partei Usbekistans"},
		languages:     []string{"Russisch", "Englisch", "Russisch, Englisch"},
	},
}

// objOptionsFor hujjat tiliga mos variantlar (noma'lum til — o'zbekcha).
func objOptionsFor(s *storage.Session) objOptions {
	if o, ok := objOptionsByLang[lang.Get(s.Language).Code]; ok {
		return o
	}
	return objOptionsByLang[lang.UzLatn]
}

// isNoParty javob "partiyasiz" ekanini bildiradi (barcha tillarda).
func isNoParty(input string) bool {
	variants := []string{btnNoParty, "partiyasiz", "beportiyaviy"}
	for _, l := range lang.All() {
		variants = append(variants, l.Labels.Obj.NoParty)
	}
	variants = append(variants, "беспартийный", "беспартийная", "партиясиз")
	return isAnswer(input, variants...) || isNone(input)
}
