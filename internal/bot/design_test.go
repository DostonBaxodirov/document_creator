package bot

import (
	"strconv"
	"strings"
	"testing"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/config"
	"telegram-presentation-bot/internal/generation"
	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/storage"

	tele "gopkg.in/telebot.v3"
)

func TestVolumeRoutesToDesign(t *testing.T) {
	st := steps[StateVolume]
	cases := map[ai.WorkType]State{
		ai.WorkPresentation: StatePhotos, // taqdimot: avval rasmli yoki rasmsiz
		ai.WorkIndependent:  StateDesign,
		ai.WorkReferat:      StateDesign,
		ai.WorkPractical:    StateStudent, // amaliy topshiriq — doim Klassik
	}
	for wt, want := range cases {
		if got := st.nextState(&storage.Session{WorkType: string(wt)}); got != want {
			t.Errorf("%s: keyingi qadam %s, kutilgan %s", wt, got, want)
		}
	}
	if got := steps[StateTopic].nextState(&storage.Session{}); got != StateVolume {
		t.Errorf("route'siz qadam next ni qaytarishi kerak, olindi %s", got)
	}
}

// keyboardData tugmalar qiymatlari (qatorlar tartibida).
func keyboardData(t *testing.T, rows [][]tele.InlineButton) []string {
	t.Helper()
	var ids []string
	for _, row := range rows {
		if len(row) > 2 {
			t.Errorf("qatorda %d ta tugma (ko'pi bilan 2)", len(row))
		}
		for _, b := range row {
			if b.Unique != cbDesign {
				t.Errorf("tugma callback'i noto'g'ri: %q", b.Unique)
			}
			ids = append(ids, b.Data)
		}
	}
	return ids
}

func TestDesignKeyboard(t *testing.T) {
	for _, photos := range []bool{false, true} {
		themes := generator.ThemesFor(photos)
		ids := keyboardData(t, designKeyboard(false, photos, false).InlineKeyboard)
		if len(ids) != len(themes) {
			t.Fatalf("photos=%v: %d ta tugma, kutilgan %d", photos, len(ids), len(themes))
		}
		for i, id := range ids {
			if id != themes[i].ID {
				t.Errorf("photos=%v: tugma %d: %q, kutilgan %q", photos, i, id, themes[i].ID)
			}
			if themes[i].Photos != photos {
				t.Errorf("photos=%v: %q boshqa rejim dizayni", photos, id)
			}
		}

		// Rejim tugmasi — oxirgi qatorda, faqat toggle yoqilgan bo'lsa.
		kb := designKeyboard(false, photos, true)
		last := kb.InlineKeyboard[len(kb.InlineKeyboard)-1]
		if len(last) != 1 || last[0].Data != designModeToggle {
			t.Fatalf("photos=%v: oxirgi qatorda rejim tugmasi yo'q: %+v", photos, last)
		}
		want := "Rasmli dizaynlar"
		if photos {
			want = "Rasmsiz dizaynlar"
		}
		if !strings.Contains(last[0].Text, want) {
			t.Errorf("photos=%v: rejim tugmasi %q", photos, last[0].Text)
		}
	}
	if len(generator.ThemesFor(true))+len(generator.ThemesFor(false)) != len(generator.Themes()) {
		t.Error("rasmli va rasmsiz dizaynlar birgalikda barcha dizaynlarni qamrashi kerak")
	}
}

func TestDesignPromptAndSummary(t *testing.T) {
	for _, photos := range []bool{false, true} {
		p := designPrompt(true, photos)
		for i, th := range generator.ThemesFor(photos) {
			if !strings.Contains(p, strconv.Itoa(i+1)+". "+th.Emoji+" <b>"+th.Name+"</b>") {
				t.Errorf("photos=%v: dizayn matnida %d. %s yo'q", photos, i+1, th.Name)
			}
		}
		for _, th := range generator.ThemesFor(!photos) {
			if strings.Contains(p, "<b>"+th.Name+"</b>") {
				t.Errorf("photos=%v: boshqa rejim dizayni %s ko'rsatilgan", photos, th.Name)
			}
		}
		if strings.Contains(p, "📷") {
			t.Errorf("photos=%v: 📷 belgisi endi kerak emas", photos)
		}
		if len([]rune(p)) > 1024 {
			t.Errorf("photos=%v: rasm izohi Telegram chegarasidan (1024) uzun: %d", photos, len([]rune(p)))
		}
	}

	s := &storage.Session{WorkType: string(ai.WorkPresentation), Design: generator.ThemeModern, Topic: "T", Volume: 10}
	if !strings.Contains(summaryText(s), "Dizayn:</b> 💜 Zamonaviy") {
		t.Errorf("xulosada dizayn yo'q:\n%s", summaryText(s))
	}
	s.WorkType = string(ai.WorkIndependent)
	if strings.Contains(summaryText(s), "Dizayn") {
		t.Errorf("hujjat xulosasida dizayn bo'lmasligi kerak")
	}
}

func TestProgressText(t *testing.T) {
	if got := progressText(0, 5, generation.ImageStage); !strings.HasPrefix(got, "🖼 <b>Rasmlar chizilmoqda...</b>") || !strings.HasSuffix(got, "0/5") {
		t.Errorf("rasm bosqichi = %q", got)
	}
	if got := progressText(3, 3, generation.TextStage("Slaydlar yozilmoqda...")); !strings.Contains(got, "Fayl tayyorlanmoqda") {
		t.Errorf("yakuniy bosqich = %q", got)
	}
	if got := progressText(1, 3, generation.TextStage("Slaydlar yozilmoqda...")); !strings.HasPrefix(got, "✍️ <b>Slaydlar yozilmoqda...</b>") {
		t.Errorf("yozish bosqichi = %q", got)
	}
}

func TestSummaryShowsPhotos(t *testing.T) {
	s := &storage.Session{WorkType: string(ai.WorkPresentation), Design: generator.ThemeOcean, Topic: "T", Volume: 10, WithPhotos: true}
	if !strings.Contains(summaryText(s), "Rasmlar:</b> ✅ bor") {
		t.Errorf("rasmli taqdimot xulosada belgilanmagan:\n%s", summaryText(s))
	}
	s.WithPhotos, s.Design = false, generator.ThemeModern
	if !strings.Contains(summaryText(s), "Rasmlar:</b> ❌ yo'q") {
		t.Errorf("rasmsiz taqdimot xulosada belgilanmagan:\n%s", summaryText(s))
	}
	s.WorkType = string(ai.WorkIndependent)
	if strings.Contains(summaryText(s), "Rasmlar:") {
		t.Errorf("hujjat xulosasida rasmlar qatori bo'lmasligi kerak")
	}
}

func TestTopicLengthLimit(t *testing.T) {
	apply := steps[StateTopic].apply
	// 500-belgi bo'sh joy bo'lmasligi kerak (validateText chetdagi bo'sh joylarni qirqadi).
	ok := []rune(strings.Repeat("Raqamli o'zbek iqtisodiyoti ", 30))[:maxTopicRunes]
	s := &storage.Session{}
	if err := apply(config.LimitsConfig{}, s, string(ok)); err != nil || len([]rune(s.Topic)) != maxTopicRunes {
		t.Errorf("%d belgilik mavzu qabul qilinishi kerak: %v", maxTopicRunes, err)
	}
	if err := apply(config.LimitsConfig{}, &storage.Session{}, string(ok)+"x"); err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("%d belgidan uzun mavzu rad etilishi kerak: %v", maxTopicRunes, err)
	}
}
