package generation

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/images"
)

// captureSlides — taqdimotni faylga yozmasdan, generatorga berilgan Deck ni saqlaydigan builder.
type captureSlides struct {
	dir string

	mu   sync.Mutex
	deck generator.Deck
}

func (c *captureSlides) Build(_ context.Context, d generator.Deck) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deck = d
	return filepath.Join(c.dir, "taqdimot.pptx"), nil
}

func (*captureSlides) ContentSlides(total int) int { return total - 2 }

// outlinePlanFixture — soxta generator rejasi: 2-slayd (Shaharlar) generator
// javobida yo'q, 3-slaydda (Savdo) rasm tavsifi yo'q.
var outlinePlanFixture = ai.OutlinePlan{
	CoverImage: "The Registan square at dawn",
	Slides: []ai.PlannedSlide{
		{Title: "Reja", Layout: ai.LayoutAgenda, Image: "An old map of the Silk Road"},
		{Title: "Karvonlar", Layout: ai.LayoutProcess, Image: "A camel caravan crossing the desert"},
		{Title: "Shaharlar", Layout: ai.LayoutBullets, Image: "Ancient city walls of Khiva"},
		{Title: "Savdo", Layout: ai.LayoutCards},
		{Title: "Xulosa", Layout: ai.LayoutConclusion, Image: "Sunset over Samarkand domes"},
	},
}

// outlineAI — taqdimot yozadigan soxta generator. outline true bo'lsa,
// haqiqiy client kabi avval OnOutline ni chaqiradi, so'ng slaydlar release
// yopilguncha "yoziladi" (yoki ctx bekor qilinguncha) va aralash tartibda,
// bittasi tushib qolgan holda qaytadi (rasm tavsiflarisiz — ular rejada).
// outline false bo'lsa (kichik taqdimot kabi) — slaydlar tartib bilan, rasm
// tavsiflari slaydlarda.
type outlineAI struct {
	ContentGenerator
	outline bool
	release chan struct{} // nil — kutmaydi
	err     error         // OnOutline dan keyin qaytariladigan xato
	refs    []string      // adabiyotlar (faqat req.References bo'lsa qaytariladi)

	mu  sync.Mutex
	req ai.PresentationRequest
}

func (f *outlineAI) GeneratePresentation(ctx context.Context, req ai.PresentationRequest) (*ai.Presentation, error) {
	f.mu.Lock()
	f.req = req
	f.mu.Unlock()
	slide := func(j int) ai.Slide {
		p := outlinePlanFixture.Slides[j]
		return ai.Slide{Layout: p.Layout, Title: p.Title, Lead: "Kirish.", PlanIndex: j,
			Items: []ai.SlideItem{{Heading: "h", Text: "t"}, {Heading: "h2", Text: "t2"}, {Heading: "h3", Text: "t3"}}}
	}
	pres := &ai.Presentation{Title: "Ipak yo'li", Subtitle: "Tarix"}
	if req.References {
		pres.References = f.refs
	}
	if !f.outline || req.OnOutline == nil {
		pres.Image = outlinePlanFixture.CoverImage
		for j := range outlinePlanFixture.Slides {
			s := slide(j)
			s.Image = outlinePlanFixture.Slides[j].Image
			pres.Slides = append(pres.Slides, s)
		}
		return pres, nil
	}
	req.OnOutline(outlinePlanFixture)
	if f.release != nil {
		select {
		case <-f.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if f.err != nil {
		return nil, f.err
	}
	for _, j := range []int{0, 3, 1, 4} { // 2 (Shaharlar) yozilmagan
		pres.Slides = append(pres.Slides, slide(j))
	}
	return pres, nil
}

// promptImages — har bir rasmni alohida kenglikda chizadigan xizmat: slayddagi
// rasm qaysi prompt bo'yicha chizilganini uning kengligidan bilish mumkin.
type promptImages struct {
	called chan struct{} // birinchi Generate chaqiruvida yopiladi
	once   sync.Once

	mu     sync.Mutex
	widths map[string]int
	shapes map[string]images.Shape
}

func newPromptImages() *promptImages {
	return &promptImages{called: make(chan struct{}), widths: map[string]int{}, shapes: map[string]images.Shape{}}
}

func (*promptImages) Available() bool { return true }

func (p *promptImages) Generate(_ context.Context, reqs []images.Request, onDone func(done, total int)) []images.Result {
	p.once.Do(func() { close(p.called) })
	out := make([]images.Result, len(reqs))
	for i, r := range reqs {
		p.mu.Lock()
		w := 120 + 8*len(p.widths)
		p.widths[r.Prompt], p.shapes[r.Prompt] = w, r.Shape
		p.mu.Unlock()
		out[i] = images.Result{Data: generator.SamplePicture(w, 80, "7A2E1D", "C08A2E").Data, Provider: "fake"}
		if onDone != nil {
			onDone(i+1, len(reqs))
		}
	}
	return out
}

// slidesService rasmli taqdimot uchun servis (tayyor dizayn, rasm xizmati imgs).
func slidesService(t *testing.T, gen ContentGenerator, imgs ImageService, design string) (*Service, *captureSlides, Order) {
	t.Helper()
	cs := &captureSlides{dir: t.TempDir()}
	svc := New(Config{AI: gen, Slides: cs, Images: imgs})
	o := Order{WorkType: ai.WorkPresentation, Design: design, Topic: "Ipak yo'li tarixi",
		Volume: len(outlinePlanFixture.Slides) + 2, Language: "uz"}
	return svc, cs, o
}

// TestBuildSlidesPicturesFromOutline — rasmli taqdimotda rasmlar reja tayyor
// bo'lishi bilan, slaydlar yozilishini kutmasdan chiziladi va slaydlarga
// PlanIndex bo'yicha joylanadi (generator slaydlarni aralash tartibda va
// bittasini tushirib qaytarganda ham).
func TestBuildSlidesPicturesFromOutline(t *testing.T) {
	gen := &outlineAI{outline: true, release: make(chan struct{})}
	imgs := newPromptImages()
	svc, cs, o := slidesService(t, gen, imgs, generator.ThemeOcean)

	type result struct {
		out *Output
		err error
	}
	done := make(chan result, 1)
	go func() {
		out, err := svc.Build(context.Background(), o, &testProgress{})
		done <- result{out, err}
	}()

	// Slaydlar hali "yozilmoqda" (release yopilmagan) — rasmlar esa chizila boshlagan bo'lishi kerak.
	select {
	case <-imgs.called:
	case r := <-done:
		t.Fatalf("buildSlides slaydlar yozilishini kutmasdan tugadi: %v", r.err)
	case <-time.After(10 * time.Second):
		t.Fatal("rasmlar slaydlar yozilishi bilan parallel chizilmadi")
	}
	close(gen.release)

	r := <-done
	if r.err != nil {
		t.Fatal(r.err)
	}
	gen.mu.Lock()
	if !gen.req.Images || gen.req.OnOutline == nil {
		t.Errorf("rasmli dizaynda rasm tavsiflari va OnOutline so'ralishi kerak: images=%v", gen.req.Images)
	}
	gen.mu.Unlock()

	// Titul + tavsifi bor matnli reja slaydlari (Reja, Shaharlar) so'raladi:
	// jarayon (Karvonlar) va xulosa — diagrammali, rasmsiz. Yozilmagan
	// Shaharlar slaydining rasmi tashlanadi.
	if !strings.Contains(r.out.Summary, "🖼 2/3 rasm (fake)") || !strings.Contains(r.out.Caption, "🖼 2 ta rasm") {
		t.Errorf("2/3 rasm joylashishi kerak: %s | %s", r.out.Summary, r.out.Caption)
	}

	design := generator.DesignFor(generator.ThemeOcean, nil)
	imgs.mu.Lock()
	defer imgs.mu.Unlock()
	if len(imgs.widths) != 3 {
		t.Errorf("3 ta rasm so'ralishi kerak: %v", imgs.widths)
	}
	// Titul — yotiq, matnli slaydlar (yon panel) — tik.
	wantShapes := map[string]images.Shape{
		outlinePlanFixture.CoverImage:      images.Landscape,
		outlinePlanFixture.Slides[0].Image: images.Portrait,
		outlinePlanFixture.Slides[2].Image: images.Portrait,
	}
	for desc, shape := range wantShapes {
		if got, ok := imgs.shapes[design.PhotoPrompt(desc)]; !ok || got != shape {
			t.Errorf("%q: shakl %v (so'ralgan: %v), kutilgan %v", desc, got, ok, shape)
		}
	}
	for _, desc := range []string{outlinePlanFixture.Slides[1].Image, outlinePlanFixture.Slides[4].Image} {
		if _, ok := imgs.shapes[design.PhotoPrompt(desc)]; ok {
			t.Errorf("%q: diagrammali slayd uchun rasm so'ralmasligi kerak", desc)
		}
	}

	cs.mu.Lock()
	defer cs.mu.Unlock()
	deck := cs.deck
	if deck.CoverImage == nil || deck.CoverImage.W != imgs.widths[design.PhotoPrompt(outlinePlanFixture.CoverImage)] {
		t.Errorf("titul rasmi noto'g'ri: %+v", deck.CoverImage)
	}
	// Generator tartibi: Reja, Savdo, Karvonlar, Xulosa (oxirgi ikkisi rasmsiz).
	wantDesc := []string{outlinePlanFixture.Slides[0].Image, "", "", ""}
	if len(deck.Slides) != len(wantDesc) {
		t.Fatalf("slaydlar soni %d, kutilgan %d", len(deck.Slides), len(wantDesc))
	}
	for i, desc := range wantDesc {
		pic := deck.Slides[i].Image
		switch {
		case desc == "" && pic != nil:
			t.Errorf("%s: rasm tavsifi yo'q slaydga rasm qo'yilmasligi kerak", deck.Slides[i].Title)
		case desc != "" && (pic == nil || pic.W != imgs.widths[design.PhotoPrompt(desc)]):
			t.Errorf("%s: slaydga o'z reja slaydining rasmi qo'yilmagan: %+v", deck.Slides[i].Title, pic)
		}
	}
}

// TestBuildSlidesFallbackWithoutOutline — generator OnOutline ni chaqirmasa
// (kichik taqdimot), rasmlar matndan keyin slaydlardagi tavsiflar bo'yicha chiziladi.
func TestBuildSlidesFallbackWithoutOutline(t *testing.T) {
	imgs := newPromptImages()
	svc, cs, o := slidesService(t, &outlineAI{}, imgs, generator.ThemeOcean)
	out, err := svc.Build(context.Background(), o, &testProgress{})
	if err != nil {
		t.Fatal(err)
	}
	// Titul + tavsifi bor matnli slaydlar (Reja, Shaharlar).
	if !strings.Contains(out.Summary, "🖼 3/3 rasm") {
		t.Errorf("3 ta rasm joylashishi kerak: %s", out.Summary)
	}
	design := generator.DesignFor(generator.ThemeOcean, nil)
	cs.mu.Lock()
	defer cs.mu.Unlock()
	for i, sl := range cs.deck.Slides {
		desc := outlinePlanFixture.Slides[i].Image
		if desc == "" || !design.SlideTakesPhoto(sl) {
			if sl.Image != nil {
				t.Errorf("%s: rasm tavsifi yo'q slaydga rasm qo'yilmasligi kerak", sl.Title)
			}
			continue
		}
		if sl.Image == nil || sl.Image.W != imgs.widths[design.PhotoPrompt(desc)] {
			t.Errorf("%s: slayd rasmi noto'g'ri: %+v", sl.Title, sl.Image)
		}
	}
}

// TestBuildSlidesPlainNoOutline — rasmsiz dizaynda (yoki rasm xizmati
// ulanmagan bo'lsa) OnOutline o'rnatilmaydi va rasm tavsiflari so'ralmaydi.
func TestBuildSlidesPlainNoOutline(t *testing.T) {
	for name, c := range map[string]struct {
		design string
		imgs   ImageService
	}{
		"rasmsiz dizayn":    {generator.ThemeAcademic, newPromptImages()},
		"rasm xizmati yo'q": {generator.ThemeOcean, nil},
	} {
		gen := &outlineAI{outline: true}
		svc, _, o := slidesService(t, gen, c.imgs, c.design)
		if _, err := svc.Build(context.Background(), o, &testProgress{}); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if gen.req.Images || gen.req.OnOutline != nil {
			t.Errorf("%s: rasm tavsiflari va OnOutline so'ralmasligi kerak", name)
		}
	}
}

// blockImages — ctx bekor qilinguncha "chizadigan" rasm xizmati.
type blockImages struct {
	called    chan struct{}
	cancelled chan struct{}
}

func (*blockImages) Available() bool { return true }

func (b *blockImages) Generate(ctx context.Context, reqs []images.Request, _ func(done, total int)) []images.Result {
	close(b.called)
	<-ctx.Done()
	close(b.cancelled)
	return make([]images.Result, len(reqs))
}

// TestBuildSlidesTextErrorStopsPictures — reja tayyor bo'lib, slaydlar
// yozilmay qolsa, fonda chizilayotgan rasmlar to'xtatiladi va AI xatosi qaytadi.
func TestBuildSlidesTextErrorStopsPictures(t *testing.T) {
	gen := &outlineAI{outline: true, release: make(chan struct{}), err: errors.New("slaydlar yozilmadi")}
	imgs := &blockImages{called: make(chan struct{}), cancelled: make(chan struct{})}
	svc, _, o := slidesService(t, gen, imgs, generator.ThemeOcean)

	done := make(chan error, 1)
	go func() {
		_, err := svc.Build(context.Background(), o, &testProgress{})
		done <- err
	}()
	select {
	case <-imgs.called:
	case <-time.After(10 * time.Second):
		t.Fatal("rasmlar chizila boshlamadi")
	}
	close(gen.release)

	select {
	case err := <-done:
		if !errors.Is(err, ErrAI) || !strings.Contains(err.Error(), "slaydlar yozilmadi") {
			t.Errorf("AI xatosi qaytishi kerak: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("buildSlides fondagi rasmlarni to'xtatmay osilib qoldi")
	}
	select {
	case <-imgs.cancelled:
	default:
		t.Error("rasm chizish konteksti bekor qilinishi kerak")
	}
}

// TestPlanOutlinePictures — reja bo'yicha rasm so'rovlari: AI maxsus dizaynda
// limit ta kvadrat rasm (titul bilan), slaydlar maket bo'yicha tanlanadi;
// titul tavsifi bo'lmasa — birinchi slayd tavsifi olinadi.
func TestPlanOutlinePictures(t *testing.T) {
	spec := generator.SampleCustomSpecs()[0]
	design := generator.DesignFor(generator.ThemeCustom, &spec)
	op := ai.OutlinePlan{CoverImage: "Cover", Slides: []ai.PlannedSlide{
		{Title: "A", Layout: ai.LayoutAgenda, Image: "a"},
		{Title: "B", Layout: ai.LayoutProcess, Image: "b"},
		{Title: "C", Layout: ai.LayoutBullets}, // yon panelga sig'adi, lekin tavsifi yo'q
		{Title: "D", Layout: ai.LayoutCards, Image: "d"},
		{Title: "E", Layout: ai.LayoutTimeline, Image: "e"},
		{Title: "F", Layout: ai.LayoutConclusion, Image: "f"},
	}}
	p := planOutlinePictures(op, picturePlan{design: design, limit: 3})
	// Tavsifi bor slaydlar: A, B, D, E, F — yon panelga sig'adiganlari (A, D) ustuvor.
	if !slices.Equal(p.targets, []int{-1, 0, 3}) {
		t.Errorf("rasm joylari %v, kutilgan [-1 0 3]", p.targets)
	}
	for k, r := range p.reqs {
		if r.Shape != images.Square {
			t.Errorf("maxsus dizaynda %d-rasm kvadrat bo'lishi kerak: %v", k, r.Shape)
		}
	}
	if len(p.reqs) == 3 && (p.reqs[0].Prompt != design.PhotoPrompt("Cover") || p.reqs[2].Prompt != design.PhotoPrompt("d")) {
		t.Errorf("promptlar: %q, %q", p.reqs[0].Prompt, p.reqs[2].Prompt)
	}

	op.CoverImage = ""
	ready := generator.DesignFor(generator.ThemePanorama, nil)
	p = planOutlinePictures(op, picturePlan{design: ready})
	// Titul (birinchi slayd tavsifidan) + matnli slaydlar A va D; jarayon,
	// vaqt chizig'i va xulosa — rasmsiz.
	if !slices.Equal(p.targets, []int{-1, 0, 3}) || p.reqs[0].Prompt != ready.PhotoPrompt("a") || p.reqs[0].Shape != images.Landscape {
		t.Fatalf("titul rasmi birinchi slayd tavsifidan, yotiq bo'lishi kerak; joylar %v: %+v", p.targets, p.reqs)
	}
	for _, r := range p.reqs[1:] {
		if r.Shape != images.Landscape {
			t.Errorf("banner rasmli dizaynda barcha rasmlar yotiq bo'lishi kerak: %v", r.Shape)
		}
	}
}

// TestBuildSlidesReferences — adabiyotlar so'ralsa, AI ga so'rov
// References bilan va bitta mazmunli slayd kamroq (adabiyotlar slaydi so'ralgan
// slaydlar soniga kiradi) yuboriladi, ro'yxat generatorga uzatiladi va
// slaydlar sonida hisoblanadi. AI ro'yxatni bo'sh qaytarsa — slayd yo'q.
func TestBuildSlidesReferences(t *testing.T) {
	refs := []string{"Karimov A. Kitob. — Toshkent, 2020.", "Aliyev B. Darslik. — Toshkent, 2021."}
	for name, c := range map[string]struct {
		asked       bool
		refs        []string
		wantContent int // AI dan so'ralgan mazmunli slaydlar
		wantRefs    int
	}{
		"so'ralmagan":        {asked: false, refs: refs, wantContent: 5},
		"so'ralgan":          {asked: true, refs: refs, wantContent: 4, wantRefs: 2},
		"AI ro'yxat bermadi": {asked: true, wantContent: 4},
	} {
		t.Run(name, func(t *testing.T) {
			gen := &outlineAI{refs: c.refs}
			svc, cs, o := slidesService(t, gen, nil, generator.ThemeAcademic)
			o.References = c.asked // Volume: 5 mazmunli + titul va yakuniy slayd
			out, err := svc.Build(context.Background(), o, &testProgress{})
			if err != nil {
				t.Fatal(err)
			}
			if gen.req.References != c.asked || gen.req.SlideCount != c.wantContent {
				t.Errorf("AI so'rovi: References=%v, SlideCount=%d; kutilgan %v, %d", gen.req.References, gen.req.SlideCount, c.asked, c.wantContent)
			}
			if len(cs.deck.References) != c.wantRefs {
				t.Errorf("generatorga %d ta manba berildi, kutilgan %d", len(cs.deck.References), c.wantRefs)
			}
			total := len(cs.deck.Slides) + 2
			if c.wantRefs > 0 {
				total++
			}
			if want := fmt.Sprintf("%d ta slayd", total); !strings.Contains(out.Caption, want) {
				t.Errorf("izohda %q yo'q: %s", want, out.Caption)
			}
			if got := strings.Contains(out.Summary, "manba"); got != c.asked {
				t.Errorf("admin xulosasida manbalar soni: %v, kutilgan %v (%s)", got, c.asked, out.Summary)
			}
		})
	}
}

// designAI — maxsus dizayn konsepsiyasini ham yozadigan soxta generator.
type designAI struct{ outlineAI }

func (*designAI) GenerateDesign(context.Context, ai.DesignRequest) (*ai.Design, error) {
	return &ai.Design{Name: "Deep Ocean", Mood: "calm", Cover: "split", Header: "bar",
		Colors: ai.DesignColors{Background: "#F3F7FA", Primary: "#0B4F6C", Accent: "#F2A541", Text: "#102A43"}}, nil
}

// TestCustomDesignFollowsPhotosMode — maxsus dizayn rasmli rejimda tarif
// bo'yicha rasmlar bilan, rasmsiz rejimda esa rasmsiz chiziladi.
func TestCustomDesignFollowsPhotosMode(t *testing.T) {
	for _, photos := range []bool{true, false} {
		gen := &designAI{}
		imgs := newPromptImages()
		tariffs := testTariffs()
		tr := tariffs["standard"]
		tr.AI, tr.Images = gen, imgs
		tariffs["standard"] = tr
		cs := &captureSlides{dir: t.TempDir()}
		svc := New(Config{AI: gen, Slides: cs, Images: imgs, Tariffs: tariffs})
		o := Order{WorkType: ai.WorkPresentation, Design: generator.ThemeCustom, Tariff: "standard",
			Topic: "Ipak yo'li tarixi", Volume: len(outlinePlanFixture.Slides) + 2, Language: "uz", Photos: photos}
		if _, err := svc.Build(t.Context(), o, &testProgress{}); err != nil {
			t.Fatal(err)
		}
		if gen.req.Images != photos {
			t.Errorf("photos=%v: AI so'rovida Images = %v", photos, gen.req.Images)
		}
		imgs.mu.Lock()
		drawn := len(imgs.widths)
		imgs.mu.Unlock()
		if photos != (drawn > 0) {
			t.Errorf("photos=%v: %d ta rasm chizildi", photos, drawn)
		}
		hasPic := cs.deck.CoverImage != nil
		for _, s := range cs.deck.Slides {
			hasPic = hasPic || s.Image != nil
		}
		if hasPic != photos {
			t.Errorf("photos=%v: taqdimotda rasm bor = %v", photos, hasPic)
		}
	}
}
