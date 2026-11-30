package generator

// resume_theme.go — rezyume dizaynlari: 8 ta tayyor dizayn (ResumeThemes) va
// AI maxsus dizayni (ResumeSpec). Dizaynlar maket (bir ustun, yon panel,
// banner), sarlavha uslubi, shriftlar, ranglar, rasm shakli va ko'nikmalar
// ko'rinishi bilan farq qiladi.

import (
	"slices"
	"strings"

	"telegram-presentation-bot/internal/design"
)

// Tayyor rezyume dizaynlari identifikatorlari (sessions.design da saqlanadi —
// o'zgartirmang). AI maxsus dizayni — ResumeThemeCustom.
const (
	ResumeThemeClassic   = "cv_classic"
	ResumeThemeModern    = "cv_modern"
	ResumeThemeMinimal   = "cv_minimal"
	ResumeThemeCorporate = "cv_corporate"
	ResumeThemeCreative  = "cv_creative"
	ResumeThemeElegant   = "cv_elegant"
	ResumeThemeTech      = "cv_tech"
	ResumeThemeATS       = "cv_ats"

	// ResumeThemeCustom — AI foydalanuvchi lavozimi va istaklariga mos dizayn yaratadi.
	ResumeThemeCustom = "cv_custom"
)

// ResumeSpec — AI yaratgan rezyume dizayni (design.ResumeSpec).
type ResumeSpec = design.ResumeSpec

// ResumeTheme — tayyor rezyume dizaynining foydalanuvchiga ko'rinishi.
type ResumeTheme struct {
	ID          string
	Emoji       string
	Name        string
	Description string
	// Photo — dizaynda rasm o'rni bor (bot rasm so'raydi).
	Photo bool
}

// resumeStyle — rezyumeni chizish uchun aniq uslub.
type resumeStyle struct {
	layout   string // design.ResumeLayout*
	header   string // design.ResumeHeader* (bir ustunli maketda)
	heading  string // design.ResumeHeading*
	skills   string // design.ResumeSkills*
	photo    string // design.ResumePhoto* yoki "" (rasm o'rni yo'q)
	headFont string
	bodyFont string
	text     string // asosiy matn
	muted    string // davr va kompaniya
	primary  string // ism va sarlavhalar
	accent   string // chiziqlar va urg'ular
	panel    string // yon panel yoki banner foni
	tag      string // teg foni
	nameSize int    // pt
	bodySize int    // half-point
	ornament bool   // ism ostida ◆ bezak (nafis dizayn)
	plain    bool   // ATS: jadvalsiz va rangsiz
}

// resumeThemes — tayyor dizaynlar (tanlash tartibida) va ularning uslubi.
var resumeThemes = []struct {
	ResumeTheme
	style resumeStyle
}{
	{
		ResumeTheme{ResumeThemeClassic, "📜", "Klassik", "an'anaviy bir ustun, serif shrift, qat'iy uslub", false},
		resumeStyle{layout: design.ResumeLayoutSingle, header: design.ResumeHeaderCenter, heading: design.ResumeHeadingRule,
			skills: design.ResumeSkillsInline, headFont: "Georgia", bodyFont: "Georgia",
			text: "222222", muted: "5F6368", primary: "1F2937", accent: "1F2937", nameSize: 26, bodySize: 21},
	},
	{
		ResumeTheme{ResumeThemeModern, "💼", "Zamonaviy", "to'q ko'k yon panel, rasm bilan", true},
		resumeStyle{layout: design.ResumeLayoutSidebar, header: design.ResumeHeaderLeft, heading: design.ResumeHeadingBar,
			skills: design.ResumeSkillsBullets, photo: design.ResumePhotoCircle, headFont: "Calibri", bodyFont: "Calibri",
			text: "2B2B2B", muted: "667085", primary: "1E3A5F", accent: "2E86DE", panel: "1E3A5F", nameSize: 28, bodySize: 21},
	},
	{
		ResumeTheme{ResumeThemeMinimal, "⚪", "Minimal", "ko'p bo'sh joy, nozik zangori urg'u", false},
		resumeStyle{layout: design.ResumeLayoutSingle, header: design.ResumeHeaderLeft, heading: design.ResumeHeadingPlain,
			skills: design.ResumeSkillsInline, headFont: "Segoe UI", bodyFont: "Segoe UI",
			text: "2D2D2D", muted: "6B7280", primary: "111827", accent: "0F766E", nameSize: 30, bodySize: 20},
	},
	{
		ResumeTheme{ResumeThemeCorporate, "🏢", "Korporativ", "tepada to'q ko'k banner, rasm bilan", true},
		resumeStyle{layout: design.ResumeLayoutBanner, header: design.ResumeHeaderLeft, heading: design.ResumeHeadingRule,
			skills: design.ResumeSkillsInline, photo: design.ResumePhotoSquare, headFont: "Cambria", bodyFont: "Calibri",
			text: "262626", muted: "5B6573", primary: "0B3D91", accent: "B8902B", panel: "0B3D91", nameSize: 26, bodySize: 21},
	},
	{
		ResumeTheme{ResumeThemeCreative, "🎨", "Ijodiy", "o'ngda och marjon panel, rangli teglar", true},
		resumeStyle{layout: design.ResumeLayoutSidebarRight, header: design.ResumeHeaderLeft, heading: design.ResumeHeadingBand,
			skills: design.ResumeSkillsTags, photo: design.ResumePhotoCircle, headFont: "Century Gothic", bodyFont: "Century Gothic",
			text: "2E2A28", muted: "7A6A64", primary: "C2410C", accent: "C2410C", panel: "FDEDE6", nameSize: 26, bodySize: 19},
	},
	{
		ResumeTheme{ResumeThemeElegant, "✒️", "Nafis", "Garamond shrift, oltin bezaklar, markazda", false},
		resumeStyle{layout: design.ResumeLayoutSingle, header: design.ResumeHeaderCenter, heading: design.ResumeHeadingCenter,
			skills: design.ResumeSkillsInline, headFont: "Garamond", bodyFont: "Garamond",
			text: "2B2522", muted: "6F625A", primary: "3E2723", accent: "A8803F", nameSize: 30, bodySize: 22, ornament: true},
	},
	{
		ResumeTheme{ResumeThemeTech, "💻", "Texno", "qora yon panel, yashil urg'u, kod uslubi", true},
		resumeStyle{layout: design.ResumeLayoutSidebar, header: design.ResumeHeaderLeft, heading: design.ResumeHeadingCode,
			skills: design.ResumeSkillsTags, photo: design.ResumePhotoSquare, headFont: "Consolas", bodyFont: "Segoe UI",
			text: "1F2937", muted: "64748B", primary: "0F172A", accent: "15803D", panel: "0F172A", nameSize: 26, bodySize: 20},
	},
	{
		ResumeTheme{ResumeThemeATS, "🤖", "ATS (xalqaro)", "jadvalsiz va rangsiz — avtomatik saralash tizimlari uchun", false},
		resumeStyle{layout: design.ResumeLayoutSingle, header: design.ResumeHeaderLeft, heading: design.ResumeHeadingRule,
			skills: design.ResumeSkillsInline, headFont: "Arial", bodyFont: "Arial",
			text: "000000", muted: "000000", primary: "000000", accent: "000000", nameSize: 22, bodySize: 21, plain: true},
	},
}

// ResumeThemes tayyor rezyume dizaynlari ro'yxati.
func ResumeThemes() []ResumeTheme {
	out := make([]ResumeTheme, len(resumeThemes))
	for i, t := range resumeThemes {
		out[i] = t.ResumeTheme
	}
	return out
}

// FindResumeTheme tayyor rezyume dizaynini ID bo'yicha topadi.
func FindResumeTheme(id string) (ResumeTheme, bool) {
	for _, t := range resumeThemes {
		if t.ID == id {
			return t.ResumeTheme, true
		}
	}
	return ResumeTheme{}, false
}

// resumeStyleFor rezyume uslubini qaytaradi: maxsus dizayn (spec bo'lsa),
// tayyor dizayn yoki (noma'lum ID) Klassik.
func resumeStyleFor(themeID string, spec *ResumeSpec) resumeStyle {
	if spec != nil {
		return resumeSpecStyle(spec)
	}
	for _, t := range resumeThemes {
		if t.ID == themeID {
			return t.style
		}
	}
	return resumeThemes[0].style
}

// resumeSpecStyle AI qiymatlarini tekshiradi: noma'lum variant — standart
// qiymat, ranglar oq qog'ozda (va panel ustida) o'qiladigan qilinadi.
func resumeSpecStyle(sp *ResumeSpec) resumeStyle {
	oneOf := func(v string, list []string, def string) string {
		v = strings.ToLower(strings.TrimSpace(v))
		if slices.Contains(list, v) {
			return v
		}
		return def
	}
	font := func(v, def string) string {
		for _, f := range design.ResumeFonts {
			if strings.EqualFold(strings.TrimSpace(v), f) {
				return f
			}
		}
		return def
	}
	hex := func(v, def string) string {
		if h, ok := design.ParseHex(v); ok {
			return h
		}
		return def
	}
	st := resumeStyle{
		layout:   oneOf(sp.Layout, design.ResumeLayouts, design.ResumeLayoutSidebar),
		header:   oneOf(sp.Header, design.ResumeHeaders, design.ResumeHeaderLeft),
		heading:  oneOf(sp.Heading, design.ResumeHeadings, design.ResumeHeadingRule),
		skills:   oneOf(sp.Skills, design.ResumeSkills, design.ResumeSkillsInline),
		photo:    oneOf(sp.Photo, design.ResumePhotos, design.ResumePhotoCircle),
		headFont: font(sp.HeadingFont, "Calibri"),
		bodyFont: font(sp.BodyFont, "Calibri"),
		text:     "262626",
		muted:    "667085",
		nameSize: 28,
		bodySize: 21,
	}
	// Sarlavha va urg'u ranglari oq qog'ozda aniq o'qilsin (kamida 4.5:1).
	st.primary = ensureContrast(hex(sp.Primary, "1F3A5F"), []string{"FFFFFF"}, 4.5, "000000")
	st.accent = ensureContrast(hex(sp.Accent, st.primary), []string{"FFFFFF"}, 3.0, "000000")
	st.panel = hex(sp.Panel, st.primary)
	return st
}

// panelDark yon panel yoki banner foni to'q (ustidagi matn oq) ekanini bildiradi.
func (st resumeStyle) panelDark() bool { return st.panel != "" && relLum(st.panel) < 0.35 }

// panelText panel ustidagi asosiy matn rangi.
func (st resumeStyle) panelText() string {
	if st.panelDark() {
		return "FFFFFF"
	}
	return ensureContrast(st.text, []string{st.panel}, 7, "000000")
}

// panelMuted panel ustidagi ikkinchi darajali matn (sarlavha chizig'i, izohlar).
func (st resumeStyle) panelMuted() string {
	if st.panelDark() {
		return mixHex(st.panel, "FFFFFF", 0.72)
	}
	return ensureContrast(st.muted, []string{st.panel}, 4.5, "000000")
}

// panelAccent panel ustidagi urg'u rangi (sarlavhalar): to'q panelda — och
// urg'u, och panelda — asosiy rang.
func (st resumeStyle) panelAccent() string {
	if st.panelDark() {
		return ensureContrast(st.accent, []string{st.panel}, 4.5, "FFFFFF")
	}
	return ensureContrast(st.primary, []string{st.panel}, 4.5, "000000")
}

// tagFill teg foni (urg'u rangining juda och ko'rinishi).
func (st resumeStyle) tagFill(onPanel bool) string {
	switch {
	case onPanel && st.panelDark():
		return mixHex(st.panel, "FFFFFF", 0.18)
	case onPanel:
		return "FFFFFF" // och panelda och teg ajralmaydi — oq teg
	}
	if st.tag != "" {
		return st.tag
	}
	return mixHex(st.accent, "FFFFFF", 0.86)
}
