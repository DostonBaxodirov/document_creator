package bot

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"go.uber.org/zap"
	tele "gopkg.in/telebot.v3"

	"telegram-presentation-bot/internal/ai"
	"telegram-presentation-bot/internal/config"
	"telegram-presentation-bot/internal/cv"
	"telegram-presentation-bot/internal/generator"
	"telegram-presentation-bot/internal/lang"
	"telegram-presentation-bot/internal/storage"
)

// stubForms — haqiqiy DOCX o'rniga kichik fayl yozadigan rezyume/obyektivka generatori.
type stubForms struct {
	dir string
	got chan any // yaratilgan hujjat ma'lumotlari (ixtiyoriy)
}

func (f stubForms) write(name string, v any) (string, error) {
	if f.got != nil {
		f.got <- v
	}
	file, err := os.CreateTemp(f.dir, name+"-*.docx")
	if err != nil {
		return "", err
	}
	defer file.Close()
	_, err = file.WriteString(name)
	return file.Name(), err
}

func (f stubForms) BuildResume(_ context.Context, r generator.Resume) (string, error) {
	return f.write("resume", r)
}

func (f stubForms) BuildObjective(_ context.Context, o generator.Objective) (string, error) {
	return f.write("objective", o)
}

// stubPDF — docx yonida PDF fayl yaratadi.
type stubPDF struct{}

func (stubPDF) Convert(_ context.Context, docx string) (string, error) {
	out := strings.TrimSuffix(docx, ".docx") + ".pdf"
	return out, os.WriteFile(out, []byte("%PDF"), 0o600)
}

var formPayment = config.PaymentConfig{Enabled: true, PriceSlidePhoto: 300, PriceSlidePlain: 250, PriceDocument: 7000,
	PricePage: 200, PriceResume: 3000, PriceObjective: 3000}

// formHandler soxta Telegram serveriga ulangan, to'lovsiz handler.
func formHandler(t *testing.T, sessions SessionStore, b Builders) (*Handler, func() []apiCall) {
	t.Helper()
	bot, calls := fakeTelegram(t, "")
	h := NewHandler(context.Background(), sessions, &fakeDocAI{}, b, zap.NewNop(), Options{
		Limits: config.LimitsConfig{MinSlides: 5, MaxSlides: 50, MinPages: 5, MaxPages: 30}, MaxConcurrentJobs: 1,
	})
	h.bot = bot
	return h, calls
}

// formUser — test foydalanuvchisining xabarlari va tugma bosishlari.
type formUser struct {
	t  *testing.T
	h  *Handler
	id int64
}

func (u formUser) text(msg string) {
	u.t.Helper()
	if err := u.h.onText(fbText(u.h, u.id, msg, nil)); err != nil {
		u.t.Fatalf("%q: %v", msg, err)
	}
}

func (u formUser) press(handler func(tele.Context) error, unique, data string) {
	u.t.Helper()
	if err := handler(fbCallback(u.h, u.id, unique, data)); err != nil {
		u.t.Fatalf("%s/%s: %v", unique, data, err)
	}
}

func (u formUser) photo(fileID string) {
	u.t.Helper()
	user := &tele.User{ID: u.id, Username: fmt.Sprintf("u%d", u.id)}
	chat := &tele.Chat{ID: u.id, Type: tele.ChatPrivate}
	msg := &tele.Message{ID: 2, Sender: user, Chat: chat, Photo: &tele.Photo{File: tele.File{FileID: fileID, FileSize: 50_000}}}
	if err := u.h.onPhoto(u.h.bot.NewContext(tele.Update{Message: msg})); err != nil {
		u.t.Fatal(err)
	}
}

func lastText(calls []apiCall, chatID int64) string {
	msgs := callsTo(calls, chatID)
	if len(msgs) == 0 {
		return ""
	}
	return msgs[len(msgs)-1]
}

func TestFormWorkTypesAndPricing(t *testing.T) {
	for _, w := range []ai.WorkType{ai.WorkResume, ai.WorkObjective} {
		if _, ok := findWorkType(w); !ok {
			t.Errorf("%s ish turlari ro'yxatida yo'q", w)
		}
	}
	h := customHandler(&fakeBilling{})
	h.opts.Payment = formPayment
	for _, s := range []*storage.Session{
		{WorkType: string(ai.WorkResume), Design: generator.ResumeThemeModern},
		{WorkType: string(ai.WorkResume), Design: generator.ResumeThemeCustom},
		{WorkType: string(ai.WorkObjective)},
	} {
		if k := h.kindOf(s); k != storage.KindPlain {
			t.Errorf("%s/%s: toifa %q, kutilgan plain", s.WorkType, s.Design, k)
		}
		p := h.priceFor(s.WorkType, s.Volume, h.kindOf(s))
		if p.Total != 3000 || p.Unit != "" || p.detail() != "" {
			t.Errorf("%s/%s: narx %+v", s.WorkType, s.Design, p)
		}
		if isCustom(s) {
			t.Errorf("%s/%s tarifli maxsus dizayn deb hisoblanmasligi kerak", s.WorkType, s.Design)
		}
	}
	if got := orderLabel(string(ai.WorkResume), storage.KindPlain); got != "Rezyume (CV)" {
		t.Errorf("orderLabel = %q", got)
	}
	if got := waitMessage(string(ai.WorkObjective)); got != msgGeneratingForm {
		t.Errorf("waitMessage = %q", got)
	}
	if !strings.Contains(h.pricingText(), "Rezyume — 3 000 so'm") || !strings.Contains(h.guideText(), "🗂 Obyektivka: 3 000 so'm") {
		t.Errorf("narxlar matnida rezyume/obyektivka yo'q:\n%s", h.pricingText())
	}
}

// TestResumeFlow — rezyume boshidan oxirigacha: til → dizayn → savollar →
// ro'yxatlar → rasm (dizaynda rasm o'rni bor) → tasdiqlash.
func TestResumeFlow(t *testing.T) {
	const id = 31
	sessions := newMemSessions(storage.Session{UserID: id, ChatID: id, State: string(StateLanguage), WorkType: string(ai.WorkResume)})
	h, calls := formHandler(t, sessions, Builders{})
	u := formUser{t, h, id}

	u.press(h.onLanguage, cbLanguage, "en")
	if st := sessions.state(id); st != string(StateDesign) {
		t.Fatalf("tildan keyin holat %q, kutilgan dizayn tanlash", st)
	}
	if got := lastText(calls(), id); !strings.Contains(got, "Rezyume dizaynini tanlang") || !strings.Contains(got, "Maxsus dizayn") {
		t.Errorf("dizayn tanlash xabari: %q", got)
	}
	u.press(h.onDesign, cbDesign, generator.ResumeThemeModern)
	if st := sessions.state(id); st != string(StateCVName) {
		t.Fatalf("dizayndan keyin holat %q", st)
	}
	if !strings.Contains(lastText(calls(), id), "rezyume <b>English</b> tilida") {
		t.Errorf("til eslatmasi yo'q: %q", lastText(calls(), id))
	}

	u.text("Aliyev Vali")
	u.text("Frontend dasturchi")
	u.text("90 123 45 67")
	u.text(btnSkip) // email
	u.text("Toshkent")
	u.text("linkedin.com/in/vali")
	if st := sessions.state(id); st != string(StateCVJobs) {
		t.Fatalf("holat %q, kutilgan ish tajribasi", st)
	}
	u.text("Dasturchi") // to'liq emas — rad etiladi, ro'yxat bo'sh qoladi
	if !strings.Contains(lastText(calls(), id), "⚠️") {
		t.Errorf("noto'g'ri yozuv rad etilmadi: %q", lastText(calls(), id))
	}
	u.text("Frontend dasturchi\nUzum\n2022 – hozir\nTo'lov sahifasini yaratdim")
	if got := lastText(calls(), id); !strings.Contains(got, "Qo'shildi: <b>Frontend dasturchi — Uzum (2022 – hozir)</b> (jami 1 ta)") {
		t.Errorf("tasdiq xabari: %q", got)
	}
	u.text("Stajyor | Najot Ta'lim | 2021-2022")
	u.text(btnListDone)
	if st := sessions.state(id); st != string(StateCVEducation) {
		t.Fatalf("holat %q, kutilgan ta'lim", st)
	}
	u.text("TATU\nDasturiy injiniring, bakalavr\n2018-2022")
	u.text("tayyor")
	u.text("React, TypeScript, Git")
	u.text("O'zbek — ona tili, Ingliz — B2")
	u.text(btnSkip) // kurslar
	u.text(btnAIWrites)
	if st := sessions.state(id); st != string(StateCVPhoto) {
		t.Fatalf("holat %q, kutilgan rasm (Zamonaviy dizaynda rasm o'rni bor)", st)
	}
	u.text("salom") // rasm o'rniga matn
	if !strings.Contains(lastText(calls(), id), "rasm yuboring") {
		t.Errorf("rasm so'ralmadi: %q", lastText(calls(), id))
	}
	u.photo("photo-1")
	if st := sessions.state(id); st != string(StateConfirm) {
		t.Fatalf("rasmdan keyin holat %q", st)
	}

	s, _ := sessions.Get(context.Background(), id)
	r := resumeOf(s)
	if r.Name != "Aliyev Vali" || r.Phone != "+998 90 123 45 67" || r.Email != "" || len(r.Jobs) != 2 ||
		len(r.Education) != 1 || len(r.Skills) != 3 || r.Summary != "" || r.Photo != "photo-1" || !r.Done {
		t.Errorf("rezyume: %+v", r)
	}
	summary := lastText(calls(), id)
	for _, want := range []string{"Rezyume (CV)", "💼 Zamonaviy", "Aliyev Vali", "+998 90 123 45 67", "2 ta", "avtomatik yoziladi", "🖼 <b>Rasm:</b> ✅ bor"} {
		if !strings.Contains(summary, want) {
			t.Errorf("xulosada %q yo'q:\n%s", want, summary)
		}
	}

	// Generatsiya buyurtmasi va admin xabari (aloqa ma'lumotlarisiz).
	o := orderOf(s)
	if o.Resume == nil || o.Resume.Name != "Aliyev Vali" || o.Design != generator.ResumeThemeModern || o.Language != "en" {
		t.Errorf("buyurtma: %+v", o)
	}
	if admin := orderDetails(s, maxRequirementsRunes); strings.Contains(admin, "+998") {
		t.Errorf("admin xabarida telefon bo'lmasligi kerak:\n%s", admin)
	}
	var ord storage.Order
	fillOrder(&ord, s)
	if ord.Topic != "Aliyev Vali — Frontend dasturchi" || ord.StudentName != "Aliyev Vali" || ord.University != "" {
		t.Errorf("buyurtma yozuvi: %+v", ord)
	}

	// Yangi buyurtma boshlanganda anketa saqlanib qoladi.
	resetDraft(s)
	if r := resumeOf(s); !r.Complete() {
		t.Error("resetDraft anketani o'chirmasligi kerak")
	}
}

// TestResumeReuseAndCustomDesign — saqlangan rezyume: «Ha» → dizayn → (rasmsiz
// dizaynda) darhol tasdiqlash; maxsus dizaynda — istaklar, so'ng rasm.
func TestResumeReuseAndCustomDesign(t *testing.T) {
	const id = 32
	saved := cv.Form{Resume: &cv.Resume{Name: "Aliyev Vali", Position: "Buxgalter", Phone: "+998 90 123 45 67", Done: true,
		Jobs: []cv.Job{{Position: "Buxgalter", Company: "Orient", Period: "2020 – hozir"}}}}
	sessions := newMemSessions(storage.Session{UserID: id, ChatID: id, State: string(StateLanguage),
		WorkType: string(ai.WorkResume), Form: saved.Encode()})
	h, calls := formHandler(t, sessions, Builders{})
	u := formUser{t, h, id}

	u.press(h.onLanguage, cbLanguage, "uz")
	if st := sessions.state(id); st != string(StateFormReuse) {
		t.Fatalf("saqlangan anketa bilan holat %q", st)
	}
	if got := lastText(calls(), id); !strings.Contains(got, "Oldingi rezyume ma'lumotlaringiz saqlangan") {
		t.Errorf("taklif xabari: %q", got)
	}
	u.press(h.onFormReuse, cbFormReuse, formReuseYes)
	if st := sessions.state(id); st != string(StateDesign) {
		t.Fatalf("«Ha» dan keyin holat %q", st)
	}
	u.press(h.onDesign, cbDesign, generator.ResumeThemeClassic)
	if st := sessions.state(id); st != string(StateConfirm) {
		t.Fatalf("rasmsiz dizaynda saqlangan ma'lumot bilan darhol tasdiqlash kerak, holat %q", st)
	}

	// Maxsus dizayn: istaklar → rasm (ixtiyoriy) → tasdiqlash.
	s, _ := sessions.Get(context.Background(), id)
	s.State = string(StateDesign)
	_ = sessions.Save(context.Background(), s)
	u.press(h.onDesign, cbDesign, generator.ResumeThemeCustom)
	if st := sessions.state(id); st != string(StateCVWishes) {
		t.Fatalf("maxsus dizayndan keyin holat %q", st)
	}
	u.text("ko'k ranglarda, minimalist")
	if st := sessions.state(id); st != string(StateCVPhoto) {
		t.Fatalf("istaklardan keyin holat %q (rasm ixtiyoriy so'ralishi kerak)", st)
	}
	u.text(btnNoPhoto)
	s, _ = sessions.Get(context.Background(), id)
	if s.State != string(StateConfirm) || s.Requirements != "ko'k ranglarda, minimalist" || s.Design != generator.ResumeThemeCustom {
		t.Fatalf("holat %q, istaklar %q, dizayn %q", s.State, s.Requirements, s.Design)
	}
	if got := lastText(calls(), id); !strings.Contains(got, "✨ Maxsus dizayn") || !strings.Contains(got, "ko&#39;k ranglarda") {
		t.Errorf("xulosa: %q", got)
	}

	// «Yangidan to'ldirish» — rezyume tozalanadi, obyektivka qoladi.
	s.State, s.Form = string(StateFormReuse), cv.Form{Resume: saved.Resume, Objective: &cv.Objective{Name: "X"}}.Encode()
	_ = sessions.Save(context.Background(), s)
	u.press(h.onFormReuse, cbFormReuse, formReuseNo)
	s, _ = sessions.Get(context.Background(), id)
	if s.State != string(StateDesign) || resumeOf(s).Name != "" || objectiveOf(s).Name != "X" {
		t.Errorf("yangidan: holat %q, rezyume %+v, obyektivka %+v", s.State, resumeOf(s), objectiveOf(s))
	}
}

// TestObjectiveFlow — obyektivka: barcha savollar, ko'p qatorli ro'yxatlar
// va rasm → tasdiqlash.
func TestObjectiveFlow(t *testing.T) {
	const id = 33
	sessions := newMemSessions(storage.Session{UserID: id, ChatID: id, State: string(StateLanguage), WorkType: string(ai.WorkObjective)})
	h, calls := formHandler(t, sessions, Builders{})
	u := formUser{t, h, id}

	u.press(h.onLanguage, cbLanguage, "uz")
	if st := sessions.state(id); st != string(StateObjName) {
		t.Fatalf("tildan keyin holat %q", st)
	}
	u.text("Aliyev Vali Karimovich")
	u.text(btnNoJob)
	u.text("31.02.1995") // noto'g'ri sana
	if !strings.Contains(lastText(calls(), id), "⚠️") {
		t.Errorf("noto'g'ri sana qabul qilindi: %q", lastText(calls(), id))
	}
	u.text("15.03.1995")
	u.text("Samarqand viloyati, Urgut tumani")
	u.text("o'zbek")
	u.text(btnNoParty)
	u.text("oliy")
	u.text("2017-y. TDIU\n2019-y. TDIU (magistratura)")
	u.text(btnListDone)
	u.text("iqtisodchi")
	for range 5 { // ilmiy daraja, unvon, tillar, harbiy unvon, mukofotlar
		u.text(btnNone)
	}
	u.text("yo'q") // deputatlik
	if st := sessions.state(id); st != string(StateObjWork) {
		t.Fatalf("holat %q, kutilgan mehnat faoliyati", st)
	}
	u.text(btnListDone) // kamida bitta qator kerak
	if !strings.Contains(lastText(calls(), id), "Kamida 1 ta qator") {
		t.Errorf("bo'sh mehnat faoliyati qabul qilindi: %q", lastText(calls(), id))
	}
	u.text("2013-2017 yy. – TDIU talabasi\nTDIU magistranti") // ikkinchi qator noto'g'ri — hech biri qo'shilmaydi
	s, _ := sessions.Get(context.Background(), id)
	if n := len(objectiveOf(s).Work); n != 0 {
		t.Errorf("xatoli xabardan %d ta qator qo'shilgan", n)
	}
	u.text("2013-2017 yy. – TDIU talabasi\n2017-y. – h.v. – «Orient» MChJ buxgalteri")
	if got := lastText(calls(), id); !strings.Contains(got, "2 ta qator qo'shildi (jami 2 ta)") {
		t.Errorf("tasdiq: %q", got)
	}
	u.text(btnListDone)
	u.text("Otasi; Aliyev Karim; 1965-y., Urgut; o'qituvchi; Urgut t.")
	u.text(btnListDone)
	if st := sessions.state(id); st != string(StateObjPhoto) {
		t.Fatalf("holat %q, kutilgan rasm", st)
	}
	u.photo("photo-3x4")

	s, _ = sessions.Get(context.Background(), id)
	o := objectiveOf(s)
	if s.State != string(StateConfirm) || !o.Complete() || o.Party != "" || o.Degree != "" || o.Deputy != "" ||
		len(o.Graduated) != 2 || o.Graduated[0].Year != "2017" || len(o.Work) != 2 || !o.Work[1].Present ||
		len(o.Relatives) != 1 || o.Photo != "photo-3x4" || o.Specialty != "iqtisodchi" {
		t.Errorf("holat %q, obyektivka: %+v", s.State, o)
	}
	summary := lastText(calls(), id)
	for _, want := range []string{"Obyektivka", "Aliyev Vali Karimovich", "15.03.1995", "2 qator", "1 ta", "🖼 <b>Rasm 3×4:</b> ✅ bor"} {
		if !strings.Contains(summary, want) {
			t.Errorf("xulosada %q yo'q:\n%s", want, summary)
		}
	}

	// Saqlangan obyektivka: keyingi safar «Ha» — darhol tasdiqlash.
	s.State = string(StateLanguage)
	_ = sessions.Save(context.Background(), s)
	u.press(h.onLanguage, cbLanguage, "uz")
	u.press(h.onFormReuse, cbFormReuse, formReuseYes)
	if st := sessions.state(id); st != string(StateConfirm) {
		t.Errorf("saqlangan obyektivka bilan holat %q, kutilgan tasdiqlash", st)
	}
}

func TestContactStep(t *testing.T) {
	const id = 34
	sessions := newMemSessions(storage.Session{UserID: id, ChatID: id, State: string(StateCVPhone), WorkType: string(ai.WorkResume)})
	h, calls := formHandler(t, sessions, Builders{})
	user := &tele.User{ID: id}
	chat := &tele.Chat{ID: id, Type: tele.ChatPrivate}
	msg := &tele.Message{ID: 3, Sender: user, Chat: chat, Contact: &tele.Contact{PhoneNumber: "998901234567", UserID: id}}
	if err := h.onContact(h.bot.NewContext(tele.Update{Message: msg})); err != nil {
		t.Fatal(err)
	}
	s, _ := sessions.Get(context.Background(), id)
	if s.State != string(StateCVEmail) || resumeOf(s).Phone != "+998 90 123 45 67" {
		t.Errorf("kontakt: holat %q, telefon %q", s.State, resumeOf(s).Phone)
	}
	// Telefon qadamida kontakt tugmasi ko'rsatiladi.
	var markup string
	for _, c := range calls() {
		if c.method == "sendMessage" {
			markup = fmt.Sprint(c.params["reply_markup"])
		}
	}
	if !strings.Contains(markup, "request_contact") && !strings.Contains(h.stepMarkup(steps[StateCVPhone], s).ReplyKeyboard[0][0].Text, "Raqamimni") {
		t.Errorf("kontakt tugmasi yo'q")
	}
	if m := h.stepMarkup(steps[StateCVPhone], s); m.ReplyKeyboard == nil || !m.ReplyKeyboard[0][0].Contact {
		t.Errorf("telefon qadamida kontakt so'rash tugmasi bo'lishi kerak: %+v", m.ReplyKeyboard)
	}
}

func TestListStepButtons(t *testing.T) {
	s := &storage.Session{WorkType: string(ai.WorkResume)}
	jobs := steps[StateCVJobs].list
	if got := jobs.buttons(s); len(got) != 1 || got[0] != btnNoExp {
		t.Errorf("bo'sh ro'yxat tugmalari: %q", got)
	}
	if !jobs.isDone(s, btnNoExp) || !jobs.isDone(s, "Tayyor!") {
		t.Error("«Tajribam yo'q» va «Tayyor» ro'yxatni yakunlashi kerak")
	}
	_ = editResume(s, func(r *cv.Resume) error { r.Jobs = []cv.Job{{Position: "A", Company: "B", Period: "C"}}; return nil })
	if got := jobs.buttons(s); len(got) != 2 || got[0] != btnListDone || got[1] != btnListClear {
		t.Errorf("to'ldirilgan ro'yxat tugmalari: %q", got)
	}
	if jobs.isDone(s, btnNoExp) {
		t.Error("yozuv bor bo'lsa «Tajribam yo'q» yakunlamasligi kerak")
	}
	work := steps[StateObjWork].list
	if got := work.buttons(&storage.Session{WorkType: string(ai.WorkObjective)}); len(got) != 0 {
		t.Errorf("majburiy ro'yxatda bo'sh holatda tugma bo'lmasligi kerak: %q", got)
	}
}

// TestFormJobSendsDocxAndPDF — rezyume vazifasi: .docx va PDF nusxa
// yuboriladi, vaqtinchalik fayllar o'chiriladi, sessiya tozalanadi (anketa qoladi).
func TestFormJobSendsDocxAndPDF(t *testing.T) {
	const id = 35
	dir := t.TempDir()
	form := cv.Form{Resume: &cv.Resume{Name: "Aliyev Vali", Position: "Dasturchi", Phone: "+998 90 123 45 67", Done: true}}
	sessions := newMemSessions(storage.Session{UserID: id, ChatID: id, State: string(StateGenerating),
		WorkType: string(ai.WorkResume), Design: generator.ResumeThemeClassic, Language: "uz", Form: form.Encode()})
	got := make(chan any, 1)
	h, calls := formHandler(t, sessions, Builders{Forms: stubForms{dir: dir, got: got}, PDF: stubPDF{}})
	h.opts.JobTimeout = 10e9

	s, _ := sessions.Get(context.Background(), id)
	unlock := h.lock(id)
	h.startJob(s)
	unlock()
	h.wg.Wait()

	r := (<-got).(generator.Resume)
	if r.Name != "Aliyev Vali" || r.Theme != generator.ResumeThemeClassic {
		t.Errorf("generatorga berilgan rezyume: %+v", r)
	}
	var docs []string
	for _, c := range calls() {
		if c.method == "sendDocument" {
			docs = append(docs, fmt.Sprint(c.params["caption"]))
		}
	}
	if len(docs) != 2 || !strings.Contains(docs[1], "PDF") {
		t.Fatalf("docx va PDF yuborilishi kerak edi: %q (xabarlar: %v)", docs, sentTexts(calls()))
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*")); len(left) != 0 {
		t.Errorf("vaqtinchalik fayllar o'chirilmagan: %v", left)
	}
	s, _ = sessions.Get(context.Background(), id)
	if r := resumeOf(s); s.State != string(StateIdle) || !r.Complete() {
		t.Errorf("yakunda holat %q, anketa saqlangan: %v", s.State, r.Complete())
	}
}

// TestFormTextsNoAIMention — anketa matnlarida ham "AI" va "sun'iy intellekt"
// so'zlari yo'q (TestNoAIMention qoidasi).
func TestFormTextsNoAIMention(t *testing.T) {
	resume := &storage.Session{WorkType: string(ai.WorkResume), Design: generator.ResumeThemeCustom, Requirements: "ko'k",
		Form: cv.Form{Resume: &cv.Resume{Name: "A", Position: "B", Phone: "+998", Done: true}}.Encode()}
	obj := &storage.Session{WorkType: string(ai.WorkObjective), Form: cv.Form{Objective: &cv.Objective{Name: "A"}}.Encode()}
	texts := map[string]string{
		"designPrompt":  resumeDesignPrompt(),
		"resumeSummary": formDetailsText(resume, true, true),
		"objSummary":    formDetailsText(obj, true, false),
		"resumeReuse":   formReuseText(resume),
		"objReuse":      formReuseText(obj),
		"langResume":    msgChooseLangResume,
		"langObjective": msgChooseLangObjective,
		"customLabel":   resumeCustomLabel,
	}
	for st, step := range cvSteps {
		texts["step "+string(st)] = step.prompt(config.LimitsConfig{}, resume)
		if step.suggest != nil {
			texts["buttons "+string(st)] = strings.Join(step.suggest(config.LimitsConfig{}, resume), " ")
		}
	}
	for name, txt := range texts {
		for _, w := range strings.FieldsFunc(txt, func(r rune) bool { return !unicode.IsLetter(r) }) {
			if w == "AI" || w == "Ai" {
				t.Errorf("%s matnida \"AI\" bor:\n%s", name, txt)
			}
		}
		if strings.Contains(strings.ToLower(txt), "intellekt") {
			t.Errorf("%s matnida \"sun'iy intellekt\" bor:\n%s", name, txt)
		}
	}
}

// TestObjOptionsCoverAllLanguages — har bir hujjat tili uchun obyektivka
// tugmalari o'sha tilda (o'zbekcha zaxira variantga tushib qolmasligi kerak).
func TestObjOptionsCoverAllLanguages(t *testing.T) {
	for _, l := range lang.All() {
		o, ok := objOptionsByLang[l.Code]
		if !ok {
			t.Errorf("%s: obyektivka variantlari yo'q", l.Code)
			continue
		}
		if len(o.nationalities) == 0 || len(o.education) == 0 || len(o.parties) == 0 || len(o.languages) == 0 {
			t.Errorf("%s: bo'sh variantlar: %+v", l.Code, o)
		}
	}
}
