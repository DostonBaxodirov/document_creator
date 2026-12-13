package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// goldenGlossary — nemischa taqdimot slaydlari bo'yicha nemischa–o'zbekcha
// lug'at so'rovi (golden prompt va testlar uchun).
func goldenGlossary() GlossaryRequest {
	return GlossaryRequest{
		Topic:    "Digitalisierung der Bildung",
		Language: "German",
		Target:   goldenLanguage,
		Slides: []Slide{
			{Layout: LayoutAgenda, Title: "Gliederung", Items: []SlideItem{
				{Heading: "Grundbegriffe", Text: "Was Digitalisierung im Bildungswesen bedeutet"},
				{Heading: "Werkzeuge", Text: "Lernplattformen und digitale Lehrmittel"},
			}},
			{Layout: LayoutDefinition, Title: "Digitale Bildung", Lead: "Digitale Bildung verbindet Pädagogik und Technologie.",
				Highlight: "Digitale Bildung ist der gezielte Einsatz digitaler Medien zur Unterstützung des Lehrens und Lernens.",
				Items:     []SlideItem{{Heading: "Medienkompetenz", Text: "Fähigkeit, Medien kritisch und verantwortungsvoll zu nutzen"}}},
			{Layout: LayoutComparison, Title: "Chancen und Risiken", Items: []SlideItem{
				{Heading: "Chancen", Points: []string{"flexibles Lernen", "individuelle Förderung"}},
				{Heading: "Risiken", Points: []string{"digitale Kluft", "Datenschutzprobleme"}},
			}},
			{Layout: LayoutFacts, Title: "Zahlen", Items: []SlideItem{{Value: "2019", Heading: "DigitalPakt Schule", Text: "Programm zur Ausstattung der Schulen"}}},
		},
	}
}

// glossaryAnswer — soxta model javobi: n ta yozuv.
func glossaryAnswer(n int) string {
	entries := make([]GlossaryEntry, n)
	for i := range entries {
		entries[i] = GlossaryEntry{Term: fmt.Sprintf("der Begriff %d", i+1), Translation: fmt.Sprintf("atama %d", i+1),
			Definition: "mavzuni tushunish uchun muhim bo'lgan asosiy tushuncha."}
	}
	raw, _ := json.Marshal(map[string]any{"entries": entries})
	return string(raw)
}

// TestGlossaryPrompt — promptda mavzu, ikkala til, slaydlar matni va nemis
// otlari artikli talabi bor; sxema strict rejimga mos.
func TestGlossaryPrompt(t *testing.T) {
	req := goldenGlossary()
	p := buildGlossaryPrompt(req)
	for _, want := range []string{
		`Topic: "Digitalisierung der Bildung"`,
		"Presentation language: German", "Glossary language: Uzbek (Latin script)",
		"2. Digitale Bildung: Digitale Bildung verbindet Pädagogik und Technologie.",
		"- Medienkompetenz — Fähigkeit, Medien kritisch",
		"- Risiken — digitale Kluft; Datenschutzprobleme",
		"- 2019 — DigitalPakt Schule — Programm",
		"- Digitale Bildung ist der gezielte Einsatz",
		"6-8 entries", "in German, in its dictionary form", "der, die or das",
		"its established equivalent in Uzbek (Latin script)",
		glossaryJSONShape,
	} {
		if !strings.Contains(p, want) {
			t.Errorf("promptda %q yo'q:\n%s", want, p)
		}
	}
	req.Language = "Russian"
	if p := buildGlossaryPrompt(req); strings.Contains(p, "der, die") {
		t.Errorf("ruscha taqdimotda nemis artikli talabi bo'lmasligi kerak:\n%s", p)
	}
	if !strings.Contains(glossarySystemPrompt, "JSON") || !strings.Contains(glossarySystemPrompt, scriptRules) {
		t.Error("tizim promptida JSON so'zi yoki imlo qoidasi yo'q")
	}
	s := glossarySchema()
	if got := s["required"].([]string); len(got) != 1 || got[0] != "entries" {
		t.Errorf("sxema required = %v", got)
	}
	entry := s["properties"].(map[string]any)["entries"].(map[string]any)["items"].(map[string]any)
	if got := entry["required"].([]string); strings.Join(got, ",") != "term,translation,definition" {
		t.Errorf("yozuv sxemasi required = %v", got)
	}
}

// TestGlossarySourceIsCapped — juda katta taqdimot matni ham chegaradan oshmaydi,
// """ blok chegarasini buzmaydi.
func TestGlossarySourceIsCapped(t *testing.T) {
	var slides []Slide
	for i := range 60 {
		slides = append(slides, Slide{Title: fmt.Sprintf(`Slayd """%d`, i), Lead: strings.Repeat("so'z ", 60),
			Items: []SlideItem{{Heading: "h", Text: strings.Repeat("matn ", 200)}}})
	}
	src := glossarySource(slides)
	if n := len([]rune(src)); n > maxGlossarySourceRunes {
		t.Errorf("manba %d belgi, chegara %d", n, maxGlossarySourceRunes)
	}
	p := buildGlossaryPrompt(GlossaryRequest{Topic: "T", Language: "English", Target: "Russian", Slides: slides})
	if strings.Count(p, `"""`) != 2 {
		t.Errorf("promptda \"\"\" bloki buzilgan: %d ta", strings.Count(p, `"""`))
	}
}

// TestGenerateGlossaryCleans — javob tozalanadi: bo'sh, takroriy va xizmat
// iborali yozuvlar tashlanadi, ro'yxat belgilari olib tashlanadi, ko'pi bilan
// maxGlossaryEntries ta qoladi.
func TestGenerateGlossaryCleans(t *testing.T) {
	entries := []GlossaryEntry{
		{Term: "1. die Digitalisierung:", Translation: "**raqamlashtirish**", Definition: "jarayonlarni raqamli texnologiyalarga o'tkazish."},
		{Term: "die digitalisierung", Translation: "raqamlashtirish", Definition: "takror"},
		{Term: "", Translation: "bo'sh atama", Definition: "x"},
		{Term: "die Lernplattform", Translation: "", Definition: "tarjimasiz"},
		{Term: "die Medienkompetenz", Translation: "media savodxonlik", Definition: "Eslatma: ma'lumotlarni tekshiring."},
	}
	for i := range 10 {
		entries = append(entries, GlossaryEntry{Term: fmt.Sprintf("der Begriff %d", i), Translation: "atama", Definition: "izoh."})
	}
	raw, _ := json.Marshal(map[string]any{"entries": entries})
	p := &cannedProvider{answers: []string{string(raw)}}
	got, err := testClient(p).GenerateGlossary(context.Background(), goldenGlossary())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != maxGlossaryEntries {
		t.Fatalf("%d ta atama, kutilgan %d: %+v", len(got), maxGlossaryEntries, got)
	}
	if got[0] != (GlossaryEntry{Term: "die Digitalisierung", Translation: "raqamlashtirish", Definition: "jarayonlarni raqamli texnologiyalarga o'tkazish."}) {
		t.Errorf("birinchi atama tozalanmagan: %+v", got[0])
	}
	for _, e := range got[1:] {
		if !strings.HasPrefix(e.Term, "der Begriff") {
			t.Errorf("tashlanishi kerak bo'lgan yozuv qolgan: %+v", e)
		}
	}
	if len(p.tasks) != 1 || p.tasks[0].op != "glossary" || p.tasks[0].schema == nil || p.tasks[0].system != glossarySystemPrompt {
		t.Errorf("so'rov noto'g'ri: %d ta, op=%q", len(p.tasks), p.tasks[0].op)
	}
}

// TestGenerateGlossaryRetriesWhenShort — atamalar kam bo'lsa bir marta qayta
// so'raladi; ikkinchisi ham kam bo'lsa — eng to'liq natija qaytadi.
func TestGenerateGlossaryRetriesWhenShort(t *testing.T) {
	p := &cannedProvider{answers: []string{glossaryAnswer(3), glossaryAnswer(4)}}
	got, err := testClient(p).GenerateGlossary(context.Background(), goldenGlossary())
	if err != nil {
		t.Fatal(err)
	}
	if len(p.tasks) != 2 || len(got) != 4 {
		t.Errorf("so'rovlar: %d, atamalar: %d; kutilgan 2 va 4", len(p.tasks), len(got))
	}

	p = &cannedProvider{answers: []string{glossaryAnswer(7)}}
	if got, err := testClient(p).GenerateGlossary(context.Background(), goldenGlossary()); err != nil || len(got) != 7 || len(p.tasks) != 1 {
		t.Errorf("to'liq javob: %d ta atama, %d ta so'rov, err=%v", len(got), len(p.tasks), err)
	}
}

func TestGenerateGlossaryErrors(t *testing.T) {
	ok := goldenGlossary()
	for name, req := range map[string]GlossaryRequest{
		"mavzusiz":    {Language: ok.Language, Target: ok.Target, Slides: ok.Slides},
		"tilsiz":      {Topic: ok.Topic, Target: ok.Target, Slides: ok.Slides},
		"tarjimasiz":  {Topic: ok.Topic, Language: ok.Language, Slides: ok.Slides},
		"slaydlarsiz": {Topic: ok.Topic, Language: ok.Language, Target: ok.Target},
	} {
		p := &cannedProvider{answers: []string{glossaryAnswer(8)}}
		if _, err := testClient(p).GenerateGlossary(context.Background(), req); err == nil || len(p.tasks) != 0 {
			t.Errorf("%s: xato kutilgan (err=%v, so'rovlar=%d)", name, err, len(p.tasks))
		}
	}
	p := &cannedProvider{answers: []string{`{"entries": [{"term": "", "translation": "x", "definition": ""}]}`}}
	if _, err := testClient(p).GenerateGlossary(context.Background(), ok); err == nil {
		t.Error("birorta ham to'liq atama bo'lmasa xato kutilgan")
	}
}
