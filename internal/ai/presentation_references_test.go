package ai

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// wantDeckReferences — fakeReferences tozalangandan keyin.
var wantDeckReferences = []string{
	"Karimov A. Iqtisodiyot nazariyasi. — Toshkent: Iqtisodiyot, 2020.",
	"O'zbekiston Respublikasi Konstitutsiyasi. — Toshkent, 2023.",
}

// TestDeckReferencesSingle — kichik taqdimot (bitta so'rov): adabiyotlar
// so'ralsa, prompt va sxemada "references" bo'ladi, yozuvlar tozalanadi
// (raqamlar va takrorlar olib tashlanadi); so'ralmasa — umuman yo'q.
func TestDeckReferencesSingle(t *testing.T) {
	f := &fakeDeckProvider{}
	pres, err := testClient(f).GeneratePresentation(context.Background(), PresentationRequest{
		Topic: "Mavzu", SlideCount: 4, References: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(pres.References, wantDeckReferences) {
		t.Errorf("adabiyotlar = %q, kutilgan %q", pres.References, wantDeckReferences)
	}
	if len(pres.Slides) != 4 {
		t.Errorf("adabiyotlar slaydlar soniga ta'sir qilmasligi kerak: %d ta slayd", len(pres.Slides))
	}
	tk := f.tasks[0]
	if schemaProp(tk.schema, "references") == nil || !slices.Contains(schemaRequired(tk.schema), "references") {
		t.Error("sxemada majburiy \"references\" maydoni bo'lishi kerak")
	}
	for _, want := range []string{`"references": [string, ...]}`, referencesRule(minDeckReferences, maxDeckReferences), `do not make a references slide`} {
		if !strings.Contains(tk.user, want) {
			t.Errorf("promptda %q yo'q:\n%s", want, tk.user)
		}
	}

	f = &fakeDeckProvider{}
	pres, err = testClient(f).GeneratePresentation(context.Background(), PresentationRequest{Topic: "Mavzu", SlideCount: 4})
	if err != nil {
		t.Fatal(err)
	}
	if pres.References != nil {
		t.Errorf("so'ralmagan adabiyotlar tashlanishi kerak: %q", pres.References)
	}
	if schemaProp(f.tasks[0].schema, "references") != nil || strings.Contains(f.tasks[0].user, `"references"`) {
		t.Errorf("so'ralmaganda promptda va sxemada adabiyotlar bo'lmasligi kerak:\n%s", f.tasks[0].user)
	}
}

// TestDeckReferencesBatched — katta taqdimotda adabiyotlar rejada so'raladi,
// slaydlar guruhlarida — yo'q.
func TestDeckReferencesBatched(t *testing.T) {
	f := &fakeDeckProvider{}
	pres, err := testClient(f).GeneratePresentation(context.Background(), PresentationRequest{
		Topic: "Mavzu", SlideCount: 10, References: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(pres.References, wantDeckReferences) {
		t.Errorf("adabiyotlar = %q, kutilgan %q", pres.References, wantDeckReferences)
	}
	outline := f.tasks[0]
	if schemaProp(outline.schema, "references") == nil || !strings.Contains(outline.user, referencesRule(minDeckReferences, maxDeckReferences)) {
		t.Errorf("reja so'rovida adabiyotlar talabi bo'lishi kerak:\n%s", outline.user)
	}
	for _, tk := range f.tasks[1:] {
		if schemaProp(tk.schema, "references") != nil || strings.Contains(tk.user, `"references"`) {
			t.Errorf("guruh so'rovida adabiyotlar so'ralmasligi kerak:\n%s", tk.user)
		}
	}

	pres, err = testClient(&fakeDeckProvider{}).GeneratePresentation(context.Background(), PresentationRequest{Topic: "Mavzu", SlideCount: 10})
	if err != nil {
		t.Fatal(err)
	}
	if pres.References != nil {
		t.Errorf("so'ralmagan adabiyotlar tashlanishi kerak: %q", pres.References)
	}
}

// TestCleanDeckReferences — ko'pi bilan maxDeckReferences ta yozuv; bo'sh
// ro'yxat — nil.
func TestCleanDeckReferences(t *testing.T) {
	var in []string
	for i := range maxDeckReferences + 3 {
		in = append(in, "Muallif "+string(rune('A'+i))+". Kitob. — Toshkent, 2020.")
	}
	if got := cleanDeckReferences(in); len(got) != maxDeckReferences {
		t.Errorf("%d ta yozuv qoldi, kutilgan %d", len(got), maxDeckReferences)
	}
	if got := cleanDeckReferences([]string{" ", "1. "}); got != nil {
		t.Errorf("bo'sh yozuvlar — nil kutilgan: %q", got)
	}
}
