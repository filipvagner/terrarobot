// Package web renders the human-facing status website. It reads from the
// same Store the API uses but never mutates it — this is a read-only view.
package web

import (
	"embed"
	"html/template"
	"net/http"

	"terrarobot/internal/robot"
)

//go:embed templates/*.html.tmpl
var templateFS embed.FS

var indexTmpl = template.Must(template.ParseFS(templateFS, "templates/index.html.tmpl"))

// Handlers holds the dependencies the website needs — just read access
// to the robot store.
type Handlers struct {
	store *robot.Store
}

func NewHandlers(store *robot.Store) *Handlers {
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
	robots := h.store.ListRobots()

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
