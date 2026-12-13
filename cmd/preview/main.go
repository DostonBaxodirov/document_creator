// Command preview har bir dizayn mavzusida namunaviy taqdimot yaratadi
// (AI va Telegram'siz). Dizaynni o'zgartirgandan keyin natijani tez ko'rish
// uchun ishlatiladi:
//
//	go run ./cmd/preview -out ./previews
//	go run ./cmd/preview -out ./previews -theme zamonaviy
//	go run ./cmd/preview -out ./previews -lang ru   # titul/yakuniy slayd yozuvlari ruscha
//	go run ./cmd/preview -out ./previews -refs      # "Foydalanilgan adabiyotlar" slaydi bilan
//	go run ./cmd/preview -out ./previews -lang de -glossary  # izohli lug'at slaydi bilan (nemischa–o'zbekcha)
//
// Rasmli dizaynlarda sukut bo'yicha namunaviy (gradientli) rasmlar qo'yiladi.
// Haqiqiy AI rasmlar bilan sinash uchun (.env dagi OPENAI_API_KEY,
// OPENAI_IMAGE_MODEL va OPENAI_IMAGE_QUALITY ishlatiladi, pullik — har bir
// rasm uchun bir necha sent):
//
//	go run ./cmd/preview -photos -theme okean
//
// Har bir qatorda fayl yo'li va mavzu nomi (TAB bilan) chiqariladi.
// Slaydlarni rasmga aylantirish (LibreOffice o'rnatilgan bo'lsa):
//
//	soffice --headless --convert-to pdf --outdir ./previews ./previews/*.pptx
//
// Bot dizayn tanlashda ko'rsatadigan templates/designs.png rasmi
// scripts/design_preview.py bilan shu vosita orqali yangilanadi.
//
// Word dizaynlari (mustaqil ish, referat) namunalari — .docx:
//
//	go run ./cmd/preview -out ./previews -docs
//
// templates/doc_designs.png esa scripts/doc_design_preview.py bilan yangilanadi.
//
// Rezyume dizaynlari va obyektivka namunalari — .docx (rasm o'rnida siluet):
//
//	go run ./cmd/preview -out ./previews -cv
//
// Bot rezyume dizaynini tanlashda yuboradigan templates/resume/*.png rasmlari
// scripts/resume_preview.py bilan yangilanadi.
//
// Mavzularning aksent ranglari (JSON: {"mavzu": "#RRGGBB"}; design_preview.py
// raqamli doiralarni shu ranglarda chizadi):
//
//	go run ./cmd/preview -accents
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"

	"telegram-presentation-bot/internal/config"
	"telegram-presentation-bot/internal/generation"
	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/images"
	"telegram-presentation-bot/internal/lang"
)

func main() {
	tpl := flag.String("template", "templates/template.pptx", "asosiy .pptx paket")
	out := flag.String("out", "previews", "natija papkasi")
	only := flag.String("theme", "", "faqat shu mavzu (bo'sh — barchasi)")
	photos := flag.Bool("photos", false, "haqiqiy AI rasmlar (OpenAI; pullik); berilmasa — namunaviy rasmlar")
	language := flag.String("lang", "", "yozuvlar tili: uz, uz-cyrl, ru, en, de (bo'sh — uz)")
	refs := flag.Bool("refs", false, "yakuniy slayddan oldin \"Foydalanilgan adabiyotlar\" slaydi (namunaviy ro'yxat)")
	glossary := flag.Bool("glossary", false, "xulosadan keyin izohli lug'at slaydi (namunaviy nemischa–o'zbekcha lug'at)")
	docs := flag.Bool("docs", false, "Word dizaynlari namunalari (.docx): tayyor dizaynlar va maxsus dizayn namunalari")
	cvs := flag.Bool("cv", false, "rezyume dizaynlari va obyektivka namunalari (.docx)")
	accents := flag.Bool("accents", false, `mavzularning aksent ranglarini JSON ko'rinishida chiqarish: {"mavzu": "#RRGGBB"}`)
	mode := flag.String("mode", "all", "taqdimot rejimi: all — barcha dizaynlar, plain — rasmsizlar, photos — rasmlilar (maxsus dizayn namunalarisiz)")
	flag.Parse()

	if *accents {
		if err := printAccents(); err != nil {
			fmt.Fprintln(os.Stderr, "preview:", err)
			os.Exit(1)
		}
		return
	}
	if *cvs {
		if err := runCV(*out, *language); err != nil {
			fmt.Fprintln(os.Stderr, "preview:", err)
			os.Exit(1)
		}
		return
	}
	if *docs {
		if err := runDocs(*out); err != nil {
			fmt.Fprintln(os.Stderr, "preview:", err)
			os.Exit(1)
		}
		return
	}
	if *mode != "all" && *mode != "plain" && *mode != "photos" {
		fmt.Fprintln(os.Stderr, "preview: -mode noto'g'ri:", *mode, "(all, plain yoki photos)")
		os.Exit(2)
	}
	if err := run(*tpl, *out, *only, *mode, *photos, *language, *refs, *glossary); err != nil {
		fmt.Fprintln(os.Stderr, "preview:", err)
		os.Exit(1)
	}
}

func run(tpl, out, only, mode string, photos bool, language string, refs, glossary bool) error {
	ctx := context.Background()
	if language != "" {
		if _, ok := lang.Find(language); !ok {
			return fmt.Errorf("-lang noto'g'ri: %q (uz, uz-cyrl, ru, en yoki de)", language)
		}
	}
	if err := os.MkdirAll(out, 0o750); err != nil {
		return err
	}
	g, err := generator.NewPPTX(tpl, out, zap.NewNop())
	if err != nil {
		return err
	}

	var svc *images.Service
	if photos {
		aiCfg, imgCfg, err := config.LoadImages()
		if err != nil {
			return err
		}
		log, _ := zap.NewDevelopment()
		if svc, err = images.New(aiCfg, imgCfg, log); err != nil {
			return err
		}
		if !svc.Available() {
			return fmt.Errorf("rasm provayderi ulanmagan: .env da OPENAI_API_KEY bering")
		}
	}

	// AI maxsus dizayni: namunaviy spetsifikatsiyalar (-theme custom).
	if only == generator.ThemeCustom || only == "" && svc == nil && mode == "all" {
		for i, spec := range generator.SampleCustomSpecs() {
			deck := generator.SampleCustomDeck(spec)
			name := fmt.Sprintf("namuna-custom-%d", i+1)
			if refs {
				deck.References = generator.SampleReferences()
				name += refsSuffix
			}
			if glossary {
				deck.Glossary, deck.GlossaryPair = generator.SampleGlossary()
				name += glossarySuffix
			}
			tmp, err := g.Build(ctx, deck)
			if err != nil {
				return fmt.Errorf("custom %d: %w", i+1, err)
			}
			dst := filepath.Join(out, name+".pptx")
			if err := os.Rename(tmp, dst); err != nil {
				return err
			}
			fmt.Printf("%s\t✨ %s\n", dst, spec.Name)
		}
		if only == generator.ThemeCustom {
			return nil
		}
	}

	themes := generator.Themes()
	if mode != "all" {
		themes = generator.ThemesFor(mode == "photos")
	}
	for _, t := range themes {
		if only != "" && t.ID != only || svc != nil && !t.Photos {
			continue
		}
		deck := generator.SampleDeck(t.ID)
		name := "namuna-" + t.ID
		if language != "" {
			deck.Lang = language
			deck.WorkType = lang.Get(language).Labels.TitlePresentation
			name += "-" + language
		}
		if refs {
			deck.References = generator.SampleReferences()
			name += refsSuffix
		}
		if glossary {
			deck.Glossary, deck.GlossaryPair = generator.SampleGlossary()
			name += glossarySuffix
		}
		if svc != nil {
			placed, total, provider := addPhotos(ctx, svc, &deck)
			fmt.Fprintf(os.Stderr, "%s: %d/%d ta AI rasm (%s)\n", t.ID, placed, total, provider)
			name += photoSuffix
		}
		tmp, err := g.Build(ctx, deck)
		if err != nil {
			return fmt.Errorf("%s: %w", t.ID, err)
		}
		dst := filepath.Join(out, name+".pptx")
		if err := os.Rename(tmp, dst); err != nil {
			return err
		}
		fmt.Printf("%s\t%s\n", dst, t.Name)
	}
	return nil
}

// refsSuffix — adabiyotlar slaydli namuna fayli nomining qo'shimchasi
// (scripts/design_preview.py oddiy namunalardan foydalanadi — ular o'zgarmaydi).
const refsSuffix = "-refs"

// glossarySuffix — izohli lug'at slaydli namuna fayli nomining qo'shimchasi.
const glossarySuffix = "-gloss"

// photoSuffix — haqiqiy AI rasmli namuna fayli nomining qo'shimchasi
// (namuna-<mavzu>-ai.pptx; scripts/design_preview.py shunga tayanadi).
const photoSuffix = "-ai"

// addPhotos namunaviy rasmlarni haqiqiy AI rasmlar bilan almashtiradi
// (bot bilan bir xil: rasm qo'yiladigan slaydlar va shakllar dizayndan). provider — rasmni chizgan provayder nomi
// ("-" — birorta ham rasm chizilmadi).
func addPhotos(ctx context.Context, svc *images.Service, d *generator.Deck) (placed, total int, provider string) {
	cover, descs := generator.SamplePhotoPrompts(d.Theme)
	design := generator.DesignFor(d.Theme, d.Custom)
	reqs := []images.Request{{Prompt: design.PhotoPrompt(cover), Shape: generation.ImageShape(design.CoverShape())}}
	targets := []int{-1}
	d.CoverImage = nil
	for i := range d.Slides {
		d.Slides[i].Image = nil
		if i < len(descs) && design.SlideTakesPhoto(d.Slides[i]) {
			reqs = append(reqs, images.Request{Prompt: design.PhotoPrompt(descs[i]), Shape: generation.ImageShape(design.SlideShape())})
			targets = append(targets, i)
		}
	}
	provider = "-"
	for k, r := range svc.Generate(ctx, reqs, nil) {
		pic, err := generator.NewPicture(r.Data)
		if err != nil {
			continue
		}
		if targets[k] < 0 {
			d.CoverImage = pic
		} else {
			d.Slides[targets[k]].Image = pic
		}
		placed++
		provider = r.Provider
	}
	return placed, len(reqs), provider
}

// printAccents har bir mavzuning aksent rangini JSON obyekt sifatida
// chiqaradi: {"akademik": "#C9A227", ...} (scripts/design_preview.py uchun).
func printAccents() error {
	accents := make(map[string]string, len(generator.Themes()))
	for _, t := range generator.Themes() {
		accents[t.ID] = generator.ThemeAccent(t.ID)
	}
	return json.NewEncoder(os.Stdout).Encode(accents)
}

// runDocs har bir Word dizaynida namunaviy hujjat yaratadi: tayyor dizaynlar
// (namuna-<id>.docx) va rasmli maxsus dizayn namunalari (namuna-doc-custom-N.docx).
func runDocs(out string) error {
	if err := os.MkdirAll(out, 0o750); err != nil {
		return err
	}
	g, err := generator.NewDOCX(out, "O'ZBEKISTON RESPUBLIKASI OLIY TA'LIM, FAN VA INNOVATSIYALAR VAZIRLIGI", zap.NewNop())
	if err != nil {
		return err
	}
	save := func(p generator.Paper, name, label string) error {
		tmp, err := g.Build(context.Background(), p)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		dst := filepath.Join(out, name+".docx")
		if err := os.Rename(tmp, dst); err != nil {
			return err
		}
		fmt.Printf("%s\t%s\n", dst, label)
		return nil
	}
	for _, t := range generator.DocThemes() {
		if err := save(generator.SamplePaper(t.ID, nil, false), "namuna-"+t.ID, t.Emoji+" "+t.Name); err != nil {
			return err
		}
	}
	for i, spec := range generator.SampleDocSpecs() {
		if err := save(generator.SamplePaper("", &spec, true), fmt.Sprintf("namuna-doc-custom-%d", i+1), "✨ "+spec.Name); err != nil {
			return err
		}
	}
	return nil
}

// runCV har bir rezyume dizaynida namunaviy rezyume (namuna-cv_<id>.docx),
// maxsus dizayn namunalari (namuna-cv-custom-N.docx) va obyektivka
// (namuna-obyektivka.docx) yaratadi. language — yozuvlar tili (bo'sh — uz).
func runCV(out, language string) error {
	if language != "" {
		if _, ok := lang.Find(language); !ok {
			return fmt.Errorf("-lang noto'g'ri: %q (uz, uz-cyrl, ru, en yoki de)", language)
		}
	}
	if err := os.MkdirAll(out, 0o750); err != nil {
		return err
	}
	g, err := generator.NewDOCX(out, "", zap.NewNop())
	if err != nil {
		return err
	}
	ctx := context.Background()
	save := func(tmp, name, label string) error {
		dst := filepath.Join(out, name+".docx")
		if err := os.Rename(tmp, dst); err != nil {
			return err
		}
		fmt.Printf("%s\t%s\n", dst, label)
		return nil
	}
	for _, t := range generator.ResumeThemes() {
		r := generator.SampleResume(t.ID, nil)
		r.Lang = language
		tmp, err := g.BuildResume(ctx, r)
		if err != nil {
			return fmt.Errorf("%s: %w", t.ID, err)
		}
		if err := save(tmp, "namuna-"+t.ID, t.Emoji+" "+t.Name); err != nil {
			return err
		}
	}
	for i, spec := range generator.SampleResumeSpecs() {
		r := generator.SampleResume(generator.ResumeThemeCustom, &spec)
		r.Lang = language
		tmp, err := g.BuildResume(ctx, r)
		if err != nil {
			return fmt.Errorf("cv custom %d: %w", i+1, err)
		}
		if err := save(tmp, fmt.Sprintf("namuna-cv-custom-%d", i+1), "✨ "+spec.Name); err != nil {
			return err
		}
	}
	o := generator.SampleObjective()
	o.Lang = language
	tmp, err := g.BuildObjective(ctx, o)
	if err != nil {
		return fmt.Errorf("obyektivka: %w", err)
	}
	return save(tmp, "namuna-obyektivka", "🗂 Obyektivka")
}
