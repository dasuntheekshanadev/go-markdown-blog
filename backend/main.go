package main

import (
	"bytes"
	"html/template"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

func main() {
	// Initialize Fiber app
	app := fiber.New()

	// Load HTML template
	tmpl := template.Must(template.ParseFiles("template.html"))

	// Create markdown parser (GitHub flavored)
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
	)

	// Website route
	app.Get("/", func(c *fiber.Ctx) error {
		// Read markdown file
		source, err := os.ReadFile("sample.md")
		if err != nil {
			return c.Status(500).SendString("Markdown file not found")
		}

		// Convert markdown → HTML
		var buf bytes.Buffer
		if err := md.Convert(source, &buf); err != nil {
			return c.Status(500).SendString("Markdown conversion failed")
		}

		// Inject HTML into template
		data := struct {
			Content template.HTML
		}{
			Content: template.HTML(buf.String()),
		}

		// Render template into buffer
		var htmlBuf bytes.Buffer
		if err := tmpl.Execute(&htmlBuf, data); err != nil {
			return c.Status(500).SendString("Template rendering failed")
		}

		c.Set("Content-Type", "text/html")
		return c.Send(htmlBuf.Bytes())
	})

	// API route (raw HTML)
	app.Get("/api/post", func(c *fiber.Ctx) error {
		source, err := os.ReadFile("sample.md")
		if err != nil {
			return c.Status(500).SendString("Markdown file not found")
		}

		var buf bytes.Buffer
		if err := md.Convert(source, &buf); err != nil {
			return c.Status(500).SendString("Markdown conversion failed")
		}

		c.Set("Content-Type", "text/html")
		return c.Send(buf.Bytes())
	})

	log.Println("🚀 Server running at http://localhost:8080")
	log.Fatal(app.Listen(":8080"))
}
