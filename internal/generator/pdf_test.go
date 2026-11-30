package generator

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
)

// TestPDFConverter — LibreOffice o'rnatilgan bo'lsa, rezyume PDF ga aylanadi
// (sekin: -short bilan o'tkazib yuboriladi).
func TestPDFConverter(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: LibreOffice ishga tushirilmaydi")
	}
	if _, err := exec.LookPath("soffice"); err != nil {
		t.Skip("soffice o'rnatilmagan")
	}
	g := newTestDOCX(t)
	docx, err := g.BuildResume(context.Background(), SampleResume(ResumeThemeModern, nil))
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewPDFConverter("soffice", 2*time.Minute, 1, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := c.Convert(context.Background(), docx)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(pdf)
	if err != nil || !strings.HasPrefix(string(data), "%PDF") {
		t.Fatalf("PDF emas: %v", err)
	}
	if !strings.HasSuffix(pdf, ".pdf") || strings.TrimSuffix(pdf, ".pdf") != strings.TrimSuffix(docx, ".docx") {
		t.Errorf("PDF yo'li: %s (docx: %s)", pdf, docx)
	}
}

func TestPDFConverterMissingBinary(t *testing.T) {
	if _, err := NewPDFConverter("soffice-yoq-buyruq", time.Second, 1, zap.NewNop()); err == nil {
		t.Error("mavjud bo'lmagan buyruq rad etilishi kerak")
	}
}
