package ai

// glossary.go — taqdimot oxiridagi izohli lug'at: slaydlarda ishlatilgan
// asosiy atamalar va kalit so'zlar (taqdimot tilida), ularning tarjimasi va
// qisqa izohi (foydalanuvchi tanlagan tilda). Masalan, nemischa taqdimotda:
// "die Digitalisierung — raqamlashtirish: ...".
//
// Lug'at slaydlar yozilib bo'lgach alohida kichik so'rov bilan tuziladi:
// atamalar aynan slaydlar matnidan olinadi, taqdimot promptlari esa
// o'zgarmaydi. Slaydni generator o'zi chizadi.

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"telegram-presentation-bot/internal/textutil"
)

// GlossaryRequest — izohli lug'at so'rovi.
type GlossaryRequest struct {
	Topic string
	// Language — taqdimot (atamalar) tili, inglizcha nom: "German".
	Language string
	// Target — tarjima va izohlar tili, inglizcha nom: "Uzbek (Latin script)".
	Target string
	// Slides — yozilgan slaydlar: atamalar shulardan tanlanadi.
	Slides []Slide
}

// GlossaryEntry — lug'atdagi bitta atama.
type GlossaryEntry struct {
	Term        string `json:"term"`        // taqdimot tilida: "die Digitalisierung"
	Translation string `json:"translation"` // tanlangan tilda: "raqamlashtirish"
	Definition  string `json:"definition"`  // tanlangan tilda qisqa izoh
}

// Lug'at cheklovlari: hammasi bitta slaydga (ikki ustunda) sig'ishi kerak.
const (
	minGlossaryEntries     = 6
	maxGlossaryEntries     = 8
	maxGlossaryTermRunes   = 60
	maxGlossaryTransRunes  = 60
	maxGlossaryDefRunes    = 160
	maxGlossarySourceRunes = 12000 // promptga qo'shiladigan slaydlar matni
	maxGlossaryItemRunes   = 220   // slayddagi bitta element izohi (promptda)
)

// glossarySystemPrompt — izohli lug'at uchun tizim prompti.
const glossarySystemPrompt = `You are an expert terminologist and translator who compiles bilingual glossaries of key terms for university presentations in Uzbekistan.

Strict output rules:
- Respond with ONE valid JSON object and nothing else: no markdown fences, no comments, no extra text.
- Terms are written in the presentation language; translations and definitions are written in the glossary language given in the task.
- Translations are the established equivalents used in textbooks and academic literature, never word-for-word calques. Definitions are accurate, neutral and concise.
- Do not put markdown (*, **, #), emojis, bullet symbols or numbering at the start of any text field.
- Never add notes, comments or advice addressed to the reader.
- ` + scriptRules

// glossaryJSONShape — javob shakli.
const glossaryJSONShape = `JSON shape: {"entries": [{"term": string, "translation": string, "definition": string}]}`

// buildGlossaryPrompt — lug'at so'rovi: mavzu, tillar va slaydlar matni.
func buildGlossaryPrompt(req GlossaryRequest) string {
	language, target := strings.TrimSpace(req.Language), strings.TrimSpace(req.Target)
	var b strings.Builder
	fmt.Fprintf(&b, "Topic: %q\n", strings.TrimSpace(req.Topic))
	fmt.Fprintf(&b, "Presentation language: %s\nGlossary language: %s\n\n", language, target)
	b.WriteString("Slides of the presentation:\n" + fenced(glossarySource(req.Slides)) + "\n\n")

	form := "nouns in the singular"
	if strings.HasPrefix(language, "German") {
		form += "; German nouns with the definite article der, die or das"
	}
	fmt.Fprintf(&b, "Compile a glossary of the key terms and keywords of this presentation.\n"+
		"\"entries\": %d-%d entries, ordered alphabetically by \"term\":\n", minGlossaryEntries, maxGlossaryEntries)
	fmt.Fprintf(&b, "- \"term\": a subject-specific term or keyword used in the slides, in %s, in its dictionary form (%s), 1-4 words.\n", language, form)
	fmt.Fprintf(&b, "- \"translation\": its established equivalent in %s, 1-4 words.\n", target)
	fmt.Fprintf(&b, "- \"definition\": what the term means in this topic, in %s, 8-16 words; it does not repeat the translation.\n", target)
	b.WriteString("Choose the terms that matter most for understanding the topic and that a student may not know. " +
		"No proper names, people's names, dates, numbers or everyday words; no duplicates.\n\n")
	b.WriteString(glossaryJSONShape)
	return b.String()
}

// glossarySource slaydlar matnini promptga ixcham ko'rinishda yig'adi:
// sarlavha, kirish gapi, elementlar va asosiy fikr (maxGlossarySourceRunes
// belgigacha).
func glossarySource(slides []Slide) string {
	var b strings.Builder
	for i, s := range slides {
		fmt.Fprintf(&b, "%d. %s", i+1, s.Title)
		if s.Lead != "" {
			b.WriteString(": " + s.Lead)
		}
		b.WriteString("\n")
		for _, it := range s.Items {
			text := it.Text
			if text == "" {
				text = strings.Join(it.Points, "; ")
			}
			line := strings.Trim(strings.Join(nonBlank(it.Value, it.Heading, textutil.Truncate(text, maxGlossaryItemRunes)), " — "), " ")
			if line != "" {
				b.WriteString("- " + line + "\n")
			}
		}
		if s.Highlight != "" {
			b.WriteString("- " + s.Highlight + "\n")
		}
	}
	return textutil.Truncate(strings.TrimSpace(b.String()), maxGlossarySourceRunes)
}

// nonBlank bo'sh bo'lmagan satrlarni qaytaradi.
func nonBlank(in ...string) []string {
	out := in[:0:0]
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// fenced matnni """ ... """ bloki ichida qaytaradi (matndagi """ blok
// chegarasini buzmasligi uchun almashtiriladi).
func fenced(text string) string {
	for strings.Contains(text, `"""`) {
		text = strings.ReplaceAll(text, `"""`, `"`)
	}
	return "\"\"\"\n" + text + "\n\"\"\""
}

func glossarySchema() map[string]any {
	entry := Object(map[string]any{
		"term":        String(),
		"translation": String(),
		"definition":  String(),
	}, "term", "translation", "definition")
	return Object(map[string]any{"entries": Array(entry)}, "entries")
}

// GenerateGlossary slaydlar asosida izohli lug'at tuzadi. Atamalar kam
// bo'lsa bir marta qayta uriniladi; baribir kam bo'lsa — borlari qaytariladi.
func (c *Client) GenerateGlossary(ctx context.Context, req GlossaryRequest) ([]GlossaryEntry, error) {
	if strings.TrimSpace(req.Topic) == "" {
		return nil, errors.New("ai: mavzu bo'sh")
	}
	if strings.TrimSpace(req.Language) == "" || strings.TrimSpace(req.Target) == "" {
		return nil, errors.New("ai: lug'at tillari berilmagan")
	}
	if len(req.Slides) == 0 {
		return nil, errors.New("ai: lug'at uchun slaydlar yo'q")
	}
	t := task{system: glossarySystemPrompt, user: buildGlossaryPrompt(req), schema: glossarySchema()}
	return generateJSON(ctx, c, "glossary", t, minGlossaryEntries, func(raw string) ([]GlossaryEntry, int, error) {
		entries, err := parseGlossary(raw)
		if err != nil {
			return nil, 0, err
		}
		return entries, len(entries), nil
	})
}

// parseGlossary AI javobini o'qiydi va tozalaydi.
func parseGlossary(raw string) ([]GlossaryEntry, error) {
	var out struct {
		Entries []GlossaryEntry `json:"entries"`
	}
	if err := decodeJSON(raw, &out, &out.Entries); err != nil {
		return nil, err
	}
	entries := cleanGlossary(out.Entries)
	if len(entries) == 0 {
		return nil, errors.New("javobda birorta ham to'liq atama yo'q")
	}
	return entries, nil
}

// cleanGlossary matnlarni tozalaydi: atamasi yoki tarjimasi bo'sh, takroriy
// yoki xizmat iborali yozuvlar tashlanadi, uzunliklar cheklanadi; ko'pi
// bilan maxGlossaryEntries ta.
func cleanGlossary(in []GlossaryEntry) []GlossaryEntry {
	out := make([]GlossaryEntry, 0, min(len(in), maxGlossaryEntries))
	seen := map[string]bool{}
	for _, e := range in {
		e.Term = textutil.Truncate(strings.TrimRight(cleanText(e.Term), ":;,.—–- "), maxGlossaryTermRunes)
		e.Translation = textutil.Truncate(strings.TrimRight(cleanText(e.Translation), ":;,.—–- "), maxGlossaryTransRunes)
		e.Definition = textutil.Truncate(cleanText(e.Definition), maxGlossaryDefRunes)
		key := strings.ToLower(e.Term)
		if e.Term == "" || e.Translation == "" || seen[key] || isMeta(e.Term+" "+e.Translation+" "+e.Definition) {
			continue
		}
		seen[key] = true
		out = append(out, e)
		if len(out) == maxGlossaryEntries {
			break
		}
	}
	return out
}
