// Package web renders the human-facing status website. It shares the same
// Store the JSON API uses. Most of it is read-only display, plus one plain
// HTML form for creating a robot — kept on its own route (POST /ui/robots)
// so it never collides with the JSON API's POST /robots.
package web

import (
	"embed"
	"errors"
	"html/template"
	"net/http"
	"strings"

	"terrarobot/internal/robot"
)

//go:embed templates/*.html.tmpl
var templateFS embed.FS

var indexTmpl = template.Must(template.ParseFS(templateFS, "templates/index.html.tmpl"))
var showTmpl = template.Must(template.ParseFS(templateFS, "templates/show.html.tmpl"))

// Handlers holds the dependencies the website needs — just read access
// to the robot store.
type Handlers struct {
	store robot.Repository
}

func NewHandlers(store robot.Repository) *Handlers {
	return &Handlers{store: store}
}

type indexPageData struct {
	Robots []robotRow
}

type robotRow struct {
	ID        string
	Name      string
	CreatedAt string
	Status    string
	PartCount int
}

// Index renders the main page: a table of every robot currently in the store.
func (h *Handlers) Index(w http.ResponseWriter, r *http.Request) {
	robots, err := h.store.ListRobots(r.Context())
	if err != nil {
		http.Error(w, "internal error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rows := make([]robotRow, 0, len(robots))
	for _, robo := range robots {
		rows = append(rows, robotRow{
			ID:        robo.ID,
			Name:      robo.Name,
			CreatedAt: robo.CreatedAt.Format("2006-01-02 15:04:05"),
			Status:    robo.StatusSummary(),
			PartCount: len(robo.Parts),
		})
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := indexTmpl.Execute(w, indexPageData{Robots: rows}); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
	}
}

// CreateRobot handles the plain HTML form submission from the index page.
// It writes straight to the store (no round-trip through the JSON API) and
// redirects back to "/" so the new robot shows up in the list immediately.
func (h *Handlers) CreateRobot(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	if _, err := h.store.CreateRobot(r.Context(), name); err != nil {
		http.Error(w, "internal error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Seed handles the "Seed Database" button on the index page: populates the
// store with 10 sample robots (see robot.Seed) and redirects back to "/".
func (h *Handlers) Seed(w http.ResponseWriter, r *http.Request) {
	if err := robot.Seed(r.Context(), h.store); err != nil {
		http.Error(w, "internal error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Clear handles the "Clear Database" button on the index page: deletes
// every robot (see robot.Clear) and redirects back to "/".
func (h *Handlers) Clear(w http.ResponseWriter, r *http.Request) {
	if err := robot.Clear(r.Context(), h.store); err != nil {
		http.Error(w, "internal error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

type showPageData struct {
	ID        string
	Name      string
	CreatedAt string
	Status    string
	Parts     []partRow
}

type partRow struct {
	ID     string
	Type   string
	Name   string
	Status string
}

// Show renders the detail page for a single robot: its info plus every
// part currently attached to it.
func (h *Handlers) Show(w http.ResponseWriter, r *http.Request) {
	robo, err := h.store.GetRobot(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, robot.ErrNotFound) {
			http.Error(w, "robot not found", http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	parts := make([]partRow, 0, len(robo.Parts))
	for _, p := range robo.Parts {
		parts = append(parts, partRow{
			ID:     p.ID,
			Type:   string(p.Type),
			Name:   p.Name,
			Status: string(p.Status),
		})
	}

	data := showPageData{
		ID:        robo.ID,
		Name:      robo.Name,
		CreatedAt: robo.CreatedAt.Format("2006-01-02 15:04:05"),
		Status:    robo.StatusSummary(),
		Parts:     parts,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := showTmpl.Execute(w, data); err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
	}
}
