// Package lang ish (taqdimot yoki hujjat) yoziladigan tillar va ularga mos
// qotirilgan yozuvlar: titul varaq/slayddagi "Bajardi", "Tekshirdi",
// hujjat bo'limlari sarlavhalari, yakuniy slayddagi minnatdorchilik va h.k.
//
// Bo'sh yoki noma'lum til kodi o'zbek (lotin) tili deb hisoblanadi — til
// tanlash qadami qo'shilishidan oldingi sessiya va buyurtmalar ham shu tufayli
// avvalgidek ishlaydi.
package lang

// Code — til identifikatori (bazada saqlanadi, qiymatlarni o'zgartirmang).
type Code string

const (
	UzLatn Code = "uz"      // o'zbek tili, lotin yozuvi
	UzCyrl Code = "uz-cyrl" // o'zbek tili, kirill yozuvi
	Ru     Code = "ru"      // rus tili
	En     Code = "en"      // ingliz tili
	De     Code = "de"      // nemis tili
)

// Labels — fayldagi qotirilgan yozuvlar.
type Labels struct {
	Student string // titulda talaba oldidagi yozuv (ikki nuqtasiz): "Bajardi"
	Teacher string // tekshiruvchi oldidagi yozuv: "Tekshirdi"
	Year    string // "Yil"
	Thanks  string // yakuniy slayd: "E'tiboringiz uchun rahmat!"
	Topic   string // hujjat titulida mavzu oldidagi yozuv: "Mavzu"
	// Glossary — taqdimotdagi izohli lug'at slaydi sarlavhasi: "Glossar".
	Glossary string

	// Hujjat bo'limlari (reja ichida — shu ko'rinishda, sarlavhada — katta harflar bilan).
	Plan         string
	Introduction string
	Conclusion   string
	References   string

	// YearFormat — hujjat titulidagi yil (fmt formati, %s — yil): "%s-yil".
	YearFormat string

	// Ish turlarining titulda ko'rinadigan nomlari.
	TitlePresentation string
	TitleIndependent  string
	TitlePractical    string
	TitleReferat      string

	// FigureFormat — hujjatdagi rasm raqami (fmt formati, %d — raqam): "%d-rasm.".
	FigureFormat string

	// Ministry — hujjat titulining yuqori qatori (vazirlik nomi) shu tilda.
	// O'zbekcha (lotin) qiymati DOCUMENT_HEADER ning standart qiymati bilan bir
	// xil: sozlamada standart nom turgan bo'lsa, boshqa tillarda tarjimasi chiqadi.
	Ministry string

	// CV — rezyume bo'limlari va yozuvlari.
	CV CVLabels
	// Obj — obyektivka (ma'lumotnoma) yozuvlari.
	Obj ObjLabels
}

// CVLabels — rezyumedagi qotirilgan yozuvlar.
type CVLabels struct {
	Profile    string // "O'zim haqimda"
	Experience string // "Ish tajribasi"
	Education  string // "Ta'lim"
	Skills     string // "Ko'nikmalar"
	Languages  string // "Tillar"
	Courses    string // "Sertifikatlar va kurslar"
	Contacts   string // "Aloqa"
	Phone      string // kontakt yozuvlari (yon panelda)
	Email      string
	City       string
	Links      string
	FileName   string // fayl nomi boshi: "Rezyume"
}

// ObjLabels — obyektivkadagi qotirilgan yozuvlar (rasmiy shakl maydonlari).
type ObjLabels struct {
	Title         string // "MA'LUMOTNOMA"
	BirthDate     string // "Tug'ilgan yili:"
	BirthPlace    string
	Nationality   string
	Party         string
	Education     string
	Graduated     string
	Specialty     string
	Degree        string
	AcademicTitle string
	Languages     string
	Military      string
	Awards        string
	Deputy        string
	Work          string // "MEHNAT FAOLIYATI"
	// RelativesTitle — ikkinchi sahifa sarlavhasi (fmt, %s — F.I.Sh.):
	// "%sning yaqin qarindoshlari haqida"; RelativesHeading — uning ostidagi
	// "MA'LUMOT" (HeadingFirst — rus, ingliz va nemis tillarida: avval "СВЕДЕНИЯ",
	// so'ng "о близких родственниках ...").
	RelativesTitle   string
	RelativesHeading string
	HeadingFirst     bool
	// Qarindoshlar jadvali ustunlari.
	Relation, Name, Birth, Job, Address string

	None    string // bo'sh maydon: "yo'q"
	NoParty string // bo'sh partiyaviylik: "partiyasiz"
	// Yillar: YearOne — bitta yil ("%s-y."), YearRange — davr ("%s-%s yy."),
	// Present — "hozirgi vaqtgacha" qisqartmasi ("h.v.").
	YearOne   string
	YearRange string
	Present   string
	Photo     string // rasm o'rni yozuvi: "3×4 rasm"
	FileName  string // fayl nomi boshi: "Obyektivka"
}

// Info — bitta til haqida ma'lumot.
type Info struct {
	Code   Code
	Button string // tanlash tugmasidagi matn
	Name   string // foydalanuvchiga ko'rinadigan nom (xulosada)
	Prompt string // AI promptidagi inglizcha nom
	OOXML  string // Word/PowerPoint imlo tekshiruvi tili
	// Flag — til bayrog'i (lug'at juftligi tugmalarida: "🇩🇪→🇺🇿").
	Flag string
	// Uz — tilning botdagi o'zbekcha nomi, kichik harf bilan: "nemischa"
	// (lug'at juftligi: "Nemischa–o'zbekcha").
	Uz string
	// Native — tilning o'z tilidagi nomi: "Deutsch" (lug'at slaydidagi
	// juftlik yozuvi: "Deutsch — O'zbekcha").
	Native string
	Labels Labels
}

var all = []Info{
	{
		Code: UzLatn, Button: "🇺🇿 O'zbekcha (lotin)", Name: "O'zbekcha (lotin)",
		Prompt: "Uzbek (Latin script)", OOXML: "uz-Latn-UZ",
		Flag: "🇺🇿", Uz: "o'zbekcha", Native: "O'zbekcha",
		Labels: Labels{
			Student: "Bajardi", Teacher: "Tekshirdi", Year: "Yil",
			Thanks: "E'tiboringiz uchun rahmat!", Topic: "Mavzu", Glossary: "Atamalar lug'ati",
			Plan: "Reja", Introduction: "Kirish", Conclusion: "Xulosa",
			References: "Foydalanilgan adabiyotlar", YearFormat: "%s-yil",
			TitlePresentation: "TAQDIMOT", TitleIndependent: "MUSTAQIL ISH", TitlePractical: "AMALIY TOPSHIRIQ",
			TitleReferat: "REFERAT", FigureFormat: "%d-rasm.",
			Ministry: "O'ZBEKISTON RESPUBLIKASI OLIY TA'LIM, FAN VA INNOVATSIYALAR VAZIRLIGI",
			CV: CVLabels{
				Profile: "O'zim haqimda", Experience: "Ish tajribasi", Education: "Ta'lim", Skills: "Ko'nikmalar",
				Languages: "Tillar", Courses: "Sertifikatlar va kurslar", Contacts: "Aloqa",
				Phone: "Telefon", Email: "Email", City: "Manzil", Links: "Havolalar", FileName: "Rezyume",
			},
			Obj: ObjLabels{
				Title: "MA'LUMOTNOMA", BirthDate: "Tug'ilgan yili:", BirthPlace: "Tug'ilgan joyi:",
				Nationality: "Millati:", Party: "Partiyaviyligi:", Education: "Ma'lumoti:", Graduated: "Tamomlagan:",
				Specialty: "Ma'lumoti bo'yicha mutaxassisligi:", Degree: "Ilmiy darajasi:", AcademicTitle: "Ilmiy unvoni:",
				Languages: "Qaysi chet tillarini biladi:", Military: "Harbiy (maxsus) unvoni:",
				Awards:         "Davlat mukofotlari bilan taqdirlanganmi (qanaqa):",
				Deputy:         "Xalq deputatlari respublika, viloyat, shahar va tuman Kengashi deputatimi yoki boshqa saylanadigan organlarning a'zosimi (to'liq ko'rsatilishi lozim):",
				Work:           "MEHNAT FAOLIYATI",
				RelativesTitle: "%sning yaqin qarindoshlari haqida", RelativesHeading: "MA'LUMOT",
				Relation: "Qarindoshligi", Name: "Familiyasi, ismi va otasining ismi", Birth: "Tug'ilgan yili va joyi",
				Job: "Ish joyi va lavozimi", Address: "Turar joyi",
				None: "yo'q", NoParty: "partiyasiz", YearOne: "%s-y.", YearRange: "%s-%s yy.", Present: "h.v.",
				Photo: "3×4 rasm", FileName: "Obyektivka",
			},
		},
	},
	{
		Code: UzCyrl, Button: "🇺🇿 Ўзбекча (кирилл)", Name: "Ўзбекча (кирилл)",
		Prompt: "Uzbek (Cyrillic script)", OOXML: "uz-Cyrl-UZ",
		Flag: "🇺🇿", Uz: "o'zbekcha (kirill)", Native: "Ўзбекча",
		Labels: Labels{
			Student: "Бажарди", Teacher: "Текширди", Year: "Йил",
			Thanks: "Эътиборингиз учун раҳмат!", Topic: "Мавзу", Glossary: "Атамалар луғати",
			Plan: "Режа", Introduction: "Кириш", Conclusion: "Хулоса",
			References: "Фойдаланилган адабиётлар", YearFormat: "%s йил",
			TitlePresentation: "ТАҚДИМОТ", TitleIndependent: "МУСТАҚИЛ ИШ", TitlePractical: "АМАЛИЙ ТОПШИРИҚ",
			TitleReferat: "РЕФЕРАТ", FigureFormat: "%d-расм.",
			Ministry: "ЎЗБЕКИСТОН РЕСПУБЛИКАСИ ОЛИЙ ТАЪЛИМ, ФАН ВА ИННОВАЦИЯЛАР ВАЗИРЛИГИ",
			CV: CVLabels{
				Profile: "Ўзим ҳақимда", Experience: "Иш тажрибаси", Education: "Таълим", Skills: "Кўникмалар",
				Languages: "Тиллар", Courses: "Сертификатлар ва курслар", Contacts: "Алоқа",
				Phone: "Телефон", Email: "Email", City: "Манзил", Links: "Ҳаволалар", FileName: "Резюме",
			},
			Obj: ObjLabels{
				Title: "МАЪЛУМОТНОМА", BirthDate: "Туғилган йили:", BirthPlace: "Туғилган жойи:",
				Nationality: "Миллати:", Party: "Партиявийлиги:", Education: "Маълумоти:", Graduated: "Тамомлаган:",
				Specialty: "Маълумоти бўйича мутахассислиги:", Degree: "Илмий даражаси:", AcademicTitle: "Илмий унвони:",
				Languages: "Қайси чет тилларини билади:", Military: "Ҳарбий (махсус) унвони:",
				Awards:         "Давлат мукофотлари билан тақдирланганми (қанақа):",
				Deputy:         "Халқ депутатлари республика, вилоят, шаҳар ва туман Кенгаши депутатими ёки бошқа сайланадиган органларнинг аъзосими (тўлиқ кўрсатилиши лозим):",
				Work:           "МЕҲНАТ ФАОЛИЯТИ",
				RelativesTitle: "%sнинг яқин қариндошлари ҳақида", RelativesHeading: "МАЪЛУМОТ",
				Relation: "Қариндошлиги", Name: "Фамилияси, исми ва отасининг исми", Birth: "Туғилган йили ва жойи",
				Job: "Иш жойи ва лавозими", Address: "Турар жойи",
				None: "йўқ", NoParty: "партиясиз", YearOne: "%s й.", YearRange: "%s-%s йй.", Present: "ҳ.в.",
				Photo: "3×4 расм", FileName: "Объективка",
			},
		},
	},
	{
		Code: Ru, Button: "🇷🇺 Русский", Name: "Русский",
		Prompt: "Russian", OOXML: "ru-RU",
		Flag: "🇷🇺", Uz: "ruscha", Native: "Русский",
		Labels: Labels{
			Student: "Выполнил(а)", Teacher: "Проверил(а)", Year: "Год",
			Thanks: "Спасибо за внимание!", Topic: "Тема", Glossary: "Глоссарий",
			Plan: "План", Introduction: "Введение", Conclusion: "Заключение",
			References: "Список использованной литературы", YearFormat: "%s г.",
			TitlePresentation: "ПРЕЗЕНТАЦИЯ", TitleIndependent: "САМОСТОЯТЕЛЬНАЯ РАБОТА", TitlePractical: "ПРАКТИЧЕСКОЕ ЗАДАНИЕ",
			TitleReferat: "РЕФЕРАТ", FigureFormat: "Рис. %d.",
			Ministry: "МИНИСТЕРСТВО ВЫСШЕГО ОБРАЗОВАНИЯ, НАУКИ И ИННОВАЦИЙ РЕСПУБЛИКИ УЗБЕКИСТАН",
			CV: CVLabels{
				Profile: "О себе", Experience: "Опыт работы", Education: "Образование", Skills: "Навыки",
				Languages: "Языки", Courses: "Сертификаты и курсы", Contacts: "Контакты",
				Phone: "Телефон", Email: "Email", City: "Город", Links: "Ссылки", FileName: "Резюме",
			},
			Obj: ObjLabels{
				Title: "СПРАВКА", BirthDate: "Дата рождения:", BirthPlace: "Место рождения:",
				Nationality: "Национальность:", Party: "Партийность:", Education: "Образование:", Graduated: "Окончил(а):",
				Specialty: "Специальность по образованию:", Degree: "Учёная степень:", AcademicTitle: "Учёное звание:",
				Languages: "Какими иностранными языками владеет:", Military: "Воинское (специальное) звание:",
				Awards:         "Имеет ли государственные награды (какие):",
				Deputy:         "Является ли народным депутатом, членом центральных, республиканских, областных, городских, районных и других выборных органов (указать полностью):",
				Work:           "ТРУДОВАЯ ДЕЯТЕЛЬНОСТЬ",
				RelativesTitle: "о близких родственниках %s", RelativesHeading: "СВЕДЕНИЯ", HeadingFirst: true,
				Relation: "Степень родства", Name: "Фамилия, имя, отчество", Birth: "Год и место рождения",
				Job: "Место работы и должность", Address: "Место жительства",
				None: "нет", NoParty: "беспартийный(ая)", YearOne: "%s г.", YearRange: "%s-%s гг.", Present: "н.в.",
				Photo: "фото 3×4", FileName: "Объективка",
			},
		},
	},
	{
		Code: En, Button: "🇬🇧 English", Name: "English",
		Prompt: "English", OOXML: "en-US",
		Flag: "🇬🇧", Uz: "inglizcha", Native: "English",
		Labels: Labels{
			Student: "Prepared by", Teacher: "Supervisor", Year: "Year",
			Thanks: "Thank you for your attention!", Topic: "Topic", Glossary: "Glossary",
			Plan: "Outline", Introduction: "Introduction", Conclusion: "Conclusion",
			References: "References", YearFormat: "%s",
			TitlePresentation: "PRESENTATION", TitleIndependent: "INDEPENDENT STUDY", TitlePractical: "PRACTICAL ASSIGNMENT",
			TitleReferat: "ESSAY", FigureFormat: "Figure %d.",
			Ministry: "MINISTRY OF HIGHER EDUCATION, SCIENCE AND INNOVATIONS OF THE REPUBLIC OF UZBEKISTAN",
			CV: CVLabels{
				Profile: "Profile", Experience: "Work experience", Education: "Education", Skills: "Skills",
				Languages: "Languages", Courses: "Certificates and courses", Contacts: "Contacts",
				Phone: "Phone", Email: "Email", City: "Location", Links: "Links", FileName: "Resume",
			},
			Obj: ObjLabels{
				Title: "PERSONAL DATA SHEET", BirthDate: "Date of birth:", BirthPlace: "Place of birth:",
				Nationality: "Nationality:", Party: "Party membership:", Education: "Education:", Graduated: "Graduated from:",
				Specialty: "Specialty:", Degree: "Academic degree:", AcademicTitle: "Academic title:",
				Languages: "Foreign languages:", Military: "Military (special) rank:",
				Awards:         "State awards (which):",
				Deputy:         "Deputy of a council or member of other elected bodies (specify in full):",
				Work:           "EMPLOYMENT HISTORY",
				RelativesTitle: "on close relatives of %s", RelativesHeading: "INFORMATION", HeadingFirst: true,
				Relation: "Relation", Name: "Full name", Birth: "Year and place of birth",
				Job: "Place of work and position", Address: "Place of residence",
				None: "none", NoParty: "non-partisan", YearOne: "%s", YearRange: "%s–%s", Present: "present",
				Photo: "3×4 photo", FileName: "Personal_data_sheet",
			},
		},
	},
	{
		Code: De, Button: "🇩🇪 Deutsch", Name: "Deutsch",
		Prompt: "German", OOXML: "de-DE",
		Flag: "🇩🇪", Uz: "nemischa", Native: "Deutsch",
		Labels: Labels{
			Student: "Verfasst von", Teacher: "Betreut von", Year: "Jahr",
			Thanks: "Vielen Dank für Ihre Aufmerksamkeit!", Topic: "Thema", Glossary: "Glossar",
			Plan: "Gliederung", Introduction: "Einleitung", Conclusion: "Fazit",
			References: "Literaturverzeichnis", YearFormat: "%s",
			TitlePresentation: "PRÄSENTATION", TitleIndependent: "SELBSTSTÄNDIGE ARBEIT", TitlePractical: "PRAKTISCHE AUFGABE",
			TitleReferat: "REFERAT", FigureFormat: "Abbildung %d.",
			Ministry: "MINISTERIUM FÜR HOCHSCHULBILDUNG, WISSENSCHAFT UND INNOVATIONEN DER REPUBLIK USBEKISTAN",
			CV: CVLabels{
				Profile: "Über mich", Experience: "Berufserfahrung", Education: "Ausbildung", Skills: "Kenntnisse",
				Languages: "Sprachen", Courses: "Zertifikate und Kurse", Contacts: "Kontakt",
				Phone: "Telefon", Email: "E-Mail", City: "Wohnort", Links: "Links", FileName: "Lebenslauf",
			},
			Obj: ObjLabels{
				Title: "PERSONALBOGEN", BirthDate: "Geburtsdatum:", BirthPlace: "Geburtsort:",
				Nationality: "Nationalität:", Party: "Parteizugehörigkeit:", Education: "Bildung:", Graduated: "Abschluss an:",
				Specialty: "Fachrichtung laut Abschluss:", Degree: "Akademischer Grad:", AcademicTitle: "Akademischer Titel:",
				Languages: "Fremdsprachenkenntnisse:", Military: "Militärischer (Sonder-)Dienstgrad:",
				Awards:         "Staatliche Auszeichnungen (welche):",
				Deputy:         "Abgeordnete(r) eines Rates oder Mitglied anderer gewählter Organe (vollständig angeben):",
				Work:           "BERUFLICHER WERDEGANG",
				RelativesTitle: "über nahe Angehörige von %s", RelativesHeading: "ANGABEN", HeadingFirst: true,
				Relation: "Beziehung", Name: "Vor- und Nachname", Birth: "Geburtsjahr, Geburtsort",
				Job: "Arbeitsstelle und Position", Address: "Wohnort",
				None: "keine", NoParty: "parteilos", YearOne: "%s", YearRange: "%s–%s", Present: "heute",
				Photo: "Foto 3×4", FileName: "Personalbogen",
			},
		},
	},
}

// All barcha tillarni tanlash tugmalari tartibida qaytaradi.
func All() []Info {
	out := make([]Info, len(all))
	copy(out, all)
	return out
}

// Find til kodini qidiradi.
func Find(code string) (Info, bool) {
	for _, l := range all {
		if string(l.Code) == code {
			return l, true
		}
	}
	return Info{}, false
}

// glossaryTargets — izohli lug'atda tarjima va izohlar yoziladigan tillar
// (tugmalar tartibida). Kirill o'zbekcha hozircha taklif qilinmaydi.
var glossaryTargets = []Code{UzLatn, Ru, En}

// GlossaryTargets taqdimot tiliga mos izohli lug'at tillarini qaytaradi:
// tarjima va izohlar shu tillardan birida yoziladi. O'zbekcha (lotin yoki
// kirill) taqdimotga lug'at taklif qilinmaydi — nil; boshqa tillarda
// taqdimot tilining o'zi ro'yxatga kirmaydi.
func GlossaryTargets(code string) []Info {
	l := Get(code)
	if l.Code == UzLatn || l.Code == UzCyrl {
		return nil
	}
	var out []Info
	for _, c := range glossaryTargets {
		if c != l.Code {
			out = append(out, Get(string(c)))
		}
	}
	return out
}

// FindGlossaryTarget target taqdimot tiliga (code) mos lug'at tili bo'lsa,
// uning ma'lumotini qaytaradi.
func FindGlossaryTarget(code, target string) (Info, bool) {
	for _, t := range GlossaryTargets(code) {
		if string(t.Code) == target {
			return t, true
		}
	}
	return Info{}, false
}

// Get til ma'lumotini qaytaradi; bo'sh yoki noma'lum kod — o'zbek (lotin).
func Get(code string) Info {
	if l, ok := Find(code); ok {
		return l
	}
	return all[0]
}
