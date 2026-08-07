package robot

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// Handlers holds the dependencies HTTP handlers need — just the store, for now.
type Handlers struct {
	store Repository
}

func NewHandlers(store Repository) *Handlers {
	return &Handlers{store: store}
}

// Routes registers all robot/part routes on a fresh mux using Go 1.22's
// method+pattern matching, so no third-party router is needed.
func (h *Handlers) Routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /robots", h.createRobot)
	mux.HandleFunc("GET /robots", h.listRobots)
	mux.HandleFunc("GET /robots/{id}", h.getRobot)
	mux.HandleFunc("DELETE /robots/{id}", h.deleteRobot)
	mux.HandleFunc("GET /robots/{id}/status", h.getRobotStatus)

	mux.HandleFunc("POST /robots/{id}/parts", h.addPart)
	mux.HandleFunc("GET /robots/{id}/parts", h.listParts)
	mux.HandleFunc("PATCH /robots/{id}/parts/{partID}", h.updatePart)
	mux.HandleFunc("DELETE /robots/{id}/parts/{partID}", h.deletePart)

	return mux
}

// ---- request/response payloads ----

type createRobotRequest struct {
	Name string `json:"name"`
}

type addPartRequest struct {
	Type PartType `json:"type"`
	Name string   `json:"name"`
}

type updatePartRequest struct {
	Status PartStatus `json:"status"`
}

// ---- JSON helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// ---- robot handlers ----

func (h *Handlers) createRobot(w http.ResponseWriter, r *http.Request) {
	var req createRobotRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	robo, err := h.store.CreateRobot(r.Context(), req.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, robo)
}

func (h *Handlers) listRobots(w http.ResponseWriter, r *http.Request) {
	robots, err := h.store.ListRobots(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, robots)
}

func (h *Handlers) getRobot(w http.ResponseWriter, r *http.Request) {
	robo, err := h.store.GetRobot(r.Context(), r.PathValue("id"))
	if err != nil {
		writeNotFoundOr500(w, err, "robot")
		return
	}
	writeJSON(w, http.StatusOK, robo)
}

func (h *Handlers) deleteRobot(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteRobot(r.Context(), r.PathValue("id")); err != nil {
		writeNotFoundOr500(w, err, "robot")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) getRobotStatus(w http.ResponseWriter, r *http.Request) {
	robo, err := h.store.GetRobot(r.Context(), r.PathValue("id"))
	if err != nil {
		writeNotFoundOr500(w, err, "robot")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(robo.StatusSummary() + "\n"))
}

// ---- part handlers ----

func (h *Handlers) addPart(w http.ResponseWriter, r *http.Request) {
	var req addPartRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if !req.Type.Valid() {
		writeError(w, http.StatusBadRequest, "type must be one of: head, body, left_hand, right_hand, left_leg, right_leg")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	part, err := h.store.AddPart(r.Context(), r.PathValue("id"), req.Type, req.Name)
	if err != nil {
		writeNotFoundOr500(w, err, "robot")
		return
	}
	writeJSON(w, http.StatusCreated, part)
}

func (h *Handlers) listParts(w http.ResponseWriter, r *http.Request) {
	robo, err := h.store.GetRobot(r.Context(), r.PathValue("id"))
	if err != nil {
		writeNotFoundOr500(w, err, "robot")
		return
	}
	writeJSON(w, http.StatusOK, robo.Parts)
}

func (h *Handlers) updatePart(w http.ResponseWriter, r *http.Request) {
	var req updatePartRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if !req.Status.Valid() {
		writeError(w, http.StatusBadRequest, "status must be one of: ok, damaged")
		return
	}

	part, err := h.store.UpdatePartStatus(r.Context(), r.PathValue("id"), r.PathValue("partID"), req.Status)
	if err != nil {
		writeNotFoundOr500(w, err, "part")
		return
	}
	writeJSON(w, http.StatusOK, part)
}

func (h *Handlers) deletePart(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeletePart(r.Context(), r.PathValue("id"), r.PathValue("partID")); err != nil {
		writeNotFoundOr500(w, err, "part")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeNotFoundOr500(w http.ResponseWriter, err error, what string) {
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, what+" not found")
		return
	}
	writeError(w, http.StatusInternalServerError, "internal error")
}
