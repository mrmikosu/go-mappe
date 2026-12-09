package mappe

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

// nextCareer mirrors the Next.js MappeSnapshot career shape.
type nextCareer struct {
	Kind            string `json:"kind,omitempty"`
	Employer        string `json:"employer"`
	Position        string `json:"position"`
	Location        string `json:"location,omitempty"`
	Description     string `json:"description,omitempty"`
	StartDate       string `json:"startDate,omitempty"`
	EndDate         string `json:"endDate,omitempty"`
	IsCurrent       bool   `json:"isCurrent,omitempty"`
	Featured        bool   `json:"featured,omitempty"`
	IsHighestDegree bool   `json:"isHighestDegree,omitempty"`
}

type nextDoc struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Href      string `json:"href"`
	SizeBytes *int64 `json:"sizeBytes,omitempty"`
}

type nextRef struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Role     *string `json:"role,omitempty"`
	URL      *string `json:"url,omitempty"`
	HasLogo  bool    `json:"hasLogo,omitempty"`
	LogoHref *string `json:"logoHref,omitempty"`
}

type nextSection struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
}

// nextSnapshot is the exact JSON shape expected by src/lib/mappe.ts.
type nextSnapshot struct {
	FirstName   string        `json:"firstName"`
	LastName    string        `json:"lastName"`
	Headline    *string       `json:"headline,omitempty"`
	ClaimQuote  *string       `json:"claimQuote,omitempty"`
	Skills      []string      `json:"skills,omitempty"`
	Email       string        `json:"email"`
	Phone       *string       `json:"phone,omitempty"`
	City        *string       `json:"city,omitempty"`
	Street      *string       `json:"street,omitempty"`
	PostalCode  *string       `json:"postalCode,omitempty"`
	Country     *string       `json:"country,omitempty"`
	ShortBio    *string       `json:"shortBio,omitempty"`
	LinkedinURL *string       `json:"linkedinUrl,omitempty"`
	WebsiteURL  *string       `json:"websiteUrl,omitempty"`
	Careers     []nextCareer  `json:"careers"`
	References  []nextRef     `json:"references,omitempty"`
	HasPhoto    bool          `json:"hasPhoto"`
	HasVideo    bool          `json:"hasVideo"`
	VideoCRT    *bool         `json:"videoCrt,omitempty"`
	Template    string        `json:"template"`
	Sections    []nextSection `json:"sections"`
	Documents   []nextDoc     `json:"documents"`
}

func ptrOrNil(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	v := s
	return &v
}

// ToNextSnapshot converts the Go publication snapshot into the exact JSON shape
// consumed by the embedded JavaScript renderer.
func ToNextSnapshot(snap models.MappeSnapshot, token string, preview bool) nextSnapshot {
	tmpl := snap.Template
	if tmpl == "" {
		tmpl = "classic"
	}
	secs := snap.Sections
	if len(secs) == 0 {
		secs = ParseSections(models.DefaultSectionsJSON)
	}
	outSecs := make([]nextSection, 0, len(secs))
	for _, s := range secs {
		outSecs = append(outSecs, nextSection{ID: s.ID, Enabled: s.Enabled})
	}

	careers := make([]nextCareer, 0, len(snap.Careers))
	for _, c := range snap.Careers {
		kind := c.Kind
		if kind == "" {
			kind = "job"
		}
		isCurrent := strings.TrimSpace(c.EndDate) == "" || strings.EqualFold(c.EndDate, "heute") || strings.EqualFold(c.EndDate, "current")
		careers = append(careers, nextCareer{
			Kind:            kind,
			Employer:        c.Org,
			Position:        c.Title,
			Description:     c.Description,
			StartDate:       c.StartDate,
			EndDate:         c.EndDate,
			IsCurrent:       isCurrent,
			Featured:        c.Featured,
			IsHighestDegree: c.IsHighestDegree,
		})
	}

	docs := make([]nextDoc, 0, len(snap.Documents))
	for _, d := range snap.Documents {
		href := "#"
		if !preview && token != "" {
			href = fmt.Sprintf("/m/%s/doc/%d", token, d.ID)
		}
		docs = append(docs, nextDoc{
			ID:    strconv.FormatInt(d.ID, 10),
			Title: d.Title,
			Href:  href,
		})
	}

	refs := make([]nextRef, 0, len(snap.References))
	for _, r := range snap.References {
		var role, url, logo *string
		if strings.TrimSpace(r.Role) != "" {
			role = ptrOrNil(r.Role)
		}
		if strings.TrimSpace(r.URL) != "" {
			url = ptrOrNil(r.URL)
		}
		if r.HasLogo && !preview && token != "" {
			h := fmt.Sprintf("/m/%s/ref/%d", token, r.ID)
			logo = &h
		}
		refs = append(refs, nextRef{
			ID:       strconv.FormatInt(r.ID, 10),
			Name:     r.Name,
			Role:     role,
			URL:      url,
			HasLogo:  r.HasLogo,
			LogoHref: logo,
		})
	}

	videoCRT := snap.VideoCRT
	ns := nextSnapshot{
		FirstName:   snap.FirstName,
		LastName:    snap.LastName,
		Headline:    ptrOrNil(snap.Headline),
		ClaimQuote:  ptrOrNil(snap.ClaimQuote),
		Skills:      snap.Skills,
		Email:       snap.Email,
		Phone:       ptrOrNil(snap.Phone),
		City:        ptrOrNil(snap.City),
		Street:      ptrOrNil(snap.Street),
		PostalCode:  ptrOrNil(snap.PostalCode),
		Country:     ptrOrNil(snap.Country),
		ShortBio:    ptrOrNil(snap.ShortBio),
		LinkedinURL: ptrOrNil(snap.LinkedInURL),
		WebsiteURL:  ptrOrNil(snap.WebsiteURL),
		Careers:     careers,
		References:  refs,
		HasPhoto:    snap.HasPhoto,
		HasVideo:    snap.HasVideo,
		VideoCRT:    &videoCRT,
		Template:    tmpl,
		Sections:    outSecs,
		Documents:   docs,
	}
	return ns
}

var (
	jsOnce   sync.Once
	jsDir    string
	jsErr    error
	nodePath string
)

func ensureRenderJS() (dir string, err error) {
	jsOnce.Do(func() {
		nodePath, err = exec.LookPath("node")
		if err != nil {
			jsErr = fmt.Errorf("node required to render Mappe templates: %w", err)
			return
		}
		dir, err = os.MkdirTemp("", "go-mappe-render-js-")
		if err != nil {
			jsErr = err
			return
		}
		entries := []string{"mappe.bundle.mjs", "render-cli.mjs"}
		for _, name := range entries {
			data, readErr := jsFS.ReadFile("js/" + name)
			if readErr != nil {
				jsErr = readErr
				return
			}
			target := filepath.Join(dir, name)
			// Always refresh so rebuilds pick up new bundle.
			if writeErr := os.WriteFile(target, data, 0o644); writeErr != nil {
				jsErr = writeErr
				return
			}
		}
		jsDir = dir
	})
	return jsDir, jsErr
}

// RenderWithOptions renders via the embedded JavaScript bundle. Rendering is
// bounded by a timeout because it runs an external Node.js process.
func RenderWithOptions(snap models.MappeSnapshot, token, baseURL string, preview bool) (string, error) {
	dir, err := ensureRenderJS()
	if err != nil {
		return "", err
	}
	payload := map[string]any{
		"snapshot": ToNextSnapshot(snap, token, preview),
		"token":    token,
		"appUrl":   strings.TrimRight(baseURL, "/"),
		"preview":  preview,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, nodePath, filepath.Join(dir, "render-cli.mjs"))
	cmd.Stdin = bytes.NewReader(body)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("mappe render: %s", msg)
	}
	html := stdout.String()
	if preview && snap.HasPhoto {
		html = injectPreviewPhoto(html)
	}
	if preview && snap.HasVideo {
		html = injectPreviewVideo(html)
	}
	return html, nil
}

// CheckRenderer verifies that Node.js and the embedded renderer assets are
// available without rendering a user document.
func CheckRenderer() error {
	_, err := ensureRenderJS()
	return err
}
