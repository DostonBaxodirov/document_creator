package generator

import (
	"fmt"
	"strings"
	"testing"
)

// TestReferencesSlide — Deck.References bo'lsa, mazmunli slaydlardan keyin,
// yakuniy slayddan oldin "Foydalanilgan adabiyotlar" slaydi chiziladi:
// raqamlangan yozuvlar bilan, barcha tayyor va maxsus dizaynlarda.
func TestReferencesSlide(t *testing.T) {
	t.Parallel()
	g := newTestPPTX(t)
	decks := map[string]Deck{}
	for _, info := range Themes() {
		decks[info.ID] = SampleDeck(info.ID)
	}
	for i, spec := range SampleCustomSpecs() {
		decks[fmt.Sprintf("custom-%d", i+1)] = SampleCustomDeck(spec)
	}
	refs := SampleReferences()
	for name, d := range decks {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d.References = refs
			files := buildAndRead(t, g, d)
			checkWellFormed(t, files)
			total := len(d.Slides) + extraSlides + 1
			checkStructure(t, files, total)

			slide := string(files[fmt.Sprintf("ppt/slides/slide%d.xml", total-1)])
			if !strings.Contains(strings.ToLower(slide), "foydalanilgan adabiyotlar") {
				t.Errorf("oxiridan oldingi slaydda adabiyotlar sarlavhasi yo'q")
			}
			for _, want := range []string{"Russell S., Norvig P.", "Luckin R."} {
				if !strings.Contains(slide, want) {
					t.Errorf("adabiyotlar slaydida %q yo'q", want)
				}
			}
			if n := strings.Count(slide, `<a:buAutoNum type="arabicPeriod"/>`); n != len(refs) {
				t.Errorf("raqamlangan yozuvlar: %d ta, kutilgan %d", n, len(refs))
			}
			last := string(files[fmt.Sprintf("ppt/slides/slide%d.xml", total)])
			if !strings.Contains(last, "tiboringiz uchun rahmat") {
				t.Errorf("yakuniy slayd adabiyotlardan keyin bo'lishi kerak")
			}
		})
	}
}

// TestReferencesSlideLanguage — adabiyotlar sarlavhasi taqdimot tilida.
func TestReferencesSlideLanguage(t *testing.T) {
	g := newTestPPTX(t)
	d := SampleDeck(DefaultTheme)
	d.Lang, d.References = "ru", SampleReferences()
	text := strings.ToLower(slidesText(buildAndRead(t, g, d)))
	if !strings.Contains(text, "список использованной литературы") {
		t.Errorf("ruscha adabiyotlar sarlavhasi yo'q")
	}
	if strings.Contains(text, "foydalanilgan adabiyotlar") {
		t.Errorf("ruscha taqdimotda o'zbekcha sarlavha qolgan")
	}
}

// TestNoReferencesSlide — adabiyotlar bo'sh (yoki faqat bo'sh yozuvlar) —
// slayd qo'shilmaydi.
func TestNoReferencesSlide(t *testing.T) {
	g := newTestPPTX(t)
	d := SampleDeck(DefaultTheme)
	d.References = []string{" ", ""}
	files := buildAndRead(t, g, d)
	checkStructure(t, files, len(d.Slides)+extraSlides)
	if strings.Contains(strings.ToLower(slidesText(files)), "foydalanilgan adabiyotlar") {
		t.Error("bo'sh ro'yxatda adabiyotlar slaydi bo'lmasligi kerak")
	}
}

func TestCapReferences(t *testing.T) {
	var in []string
	for i := range maxReferenceItems + 4 {
		in = append(in, fmt.Sprintf("Muallif %d. Kitob.", i), "  ")
	}
	got := capReferences(in)
	if len(got) != maxReferenceItems || got[0] != "Muallif 0. Kitob." {
		t.Errorf("capReferences = %q", got)
	}
}
