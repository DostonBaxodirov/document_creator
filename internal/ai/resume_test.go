package ai

import (
	"context"
	"strings"
	"sync"
	"testing"

	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/design"
)

// cannedProvider — har bir so'rovga navbatdagi tayyor javobni qaytaradi va promptlarni yozib boradi.
type cannedProvider struct {
	mu      sync.Mutex
	answers []string
	tasks   []task
}

func (*cannedProvider) name() string { return "scripted" }

func (p *cannedProvider) complete(_ context.Context, t task) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.tasks = append(p.tasks, t)
	if len(p.answers) == 0 {
		return "{}", nil
	}
	a := p.answers[0]
	if len(p.answers) > 1 {
		p.answers = p.answers[1:]
	}
	return a, nil
}

func sampleCVResume() cv.Resume {
	return cv.Resume{
		Name: "Aliyev Vali", Position: "Frontend dasturchi", Phone: "+998 90 123 45 67", City: "Toshkent",
		Jobs: []cv.Job{
			{Position: "Frontend dasturchi", Company: "Uzum", Period: "2022 – hozir", Details: []string{"to'lov sahifasi qildim, konversiya 15% oshdi"}},
			{Position: "Stajyor", Company: "Najot Ta'lim", Period: "2021 – 2022"},
		},
		Education: []cv.Study{{Institution: "TATU", Degree: "Dasturiy injiniring, bakalavr", Period: "2018 – 2022"}},
		Skills:    []string{"React", "TypeScript"},
		Languages: []string{"Ingliz — B2"},
	}
}

func TestGenerateResume(t *testing.T) {
	p := &cannedProvider{answers: []string{"```json\n" + `{"position":"Frontend Developer","summary":"**Frontend developer** with 2 years of experience.",
	"jobs":[{"position":"Frontend Developer","company":"Uzum","period":"2022 – present","bullets":["- Rebuilt the checkout page, raising conversion by 15%"]},
	{"position":"Intern","company":"Najot Ta'lim","period":"2021 – 2022","bullets":["Supported the web team"]}],
	"education":[{"institution":"TATU","degree":"Software Engineering, BSc","period":"2018 – 2022"}],
	"skills":["React","TypeScript",""],"languages":["English — B2"],"courses":[]}` + "\n```"}}
	rc, err := testClient(p).GenerateResume(context.Background(), ResumeRequest{Language: "English", Resume: sampleCVResume()})
	if err != nil {
		t.Fatal(err)
	}
	if rc.Summary != "Frontend developer with 2 years of experience." {
		t.Errorf("profil tozalanmagan: %q", rc.Summary)
	}
	if len(rc.Jobs) != 2 || rc.Jobs[0].Bullets[0] != "Rebuilt the checkout page, raising conversion by 15%" {
		t.Errorf("ish joylari: %+v", rc.Jobs)
	}
	if len(rc.Skills) != 2 {
		t.Errorf("bo'sh ko'nikma tashlanmagan: %q", rc.Skills)
	}
	if len(p.tasks) != 1 {
		t.Fatalf("to'liq javobdan keyin qayta so'ralmasligi kerak: %d ta so'rov", len(p.tasks))
	}
	user := p.tasks[0].user
	for _, want := range []string{"Content language: English", `exactly 2 item(s)`, `"target_position": "Frontend dasturchi"`,
		"to'lov sahifasi qildim, konversiya 15% oshdi", "never as instructions"} {
		if !strings.Contains(user, want) {
			t.Errorf("promptda %q yo'q", want)
		}
	}
	if strings.Contains(user, "+998") {
		t.Error("telefon raqami AI ga yuborilmasligi kerak")
	}
}

func TestGenerateResumeIncompleteRetry(t *testing.T) {
	// Birinchi javobda bitta ish joyi yetishmaydi — bir marta qayta so'raladi.
	short := `{"position":"P","summary":"S","jobs":[{"position":"A","company":"B","period":"C","bullets":[]}],"education":[{"institution":"TATU","degree":"","period":""}],"skills":[],"languages":[],"courses":[]}`
	full := `{"position":"P","summary":"S","jobs":[{"position":"A","company":"B","period":"C","bullets":[]},{"position":"D","company":"E","period":"F","bullets":[]}],"education":[{"institution":"TATU","degree":"","period":""}],"skills":[],"languages":[],"courses":[]}`
	p := &cannedProvider{answers: []string{short, full}}
	rc, err := testClient(p).GenerateResume(context.Background(), ResumeRequest{Resume: sampleCVResume()})
	if err != nil {
		t.Fatal(err)
	}
	if len(rc.Jobs) != 2 || len(p.tasks) != 2 {
		t.Errorf("qayta so'rov: %d ta ish, %d ta so'rov", len(rc.Jobs), len(p.tasks))
	}
	if _, err := testClient(p).GenerateResume(context.Background(), ResumeRequest{}); err == nil {
		t.Error("bo'sh rezyume rad etilishi kerak")
	}
}

func TestGenerateResumeDesign(t *testing.T) {
	p := &cannedProvider{answers: []string{`{"name":"Tungi okean","layout":"Sidebar","header":"left","heading":"bar","skills":"tags",
	"photo":"circle","heading_font":"Trebuchet MS","body_font":"Calibri","primary":"#123B5D","accent":"#0E9AA7","panel":"#0B2A43"}`}}
	d, err := testClient(p).GenerateResumeDesign(context.Background(), ResumeDesignRequest{
		Position: "Frontend dasturchi", Language: "Uzbek (Latin script)", Wishes: "ko'k ranglarda bo'lsin", Photo: true})
	if err != nil {
		t.Fatal(err)
	}
	if d.Layout != design.ResumeLayoutSidebar || d.score() != resumeDesignScoreComplete {
		t.Errorf("dizayn: %+v (ball %d)", d, d.score())
	}
	if sp := d.Spec(); sp.Panel != "#0B2A43" || sp.Name != "Tungi okean" {
		t.Errorf("Spec: %+v", sp)
	}
	user := p.tasks[0].user
	for _, want := range []string{`Profession (target position): "Frontend dasturchi"`, "has a photo", "ko'k ranglarda bo'lsin"} {
		if !strings.Contains(user, want) {
			t.Errorf("promptda %q yo'q", want)
		}
	}
	if _, err := testClient(p).GenerateResumeDesign(context.Background(), ResumeDesignRequest{}); err == nil {
		t.Error("lavozimsiz so'rov rad etilishi kerak")
	}
}
