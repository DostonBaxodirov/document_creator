package lang

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestAllLabelsFilled(t *testing.T) {
	for _, l := range All() {
		if l.Button == "" || l.Name == "" || l.Prompt == "" || l.OOXML == "" || l.Flag == "" || l.Uz == "" || l.Native == "" {
			t.Errorf("%s: asosiy maydonlar bo'sh: %+v", l.Code, l)
		}
		v := reflect.ValueOf(l.Labels)
		for i := range v.NumField() {
			if v.Field(i).String() == "" {
				t.Errorf("%s: Labels.%s bo'sh", l.Code, v.Type().Field(i).Name)
			}
		}
		if got := fmt.Sprintf(l.Labels.YearFormat, "2026"); !strings.Contains(got, "2026") {
			t.Errorf("%s: YearFormat noto'g'ri: %q", l.Code, got)
		}
	}
}

func TestGetFallsBackToUzbekLatin(t *testing.T) {
	for _, code := range []string{"", "xx"} {
		if got := Get(code).Code; got != UzLatn {
			t.Errorf("Get(%q) = %s, want %s", code, got, UzLatn)
		}
	}
	if got := Get("ru").Labels.Introduction; got != "Введение" {
		t.Errorf("ru Introduction = %q", got)
	}
	if _, ok := Find(""); ok {
		t.Error(`Find("") topmasligi kerak`)
	}
}

func TestGerman(t *testing.T) {
	l, ok := Find("de")
	if !ok || l.Code != De || l.Prompt != "German" || l.OOXML != "de-DE" {
		t.Fatalf("nemis tili topilmadi yoki noto'g'ri: %+v", l)
	}
	if l.Labels.Introduction != "Einleitung" || l.Labels.CV.FileName != "Lebenslauf" || l.Labels.Obj.Title != "PERSONALBOGEN" {
		t.Errorf("nemischa yozuvlar noto'g'ri: %+v", l.Labels)
	}
}

// TestGlossaryTargets — izohli lug'at faqat o'zbekchadan boshqa tillarda:
// tarjima tillari o'zbekcha (lotin), ruscha va inglizcha, taqdimot tilining
// o'zidan tashqari.
func TestGlossaryTargets(t *testing.T) {
	codes := func(in []Info) []Code {
		var out []Code
		for _, l := range in {
			out = append(out, l.Code)
		}
		return out
	}
	for code, want := range map[string][]Code{
		"":        nil,
		"uz":      nil,
		"uz-cyrl": nil,
		"ru":      {UzLatn, En},
		"en":      {UzLatn, Ru},
		"de":      {UzLatn, Ru, En},
	} {
		if got := codes(GlossaryTargets(code)); !reflect.DeepEqual(got, want) {
			t.Errorf("GlossaryTargets(%q) = %v, kutilgan %v", code, got, want)
		}
	}
	if l, ok := FindGlossaryTarget("de", "uz"); !ok || l.Code != UzLatn || l.Native != "O'zbekcha" {
		t.Errorf("FindGlossaryTarget(de, uz) = %+v, %v", l, ok)
	}
	for _, c := range [][2]string{{"de", "de"}, {"ru", "ru"}, {"uz", "ru"}, {"de", "uz-cyrl"}, {"de", ""}, {"de", "xx"}} {
		if _, ok := FindGlossaryTarget(c[0], c[1]); ok {
			t.Errorf("FindGlossaryTarget(%q, %q) topmasligi kerak", c[0], c[1])
		}
	}
}
