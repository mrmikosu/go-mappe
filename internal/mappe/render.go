package mappe

import (
	"html"
	"log"
	"strings"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func esc(s string) string { return html.EscapeString(s) }

// Render builds the public Mappe HTML using the embedded Next.js template renderers
// (classic, modern, dark, folio, stage, nord, mono).
func Render(snap models.MappeSnapshot, token, baseURL string) string {
	preview := token == "preview" || strings.HasPrefix(token, "preview")
	html, err := RenderWithOptions(snap, token, baseURL, preview)
	if err != nil {
		log.Printf("mappe.Render: %v", err)
		return fallbackHTML(err)
	}
	return html
}

func injectPreviewPhoto(html string) string {
	const needle = `src="data:image/svg+xml,`
	idx := strings.Index(html, needle)
	if idx < 0 {
		return html
	}
	end := strings.Index(html[idx+len(needle):], `"`)
	if end < 0 {
		return html
	}
	end += idx + len(needle)
	return html[:idx] + `src="/app/media/photo"` + html[end:]
}

func injectPreviewVideo(html string) string {
	const needle = `data-preview-video src=""`
	return strings.ReplaceAll(html, needle, `src="/app/media/video"`)
}

func fallbackHTML(err error) string {
	return `<!DOCTYPE html><html lang="de"><head><meta charset="utf-8"/><title>Mappe</title></head><body>
<p>Mappe konnte nicht gerendert werden. Node.js wird für die Original-Templates benötigt.</p>
<pre>` + esc(err.Error()) + `</pre></body></html>`
}
