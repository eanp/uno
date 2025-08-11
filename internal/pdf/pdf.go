package pdf

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	wk "github.com/SebastiaanKlippert/go-wkhtmltopdf"
)

var reUnsafe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func SanitizeFilename(in string) string {
	in = strings.TrimSpace(in)
	if in == "" {
		in = "document.pdf"
	}
	if !strings.HasSuffix(strings.ToLower(in), ".pdf") {
		in += ".pdf"
	}
	base := filepath.Base(in)
	base = reUnsafe.ReplaceAllString(base, "_")
	return base
}

func HashHTML(html string) string {
	h := sha256.Sum256([]byte(html))
	return hex.EncodeToString(h[:])
}

type RenderResult struct {
	BytesWritten int64
	Duration     time.Duration
	OutputPath   string
}

type Options struct {
	PageSize  string
	DPI       uint
	MarginMM  uint
	OutputDir string
	Filename  string
	Timeout   time.Duration
}

func RenderHTML(html string, opt Options) (*RenderResult, error) {
	if strings.TrimSpace(html) == "" {
		return nil, errors.New("empty html")
	}
	if opt.OutputDir == "" {
		opt.OutputDir = "./public/pdfs"
	}
	if opt.PageSize == "" {
		opt.PageSize = "A4"
	}
	if opt.DPI == 0 {
		opt.DPI = 96
	}
	if err := os.MkdirAll(opt.OutputDir, 0o755); err != nil {
		return nil, err
	}
	filename := opt.Filename
	if filename == "" {
		filename = "doc-" + time.Now().UTC().Format("20060102-150405") + ".pdf"
	}
	filename = SanitizeFilename(filename)
	outPath := filepath.Join(opt.OutputDir, filename)

	g, err := wk.NewPDFGenerator()
	if err != nil {
		return nil, err
	}
	g.Dpi.Set(opt.DPI)
	g.PageSize.Set(opt.PageSize)
	g.Grayscale.Set(false)
	page := wk.NewPageReader(bytes.NewReader([]byte(html)))
	page.EnableLocalFileAccess.Set(true)
	g.AddPage(page)

	start := time.Now()
	if err := g.Create(); err != nil {
		return nil, err
	}
	if err := g.WriteFile(outPath); err != nil {
		return nil, err
	}
	st, _ := os.Stat(outPath)
	dur := time.Since(start)

	return &RenderResult{
		BytesWritten: func() int64 {
			if st != nil {
				return st.Size()
			}
			return int64(len(g.Bytes()))
		}(),
		Duration:   dur,
		OutputPath: outPath,
	}, nil
}
