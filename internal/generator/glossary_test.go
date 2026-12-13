package generator

import (
	"fmt"
	"html"
	"strings"
	"testing"
)

// TestGlossarySlide — Deck.Glossary bo'lsa, mazmunli slaydlardan keyin,
// yakuniy slayddan oldin izohli lug'at slaydi chiziladi: sarlavha taqdimot
// tilida, ostida tillar juftligi, barcha atamalar, tarjimalar va izohlar —
// barcha tayyor va maxsus dizaynlarda.
func TestGlossarySlide(t *testing.T) {
	t.Parallel()
	g := newTestPPTX(t)
	decks := map[string]Deck{}
	for _, info := range Themes() {
		decks[info.ID] = SampleDeck(info.ID)
	}
	for i, spec := range SampleCustomSpecs() {
		decks[fmt.Sprintf("custom-%d", i+1)] = SampleCustomDeck(spec)
	}
	entries, pair := SampleGlossary()
	for name, d := range decks {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d.Lang, d.Glossary, d.GlossaryPair = "de", entries, pair
			files := buildAndRead(t, g, d)
			checkWellFormed(t, files)
			total := len(d.Slides) + extraSlides + 1
			checkStructure(t, files, total)

			slide := string(files[fmt.Sprintf("ppt/slides/slide%d.xml", total-1)])
			for _, want := range []string{"Glossar", "Deutsch — O", "die Künstliche Intelligenz", " — sun", "inson tafakkuriga xos", "die Personalisierung"} {
				if !strings.Contains(html.UnescapeString(slide), want) {
					t.Errorf("lug'at slaydida %q yo'q", want)
				}
			}
			last := string(files[fmt.Sprintf("ppt/slides/slide%d.xml", total)])
			if !strings.Contains(last, "Vielen Dank") {
				t.Errorf("yakuniy slayd lug'atdan keyin bo'lishi kerak")
			}
		})
	}
}

// TestGlossaryBeforeReferences — lug'at va adabiyotlar birga so'ralsa:
// xulosa → lug'at → adabiyotlar → yakuniy slayd; ikkalasi ham slaydlar soniga kiradi.
func TestGlossaryBeforeReferences(t *testing.T) {
	g := newTestPPTX(t)
	d := SampleDeck(DefaultTheme)
	d.Lang = "ru"
	d.Glossary, d.GlossaryPair = SampleGlossary()
	d.References = SampleReferences()
	files := buildAndRead(t, g, d)
	total := len(d.Slides) + extraSlides + 2
	checkStructure(t, files, total)
	gloss := html.UnescapeString(string(files[fmt.Sprintf("ppt/slides/slide%d.xml", total-2)]))
	refs := strings.ToLower(html.UnescapeString(string(files[fmt.Sprintf("ppt/slides/slide%d.xml", total-1)])))
	if !strings.Contains(gloss, "Глоссарий") || !strings.Contains(gloss, "der Algorithmus") {
		t.Errorf("oxiridan uchinchi slayd lug'at bo'lishi kerak")
	}
	if !strings.Contains(refs, "список использованной литературы") {
		t.Errorf("lug'atdan keyin adabiyotlar slaydi bo'lishi kerak")
	}
}

// TestGlossaryFewEntries — 4 tagacha atama bitta ustunda (bitta kartochka),
// ko'prog'i — ikki ustunda.
func TestGlossaryFewEntries(t *testing.T) {
	entries, _ := SampleGlossary()
	for _, n := range []int{1, 4, 5, 8} {
		c := newCanvas(paint{})
		layoutGlossary(themeByID(DefaultTheme), c, rect{0.8, 1.8, 11.7, 4.9}, entries[:n])
		want := 1
		if n > 4 {
			want = 2
		}
		if got := strings.Count(c.xml(""), "<p:txBody>"); got != want {
			t.Errorf("%d ta atama: %d ta matn bloki, kutilgan %d", n, got, want)
		}
	}
}

// TestNoGlossarySlide — lug'at bo'sh (yoki atamasi/tarjimasi bo'sh yozuvlar) —
// slayd qo'shilmaydi.
func TestNoGlossarySlide(t *testing.T) {
	g := newTestPPTX(t)
	d := SampleDeck(DefaultTheme)
	d.Lang = "de"
	d.Glossary = []GlossaryEntry{{Term: " ", Translation: "x"}, {Term: "der Begriff", Translation: ""}}
	files := buildAndRead(t, g, d)
	checkStructure(t, files, len(d.Slides)+extraSlides)
	if strings.Contains(slidesText(files), "Glossar") {
		t.Error("bo'sh lug'atda lug'at slaydi bo'lmasligi kerak")
	}
}

func TestCapGlossary(t *testing.T) {
	var in []GlossaryEntry
	for i := range maxGlossaryItems + 3 {
		in = append(in, GlossaryEntry{Term: fmt.Sprintf(" Begriff %d ", i), Translation: "atama"}, GlossaryEntry{Term: "x"})
	}
	got := capGlossary(in)
	if len(got) != maxGlossaryItems || got[0].Term != "Begriff 0" {
		t.Errorf("capGlossary = %+v", got)
	}
}
