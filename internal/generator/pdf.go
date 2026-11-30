package generator

// pdf.go — .docx faylni LibreOffice (soffice) yordamida PDF ga aylantirish.
// Ixtiyoriy: soffice o'rnatilmagan bo'lsa (masalan, minimal Docker image),
// konvertor yaratilmaydi va foydalanuvchiga faqat .docx yuboriladi.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"go.uber.org/zap"

	"telegram-presentation-bot/internal/textutil"
)

// PDFConverter — .docx → .pdf konvertori. Har bir aylantirish alohida
// LibreOffice profili bilan ishlaydi (bir vaqtdagi jarayonlar bir-biriga
// xalaqit bermaydi); bir vaqtdagi jarayonlar soni cheklangan.
type PDFConverter struct {
	bin     string
	timeout time.Duration
	sem     chan struct{}
	log     *zap.Logger
}

// NewPDFConverter konvertorni yaratadi. bin — soffice buyrug'i (PATH dagi nomi
// yoki to'liq yo'li); topilmasa xato qaytariladi.
func NewPDFConverter(bin string, timeout time.Duration, parallel int, log *zap.Logger) (*PDFConverter, error) {
	path, err := exec.LookPath(bin)
	if err != nil {
		return nil, fmt.Errorf("generator: %q topilmadi: %w", bin, err)
	}
	if timeout <= 0 {
		timeout = time.Minute
	}
	log.Info("pdf converter ready", zap.String("bin", path), zap.Duration("timeout", timeout))
	return &PDFConverter{bin: path, timeout: timeout, sem: make(chan struct{}, max(1, parallel)), log: log.Named("pdf")}, nil
}

// Convert docx faylning PDF nusxasini uning yonida (xuddi shu nom, .pdf
// kengaytmasi bilan) yaratadi va yo'lini qaytaradi. O'chirish — chaqiruvchining
// vazifasi.
func (c *PDFConverter) Convert(ctx context.Context, docx string) (string, error) {
	select {
	case c.sem <- struct{}{}:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	defer func() { <-c.sem }()

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	started := time.Now()
	dir, err := os.MkdirTemp(filepath.Dir(docx), "pdf-*")
	if err != nil {
		return "", fmt.Errorf("pdf: vaqtinchalik papka: %w", err)
	}
	defer os.RemoveAll(dir)

	profile := "file://" + filepath.ToSlash(filepath.Join(dir, "profile"))
	cmd := exec.CommandContext(ctx, c.bin, "-env:UserInstallation="+profile,
		"--headless", "--norestore", "--nologo", "--convert-to", "pdf", "--outdir", dir, docx)
	// LibreOffice HOME ga ham yozadi — konteynerda u yozib bo'lmaydigan bo'lishi mumkin.
	cmd.Env = append(os.Environ(), "HOME="+dir)
	killGroup(cmd)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return "", fmt.Errorf("pdf: vaqt tugadi: %w", ctx.Err())
	}
	if err != nil {
		return "", fmt.Errorf("pdf: soffice xatosi: %w (%s)", err, textutil.Truncate(strings.TrimSpace(string(out)), 300))
	}
	base := strings.TrimSuffix(filepath.Base(docx), filepath.Ext(docx))
	src := filepath.Join(dir, base+".pdf")
	if st, err := os.Stat(src); err != nil || st.Size() == 0 {
		return "", errors.New("pdf: fayl yaratilmadi")
	}
	dst := strings.TrimSuffix(docx, filepath.Ext(docx)) + ".pdf"
	if err := os.Rename(src, dst); err != nil {
		return "", fmt.Errorf("pdf: %w", err)
	}
	c.log.Info("pdf converted", zap.String("file", dst), zap.Duration("took", time.Since(started)))
	return dst, nil
}
