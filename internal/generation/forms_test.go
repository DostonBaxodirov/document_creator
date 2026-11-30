package generation

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"go.uber.org/zap"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/generator"
)

// fakeCV — rezyume matni va dizaynini qaytaradigan AI.
type fakeCV struct {
	mu        sync.Mutex
	resumeReq ai.ResumeRequest
	designReq *ai.ResumeDesignRequest
	content   *ai.ResumeContent
	err       error
}

func (f *fakeCV) GenerateResume(_ context.Context, req ai.ResumeRequest) (*ai.ResumeContent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resumeReq = req
	if f.err != nil {
		return nil, f.err
	}
	return f.content, nil
}

func (f *fakeCV) GenerateResumeDesign(_ context.Context, req ai.ResumeDesignRequest) (*ai.ResumeDesign, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.designReq = &req
	return &ai.ResumeDesign{Name: "Tungi okean", Layout: "sidebar_right", Header: "left", Heading: "bar", Skills: "tags",
		Photo: "circle", HeadingFont: "Calibri", BodyFont: "Calibri", Primary: "#123B5D", Accent: "#0E9AA7", Panel: "#0B2A43"}, nil
}

// fakePDF — PDF nusxani "yaratadi" (docx yonida bo'sh bo'lmagan fayl).
type fakePDF struct{ err error }

func (f fakePDF) Convert(_ context.Context, docx string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	out := strings.TrimSuffix(docx, ".docx") + ".pdf"
	return out, os.WriteFile(out, []byte("%PDF-1.4"), 0o600)
}

func formsService(t *testing.T, c CVWriter, pdf PDFConverter) *Service {
	t.Helper()
	docx, err := generator.NewDOCX(t.TempDir(), "", zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{Forms: docx, PDF: pdf}
	if c != nil {
		cfg.CV = c
	}
	return New(cfg)
}

func formResume() *cv.Resume {
	return &cv.Resume{
		Name: "Aliyev Vali", Position: "Frontend dasturchi", Phone: "+998 90 123 45 67",
		Jobs: []cv.Job{
			{Position: "Dasturchi", Company: "Uzum", Period: "2022 – hozir", Details: []string{"sahifa qildim"}},
			{Position: "Stajyor", Company: "Najot", Period: "2021 – 2022"},
		},
		Education: []cv.Study{{Institution: "TATU", Period: "2018 – 2022"}},
		Skills:    []string{"React"},
	}
}

func readDoc(t *testing.T, path string) string {
	t.Helper()
	return docxParts(t, path)["word/document.xml"]
}

func TestBuildResumeWithAI(t *testing.T) {
	c := &fakeCV{content: &ai.ResumeContent{
		Position: "Frontend Developer", Summary: "Frontend developer with 3 years of experience.",
		Jobs: []ai.ResumeJob{
			{Position: "Developer", Company: "Uzum", Period: "2022 – present", Bullets: []string{"Built the checkout page"}},
			{Position: "Intern", Company: "Najot", Period: "2021 – 2022", Bullets: []string{"Supported the team"}},
		},
		// Ta'lim yozuvlari soni mos emas — foydalanuvchi yozgani qoladi.
		Education: []ai.ResumeStudy{},
		Skills:    []string{"React.js"},
	}}
	s := formsService(t, c, fakePDF{})
	p := &testProgress{}
	out, err := s.Build(context.Background(), Order{WorkType: ai.WorkResume, Language: "en", Design: generator.ResumeThemeClassic,
		Resume: formResume()}, p)
	if err != nil {
		t.Fatal(err)
	}
	defer RemoveOutput(out)
	doc := readDoc(t, out.Path)
	for _, want := range []string{"Frontend Developer", "Built the checkout page", "2022 – present", "TATU", "React.js", "Work experience"} {
		if !strings.Contains(doc, want) {
			t.Errorf("rezyumeda %q yo'q", want)
		}
	}
	if c.resumeReq.Language != "English" || c.designReq != nil {
		t.Errorf("AI so'rovi: til %q, dizayn so'ralgan %v", c.resumeReq.Language, c.designReq != nil)
	}
	if out.FileName != "Resume_Aliyev_Vali.docx" || out.PDF == nil || out.PDF.FileName != "Resume_Aliyev_Vali.pdf" {
		t.Errorf("fayl nomlari: %q, PDF %+v", out.FileName, out.PDF)
	}
	if !strings.Contains(out.Caption, "Klassik") {
		t.Errorf("izohda dizayn nomi yo'q: %q", out.Caption)
	}
	if icons, open := p.icons(); len(icons) != 1 || open != 0 {
		t.Errorf("bosqichlar: %v, yakunlanmagan %d", icons, open)
	}
	if errs := RemoveOutput(out); len(errs) > 0 {
		t.Fatal(errs)
	}
	for _, path := range []string{out.Path, out.PDF.Path} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s o'chirilmagan", path)
		}
	}
}

func TestBuildResumeCustomDesign(t *testing.T) {
	c := &fakeCV{content: &ai.ResumeContent{Summary: "S"}}
	s := formsService(t, c, nil)
	out, err := s.Build(context.Background(), Order{WorkType: ai.WorkResume, Design: generator.ResumeThemeCustom,
		Requirements: "ko'k ranglarda", Resume: formResume(), Photo: generator.SamplePhoto()}, &testProgress{})
	if err != nil {
		t.Fatal(err)
	}
	defer RemoveOutput(out)
	if c.designReq == nil || c.designReq.Wishes != "ko'k ranglarda" || !c.designReq.Photo || c.designReq.Position != "Frontend dasturchi" {
		t.Errorf("dizayn so'rovi: %+v", c.designReq)
	}
	if !strings.Contains(out.Caption, "Tungi okean") || out.PDF != nil {
		t.Errorf("izoh: %q, PDF %+v", out.Caption, out.PDF)
	}
	// AI xatosi — ErrAI bilan qaytadi (foydalanuvchiga «Qayta urinish»).
	c.err = errors.New("timeout")
	if _, err := s.Build(context.Background(), Order{WorkType: ai.WorkResume, Design: generator.ResumeThemeCustom, Resume: formResume()},
		&testProgress{}); !errors.Is(err, ErrAI) {
		t.Errorf("AI xatosi ErrAI bo'lishi kerak: %v", err)
	}
}

func TestBuildResumeWithoutAI(t *testing.T) {
	s := formsService(t, nil, fakePDF{err: errors.New("soffice yo'q")})
	out, err := s.Build(context.Background(), Order{WorkType: ai.WorkResume, Design: generator.ResumeThemeCustom, Resume: formResume()}, &testProgress{})
	if err != nil {
		t.Fatal(err)
	}
	defer RemoveOutput(out)
	doc := readDoc(t, out.Path)
	if !strings.Contains(doc, "sahifa qildim") || !strings.Contains(out.Caption, "Zamonaviy") {
		t.Errorf("AI siz: foydalanuvchi matni va zaxira dizayn kutilgan (izoh %q)", out.Caption)
	}
	if out.PDF != nil {
		t.Error("PDF xatosida nusxa bo'lmasligi kerak")
	}
	if _, err := s.Build(context.Background(), Order{WorkType: ai.WorkResume}, &testProgress{}); err == nil {
		t.Error("ma'lumotsiz rezyume rad etilishi kerak")
	}
}

func TestBuildObjective(t *testing.T) {
	s := formsService(t, nil, fakePDF{})
	o := generator.SampleObjective().Data
	out, err := s.Build(context.Background(), Order{WorkType: ai.WorkObjective, Language: "uz", Objective: &o}, &testProgress{})
	if err != nil {
		t.Fatal(err)
	}
	defer RemoveOutput(out)
	doc := readDoc(t, out.Path)
	if !strings.Contains(doc, "MEHNAT FAOLIYATI") || !strings.Contains(doc, "Aliyev Vali Karimovich") {
		t.Error("obyektivka matni yo'q")
	}
	if out.FileName != "Obyektivka_Aliyev_Vali_Karimovich.docx" || out.PDF == nil {
		t.Errorf("fayl: %q, PDF %+v", out.FileName, out.PDF)
	}
	if !strings.Contains(out.Summary, "4 qarindosh") {
		t.Errorf("admin xulosasi: %q", out.Summary)
	}
	if _, err := New(Config{}).Build(context.Background(), Order{WorkType: ai.WorkObjective, Objective: &o}, &testProgress{}); !errors.Is(err, errNoForms) {
		t.Errorf("generatorsiz: %v", err)
	}
}
