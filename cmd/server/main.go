package main

import (
	"log"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"

	pdf "example.com/uno/internal/pdf"
)

type Job struct {
	ID       string
	Filename string
	HTML     string
	OutURL   string
}

var (
	jobQueue      = make(chan Job, 128)
	workerBusy    atomic.Bool
	publicBaseURL = "/static/pdfs"
	outputDir     = "./public/pdfs"
)

func main() {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		log.Fatalf("mkdir output: %v", err)
	}

	go worker()

	app := fiber.New(fiber.Config{
		Prefork:      false,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		BodyLimit:    10 * 1024 * 1024,
	})

	app.Use(logger.New())

	app.Static("/static", "./public")

	app.Get("/healthz", func(c *fiber.Ctx) error { return c.SendString("ok") })

	app.Post("/v1/pdf", handlePDF)

	log.Println("listening on :8080")
	if err := app.Listen(":8080"); err != nil {
		log.Fatal(err)
	}
}

type pdfReq struct {
	Filename string `json:"filename"`
	HTML     string `json:"html"`
}
type pdfResp struct {
	Status string `json:"status"`
	Queue  int    `json:"queue"`
	URL    string `json:"url"`
}

func handlePDF(c *fiber.Ctx) error {
	var req pdfReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(pdfResp{Status: "failed", Queue: -1, URL: ""})
	}
	if len(req.HTML) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(pdfResp{Status: "failed", Queue: -1, URL: ""})
	}

	filename := pdf.SanitizeFilename(req.Filename)
	if filename == "document.pdf" {
		filename = "doc-" + time.Now().UTC().Format("20060102-150405") + ".pdf"
	}
	outPath := filepath.Join(outputDir, filename)
	outURL := publicBaseURL + "/" + filename

	log.Printf("target file path: %s", outPath)

	if !workerBusy.Load() && len(jobQueue) == 0 {
		log.Printf("[sync] start render filename=%s", filename)
		res, err := pdf.RenderHTML(req.HTML, pdf.Options{
			PageSize:  "A4",
			DPI:       96,
			MarginMM:  12,
			OutputDir: outputDir,
			Filename:  filename,
			Timeout:   60 * time.Second,
		})
		if err != nil {
			log.Printf("[sync] render error filename=%s err=%v", filename, err)
			return c.Status(fiber.StatusInternalServerError).JSON(pdfResp{Status: "failed", Queue: -1, URL: ""})
		}
		log.Printf("[sync] done filename=%s size=%dB dur=%s path=%s", filename, res.BytesWritten, res.Duration, res.OutputPath)
		return c.JSON(pdfResp{Status: "success", Queue: 0, URL: outURL})
	}

	pos := len(jobQueue) + 1
	job := Job{
		ID:       pdf.HashHTML(req.HTML + "|" + filename + "|" + time.Now().String()),
		Filename: filename,
		HTML:     req.HTML,
		OutURL:   outURL,
	}

	select {
	case jobQueue <- job:
		log.Printf("[queue] enqueued id=%s filename=%s pos=%d", job.ID, filename, pos)
		return c.Status(fiber.StatusAccepted).JSON(pdfResp{Status: "queue", Queue: pos, URL: outURL})
	default:
		log.Printf("[queue] full reject filename=%s", filename)
		return c.Status(fiber.StatusServiceUnavailable).JSON(pdfResp{Status: "failed", Queue: -1, URL: ""})
	}
}

func worker() {
	for job := range jobQueue {
		workerBusy.Store(true)
		start := time.Now()
		log.Printf("[worker] start id=%s filename=%s", job.ID, job.Filename)

		res, err := pdf.RenderHTML(job.HTML, pdf.Options{
			PageSize:  "A4",
			DPI:       96,
			MarginMM:  12,
			OutputDir: outputDir,
			Filename:  job.Filename,
			Timeout:   60 * time.Second,
		})
		if err != nil {
			log.Printf("[worker] ERROR id=%s filename=%s err=%v", job.ID, job.Filename, err)
			workerBusy.Store(false)
			continue
		}
		elapsed := time.Since(start)
		log.Printf("[worker] done  id=%s filename=%s size=%dB dur=%s (wkhtml:%s) url=%s",
			job.ID, job.Filename, res.BytesWritten, elapsed, res.Duration, job.OutURL)

		workerBusy.Store(false)
	}
}
