package generation

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/generator"
)

// glossaryAI — izohli lug'atni ham yozadigan soxta generator.
type glossaryAI struct {
	outlineAI
	entries []ai.GlossaryEntry
	err     error
	release chan struct{} // nil — kutmaydi

	gmu    sync.Mutex
	calls  int
	gloReq ai.GlossaryRequest
}

func (f *glossaryAI) GenerateGlossary(ctx context.Context, req ai.GlossaryRequest) ([]ai.GlossaryEntry, error) {
	f.gmu.Lock()
	f.calls++
	f.gloReq = req
	f.gmu.Unlock()
	if f.release != nil {
		select {
		case <-f.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return f.entries, f.err
}

var glossaryFixture = []ai.GlossaryEntry{
	{Term: "die Seidenstraße", Translation: "Ipak yo'li", Definition: "Sharq va G'arbni bog'lagan qadimiy savdo yo'llari tarmog'i."},
	{Term: "die Karawane", Translation: "karvon", Definition: "yuk ortilgan tuyalar bilan birga yo'l yuruvchi savdogarlar guruhi."},
}

// TestBuildSlidesGlossary — lug'at so'ralsa (taqdimot tiliga mos bo'lsa),
// AI dan bitta mazmunli slayd kamroq so'raladi, lug'at slaydlar matni
// asosida tanlangan tillarda tuziladi va generatorga juftlik yozuvi bilan
// uzatiladi; slaydlar sonida va izohda hisoblanadi. O'zbekcha taqdimotda
// yoki noma'lum tilda lug'at so'ralmaydi; AI xato bersa — taqdimot lug'atsiz.
func TestBuildSlidesGlossary(t *testing.T) {
	for name, c := range map[string]struct {
		language, glossary string
		err                error
		wantCalls          int
		wantContent        int // AI dan so'ralgan mazmunli slaydlar (Volume: 5 + 2)
		wantEntries        int
		wantPair, wantTgt  string
	}{
		"so'ralmagan":            {language: "de", wantContent: 5},
		"nemischa–o'zbekcha":     {language: "de", glossary: "uz", wantCalls: 1, wantContent: 4, wantEntries: 2, wantPair: "Deutsch — O'zbekcha", wantTgt: "Uzbek (Latin script)"},
		"inglizcha–ruscha":       {language: "en", glossary: "ru", wantCalls: 1, wantContent: 4, wantEntries: 2, wantPair: "English — Русский", wantTgt: "Russian"},
		"o'zbekcha taqdimot":     {language: "uz", glossary: "ru", wantContent: 5},
		"taqdimot tilining o'zi": {language: "de", glossary: "de", wantContent: 5},
		"AI xato berdi":          {language: "ru", glossary: "uz", err: errors.New("timeout"), wantCalls: 1, wantContent: 4, wantTgt: "Uzbek (Latin script)"},
	} {
		t.Run(name, func(t *testing.T) {
			gen := &glossaryAI{entries: glossaryFixture, err: c.err}
			svc, cs, o := slidesService(t, gen, nil, generator.ThemeAcademic)
			o.Language, o.Glossary = c.language, c.glossary
			out, err := svc.Build(context.Background(), o, &testProgress{})
			if err != nil {
				t.Fatal(err)
			}
			if gen.req.SlideCount != c.wantContent {
				t.Errorf("AI dan %d ta mazmunli slayd so'raldi, kutilgan %d", gen.req.SlideCount, c.wantContent)
			}
			if gen.calls != c.wantCalls {
				t.Fatalf("lug'at so'rovlari: %d, kutilgan %d", gen.calls, c.wantCalls)
			}
			if c.wantCalls > 0 {
				r := gen.gloReq
				if r.Topic != o.Topic || r.Target != c.wantTgt || len(r.Slides) != len(cs.deck.Slides) {
					t.Errorf("lug'at so'rovi noto'g'ri: %+v", r)
				}
			}
			if len(cs.deck.Glossary) != c.wantEntries {
				t.Fatalf("generatorga %d ta atama berildi, kutilgan %d", len(cs.deck.Glossary), c.wantEntries)
			}
			if c.wantEntries > 0 {
				if cs.deck.GlossaryPair != c.wantPair || cs.deck.Glossary[0].Term != "die Seidenstraße" || cs.deck.Glossary[1].Definition == "" {
					t.Errorf("lug'at noto'g'ri uzatildi: %q %+v", cs.deck.GlossaryPair, cs.deck.Glossary)
				}
			}
			total := len(cs.deck.Slides) + 2
			if c.wantEntries > 0 {
				total++
			}
			if want := fmt.Sprintf("%d ta slayd", total); !strings.Contains(out.Caption, want) {
				t.Errorf("izohda %q yo'q: %s", want, out.Caption)
			}
			if got := strings.Contains(out.Caption, "📖"); got != (c.wantEntries > 0) {
				t.Errorf("izohdagi lug'at belgisi: %v (%s)", got, out.Caption)
			}
			if got := strings.Contains(out.Summary, "atama"); got != (c.wantCalls > 0) {
				t.Errorf("admin xulosasida lug'at: %v (%s)", got, out.Summary)
			}
		})
	}
}

// TestBuildSlidesGlossaryWithReferences — lug'at va adabiyotlar birga: ikkalasi
// ham slaydlar soniga kiradi (AI ikki slayd kamroq yozadi).
func TestBuildSlidesGlossaryWithReferences(t *testing.T) {
	gen := &glossaryAI{outlineAI: outlineAI{refs: []string{"Karimov A. Kitob. — Toshkent, 2020."}}, entries: glossaryFixture}
	svc, cs, o := slidesService(t, gen, nil, generator.ThemeAcademic)
	o.Language, o.Glossary, o.References = "de", "ru", true
	out, err := svc.Build(context.Background(), o, &testProgress{})
	if err != nil {
		t.Fatal(err)
	}
	if gen.req.SlideCount != 3 {
		t.Errorf("AI dan %d ta mazmunli slayd so'raldi, kutilgan 3", gen.req.SlideCount)
	}
	if want := fmt.Sprintf("%d ta slayd", len(cs.deck.Slides)+4); !strings.Contains(out.Caption, want) {
		t.Errorf("izohda %q yo'q: %s", want, out.Caption)
	}
}

// TestBuildSlidesGlossaryParallelWithPictures — rasmli taqdimotda lug'at
// rasmlar chizilishi bilan parallel tuziladi; hali tayyor bo'lmasa, jarayon
// xabarida lug'at bosqichi ko'rsatiladi va kutiladi.
func TestBuildSlidesGlossaryParallelWithPictures(t *testing.T) {
	gen := &glossaryAI{entries: glossaryFixture, release: make(chan struct{})}
	imgs := newPromptImages()
	svc, cs, o := slidesService(t, gen, imgs, generator.ThemeOcean)
	o.Language, o.Glossary, o.Photos = "de", "uz", true
	progress := &testProgress{}
	done := make(chan error, 1)
	go func() {
		_, err := svc.Build(context.Background(), o, progress)
		done <- err
	}()
	<-imgs.called
	close(gen.release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if len(cs.deck.Glossary) != 2 || cs.deck.CoverImage == nil {
		t.Errorf("lug'at (%d) yoki rasmlar qo'yilmadi", len(cs.deck.Glossary))
	}
	progress.mu.Lock()
	defer progress.mu.Unlock()
	if progress.open != 0 {
		t.Errorf("%d ta bosqich yakunlanmay qoldi", progress.open)
	}
}

// TestBuildSlidesGlossaryCancelled — lug'at kutilayotganda buyurtma bekor
// qilinsa, generatsiya kontekst xatosi bilan to'xtaydi.
func TestBuildSlidesGlossaryCancelled(t *testing.T) {
	gen := &glossaryAI{entries: glossaryFixture, release: make(chan struct{})}
	svc, _, o := slidesService(t, gen, nil, generator.ThemeAcademic)
	o.Language, o.Glossary = "de", "uz"
	ctx, cancel := context.WithCancel(context.Background())
	progress := &stageSignal{testProgress: &testProgress{}, stage: GlossaryStage.First, seen: make(chan struct{})}
	done := make(chan error, 1)
	go func() {
		_, err := svc.Build(ctx, o, progress)
		done <- err
	}()
	<-progress.seen
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, kutilgan context.Canceled", err)
	}
}

// stageSignal — berilgan bosqich boshlanganda seen kanalini yopadigan Progress.
type stageSignal struct {
	*testProgress
	stage string
	seen  chan struct{}
	once  sync.Once
}

func (p *stageSignal) Stage(st Stage) (func(done, total int), func()) {
	if st.First == p.stage {
		p.once.Do(func() { close(p.seen) })
	}
	return p.testProgress.Stage(st)
}
