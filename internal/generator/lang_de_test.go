package generator

import (
	"context"
	"strings"
	"testing"

	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/lang"
)

// Nemis tili — barcha hujjat turlari (taqdimot, mustaqil ish/referat, rezyume,
// obyektivka) yozuvlari nemischa chiqadi.

func TestDeckLabelsGerman(t *testing.T) {
	t.Parallel()
	g := newTestPPTX(t)
	for _, info := range Themes() {
		t.Run(info.ID, func(t *testing.T) {
			t.Parallel()
			d := SampleDeck(info.ID)
			d.Lang = string(lang.De)
			d.WorkType = "PRÄSENTATION"
			files := buildAndRead(t, g, d)
			checkWellFormed(t, files)
			text := slidesText(files)
			if !strings.Contains(text, "Verfasst von") && !strings.Contains(text, "VERFASST VON") {
				t.Errorf("nemischa talaba yozuvi yo'q")
			}
			if !strings.Contains(text, "Vielen Dank für Ihre Aufmerksamkeit!") {
				t.Errorf("nemischa minnatdorchilik yo'q")
			}
			for _, unwanted := range []string{"Bajardi", "BAJARDI", "tiboringiz uchun rahmat"} {
				if strings.Contains(text, unwanted) {
					t.Errorf("nemischa taqdimotda o'zbekcha yozuv qolgan: %q", unwanted)
				}
			}
		})
	}
}

func TestPaperLabelsGerman(t *testing.T) {
	g := newTestDOCX(t)
	path, err := g.Build(context.Background(), testPaper(string(lang.De)))
	if err != nil {
		t.Fatal(err)
	}
	files := readPackage(t, path)
	checkWellFormed(t, files)
	doc := string(files[docDocumentPath])
	for _, want := range []string{"Thema: ", "Verfasst von: ", "Betreut von: ", "GLIEDERUNG", "EINLEITUNG", "FAZIT", "LITERATURVERZEICHNIS", ">Einleitung<"} {
		if !strings.Contains(doc, want) {
			t.Errorf("nemischa hujjatda %q yo'q", want)
		}
	}
	for _, unwanted := range []string{"Bajardi", "KIRISH", "XULOSA", "-yil"} {
		if strings.Contains(doc, unwanted) {
			t.Errorf("nemischa hujjatda o'zbekcha yozuv qolgan: %q", unwanted)
		}
	}
	if styles := string(files[docStylesPath]); !strings.Contains(styles, `w:val="de-DE"`) {
		t.Errorf("styles.xml imlo tili de-DE emas")
	}
}

func TestResumeLabelsGerman(t *testing.T) {
	g := newTestDOCX(t)
	r := SampleResume(ResumeThemeModern, nil)
	r.Lang = string(lang.De)
	path, err := g.BuildResume(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	doc := checkCVPackage(t, path, true)
	for _, want := range []string{"Berufserfahrung", "Ausbildung", "Kenntnisse", "Kontakt"} {
		if !strings.Contains(doc, want) {
			t.Errorf("nemischa rezyumeda %q yo'q", want)
		}
	}
	if strings.Contains(doc, "Ish tajribasi") {
		t.Error("nemischa rezyumeda o'zbekcha sarlavha qolgan")
	}
}

func TestObjectiveLabelsGerman(t *testing.T) {
	g := newTestDOCX(t)
	o := SampleObjective()
	o.Photo = nil
	o.Lang = string(lang.De)
	path, err := g.BuildObjective(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	doc := checkCVPackage(t, path, false)
	for _, want := range []string{"PERSONALBOGEN", "Geburtsdatum:", "Foto 3×4", "BERUFLICHER WERDEGANG",
		"ANGABEN", "über nahe Angehörige von Aliyev Vali Karimovich", "Beziehung", "Geburtsjahr, Geburtsort"} {
		if !strings.Contains(doc, want) {
			t.Errorf("nemischa obyektivkada %q yo'q", want)
		}
	}
	if strings.Contains(doc, "MA'LUMOTNOMA") {
		t.Error("nemischa obyektivkada o'zbekcha sarlavha qolgan")
	}

	de := lang.Get(string(lang.De)).Labels.Obj
	if got := ObjectivePeriod(cv.WorkLine{From: "2021", Present: true}, de); got != "2021 – heute" {
		t.Errorf("davr: %q", got)
	}
}
