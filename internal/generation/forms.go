package generation

// forms.go — anketa hujjatlari: rezyume va obyektivka (.docx, ixtiyoriy PDF
// nusxa bilan).
//
// Rezyumeda AI foydalanuvchi yozgan ma'lumotlarni tahrirlaydi (profil,
// natijaga yo'naltirilgan bandlar, hujjat tiliga tarjima) va maxsus dizaynda
// mos dizayn yaratadi — ikkalasi parallel. AI qaytargan ish joylari yoki
// ta'lim yozuvlari soni kiritilganidan farq qilsa, o'sha bo'limda
// foydalanuvchi yozgani ishlatiladi (ma'lumot yo'qolmasligi uchun).
//
// Obyektivka — rasmiy shakl: AI ishlatilmaydi, ma'lumotlar kiritilganicha
// joylanadi.

import (
	"context"
	"errors"
	"fmt"
	"html"
	"os"
	"strings"
	"time"

	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/lang"
)

// errNoForms — rezyume/obyektivka generatori ulanmagan.
var errNoForms = errors.New("rezyume va obyektivka generatori ulanmagan")

// customFallbackTheme — AI ulanmaganda maxsus dizayn o'rniga ishlatiladigan dizayn.
const customFallbackTheme = generator.ResumeThemeModern

// buildResume rezyumeni yaratadi.
func (s *Service) buildResume(ctx context.Context, progress Progress, o Order, log *zap.Logger) (*Output, error) {
	if s.forms == nil {
		return nil, errNoForms
	}
	if o.Resume == nil || strings.TrimSpace(o.Resume.Name) == "" {
		return nil, errors.New("rezyume ma'lumotlari yo'q")
	}
	li := lang.Get(o.Language)
	src := *o.Resume
	doc := resumeFromForm(src)
	doc.Lang, doc.Photo, doc.Theme = string(li.Code), o.Photo, o.Design

	custom := o.Design == generator.ResumeThemeCustom
	var aiDesign *ai.ResumeDesign
	if s.cv != nil {
		g, gctx := errgroup.WithContext(ctx)
		var content *ai.ResumeContent
		goRecover(g, log, "rezyume matni", func() error {
			report, stop := progress.Stage(ResumeStage)
			defer stop()
			report(0, 1)
			started := time.Now()
			c, err := s.cv.GenerateResume(gctx, ai.ResumeRequest{Language: li.Prompt, Resume: src})
			if err != nil {
				return fmt.Errorf("%w: rezyume: %w", ErrAI, err)
			}
			content = c
			log.Info("resume content generated", zap.Int("jobs", len(c.Jobs)), zap.Int("skills", len(c.Skills)),
				zap.Duration("took", time.Since(started)))
			return nil
		})
		if custom {
			goRecover(g, log, "rezyume dizayni", func() error {
				d, err := designStep(progress, log, "resume design generated", func() (*ai.ResumeDesign, error) {
					return s.cv.GenerateResumeDesign(gctx, ai.ResumeDesignRequest{
						Position: src.Position, Language: li.Prompt, Wishes: o.Requirements, Photo: len(o.Photo) > 0})
				}, func(d *ai.ResumeDesign) []zap.Field {
					return []zap.Field{zap.String("name", d.Name), zap.String("layout", d.Layout), zap.String("heading", d.Heading),
						zap.String("primary", d.Primary), zap.String("panel", d.Panel)}
				})
				aiDesign = d
				return err
			})
		}
		if err := g.Wait(); err != nil {
			return nil, err
		}
		mergeResume(&doc, content, log)
	}
	designName := ""
	switch {
	case custom && aiDesign != nil:
		spec := aiDesign.Spec()
		doc.Custom = &spec
		designName = "✨ " + aiDesign.Name + " (maxsus dizayn)"
		if aiDesign.Name == "" {
			designName = "✨ Maxsus dizayn"
		}
	case custom:
		doc.Theme = customFallbackTheme
	}
	if t, ok := generator.FindResumeTheme(doc.Theme); ok && doc.Custom == nil {
		designName = t.Emoji + " " + t.Name
	}

	path, err := s.forms.BuildResume(ctx, doc)
	if err != nil {
		return nil, fmt.Errorf("rezyume: %w", err)
	}
	base := formFileBase(li.Labels.CV.FileName, src.Name)
	caption := fmt.Sprintf("📎 <b>%s</b>\n%s · %s", html.EscapeString(src.Name), html.EscapeString(WorkTypeName(o.WorkType)),
		html.EscapeString(designName))
	summary := fmt.Sprintf("%s · %d ish joyi · %d ta'lim · %d ko'nikma", designName, len(doc.Jobs), len(doc.Education), len(doc.Skills))
	if len(o.Photo) > 0 {
		summary += " · 🖼 rasm"
	}
	out := &Output{
		Path:     path,
		FileName: base + ".docx",
		MIME:     docxMIME,
		Caption:  caption,
		Summary:  summary,
		LogFields: []zap.Field{
			zap.String("design", o.Design),
			zap.Bool("custom", doc.Custom != nil),
			zap.Int("jobs", len(doc.Jobs)),
			zap.Bool("photo", len(o.Photo) > 0),
		},
	}
	s.attachPDF(ctx, log, out, base)
	return out, nil
}

// buildObjective obyektivkani yaratadi (AI siz).
func (s *Service) buildObjective(ctx context.Context, o Order, log *zap.Logger) (*Output, error) {
	if s.forms == nil {
		return nil, errNoForms
	}
	if o.Objective == nil || strings.TrimSpace(o.Objective.Name) == "" {
		return nil, errors.New("obyektivka ma'lumotlari yo'q")
	}
	li := lang.Get(o.Language)
	d := *o.Objective
	path, err := s.forms.BuildObjective(ctx, generator.Objective{Lang: string(li.Code), Photo: o.Photo, Data: d})
	if err != nil {
		return nil, fmt.Errorf("obyektivka: %w", err)
	}
	base := formFileBase(li.Labels.Obj.FileName, d.Name)
	out := &Output{
		Path:     path,
		FileName: base + ".docx",
		MIME:     docxMIME,
		Caption:  fmt.Sprintf("📎 <b>%s</b>\n%s", html.EscapeString(d.Name), html.EscapeString(WorkTypeName(o.WorkType))),
		Summary: fmt.Sprintf("%d qator mehnat faoliyati · %d qarindosh · %s", len(d.Work), len(d.Relatives),
			map[bool]string{true: "🖼 rasm bilan", false: "rasmsiz"}[len(o.Photo) > 0]),
		LogFields: []zap.Field{
			zap.Int("work", len(d.Work)),
			zap.Int("relatives", len(d.Relatives)),
			zap.Bool("photo", len(o.Photo) > 0),
		},
	}
	s.attachPDF(ctx, log, out, base)
	return out, nil
}

// attachPDF konvertor ulangan bo'lsa, faylning PDF nusxasini yaratadi. Xato
// bo'lsa — faqat logga yoziladi (foydalanuvchi .docx ni baribir oladi).
func (s *Service) attachPDF(ctx context.Context, log *zap.Logger, out *Output, base string) {
	if s.pdf == nil {
		return
	}
	pdf, err := s.pdf.Convert(ctx, out.Path)
	if err != nil {
		log.Warn("pdf conversion failed", zap.Error(err))
		return
	}
	out.PDF = &Attachment{Path: pdf, FileName: base + ".pdf", MIME: pdfMIME}
}

// formFileBase fayl nomi (kengaytmasiz): "Rezyume_Aliyev_Vali".
func formFileBase(prefix, name string) string {
	return strings.TrimSuffix(documentFileName(prefix+" "+name, ".docx"), ".docx")
}

// RemoveOutput natija fayllarini (asosiy va PDF nusxa) o'chiradi.
func RemoveOutput(out *Output) []error {
	var errs []error
	for _, p := range []string{out.Path, pdfPath(out)} {
		if p == "" {
			continue
		}
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			errs = append(errs, err)
		}
	}
	return errs
}

func pdfPath(out *Output) string {
	if out.PDF == nil {
		return ""
	}
	return out.PDF.Path
}

// resumeFromForm foydalanuvchi ma'lumotlarini rezyume generatori kirishiga
// aylantiradi (AI siz — yozilganicha).
func resumeFromForm(r cv.Resume) generator.Resume {
	doc := generator.Resume{
		Name: r.Name, Position: r.Position, Phone: r.Phone, Email: r.Email, City: r.City,
		Links: r.Links, Summary: r.Summary, Skills: r.Skills, Languages: r.Languages, Courses: r.Courses,
	}
	for _, j := range r.Jobs {
		doc.Jobs = append(doc.Jobs, generator.ResumeJob{Position: j.Position, Company: j.Company, Period: j.Period, Bullets: j.Details})
	}
	for _, e := range r.Education {
		doc.Education = append(doc.Education, generator.ResumeStudy{Institution: e.Institution, Degree: e.Degree, Period: e.Period})
	}
	return doc
}

// mergeResume AI tahririni rezyumega qo'shadi. Bo'lim AI javobida bo'sh yoki
// yozuvlar soni mos kelmasa — foydalanuvchi yozgani qoladi.
func mergeResume(doc *generator.Resume, c *ai.ResumeContent, log *zap.Logger) {
	if c == nil {
		return
	}
	if c.Position != "" {
		doc.Position = c.Position
	}
	if c.City != "" && doc.City != "" {
		doc.City = c.City
	}
	if c.Summary != "" {
		doc.Summary = c.Summary
	}
	if len(c.Jobs) == len(doc.Jobs) {
		for i, j := range c.Jobs {
			dst := &doc.Jobs[i]
			dst.Position, dst.Company, dst.Period = orKeep(j.Position, dst.Position), orKeep(j.Company, dst.Company), orKeep(j.Period, dst.Period)
			if len(j.Bullets) > 0 {
				dst.Bullets = j.Bullets
			}
		}
	} else {
		log.Warn("AI returned different number of jobs, keeping user text", zap.Int("got", len(c.Jobs)), zap.Int("want", len(doc.Jobs)))
	}
	if len(c.Education) == len(doc.Education) {
		for i, e := range c.Education {
			dst := &doc.Education[i]
			dst.Institution, dst.Degree, dst.Period = orKeep(e.Institution, dst.Institution), orKeep(e.Degree, dst.Degree), orKeep(e.Period, dst.Period)
		}
	} else {
		log.Warn("AI returned different number of studies, keeping user text", zap.Int("got", len(c.Education)), zap.Int("want", len(doc.Education)))
	}
	for _, f := range []struct {
		dst *[]string
		src []string
	}{{&doc.Skills, c.Skills}, {&doc.Languages, c.Languages}, {&doc.Courses, c.Courses}} {
		if len(*f.dst) > 0 && len(f.src) > 0 {
			*f.dst = f.src
		}
	}
}

// orKeep AI qiymati bo'sh bo'lsa, eski qiymatni qoldiradi.
func orKeep(v, old string) string {
	if strings.TrimSpace(v) == "" {
		return old
	}
	return v
}
