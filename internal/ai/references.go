package ai

// references.go — foydalanilgan adabiyotlar ro'yxati. Word ishlarda u reja
// bilan birga doim so'raladi, taqdimotda — foydalanuvchi xohlasa
// (PresentationRequest.References). Ikkalasida talablar va tozalash bir xil.

import (
	"fmt"
	"regexp"
	"strings"

	"telegram-presentation-bot/internal/textutil"
)

// referencesRule — adabiyotlar ro'yxati talablari (minN-maxN ta yozuv).
func referencesRule(minN, maxN int) string {
	return fmt.Sprintf("\"references\": %d-%d entries in a standard bibliographic format (Author. Title. — City: Publisher, Year.). ", minN, maxN) +
		"Only real, widely known sources you are confident exist: laws and official documents of the Republic of Uzbekistan, " +
		"well-known textbooks and monographs, official websites (for example lex.uz). " +
		"Never invent authors, titles, years or URLs — if unsure, give fewer entries. " +
		"Each entry is a plain bibliographic record with no comments or notes."
}

// "[1] ", "1. " kabi adabiyot raqamlari (raqamni generator o'zi qo'yadi).
var refPrefixRe = regexp.MustCompile(`^(?:\[\d{1,2}\]|\d{1,2}[.)])\s*`)

// cleanReferences adabiyot yozuvlarini tozalaydi: raqamlari olib tashlanadi,
// takrorlar tashlanadi, har biri maxRunes belgigacha qisqartiriladi; ko'pi
// bilan maxN ta. Yozuvda izoh yoki eslatma bo'lsa — butun yozuv tashlanadi
// (bibliografik yozuvda nuqtalar ko'p, uni gaplarga bo'lib bo'lmaydi).
func cleanReferences(in []string, maxN, maxRunes int) []string {
	out := make([]string, 0, min(len(in), maxN))
	seen := map[string]bool{}
	for _, r := range in {
		r = cleanText(refPrefixRe.ReplaceAllString(strings.TrimSpace(r), ""))
		key := strings.ToLower(r)
		if r == "" || seen[key] || isMeta(r) {
			continue
		}
		seen[key] = true
		out = append(out, textutil.Truncate(r, maxRunes))
		if len(out) == maxN {
			break
		}
	}
	return out
}
