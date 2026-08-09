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

// ErrorResponse is the JSON body returned for every non-2xx response.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ---- JSON helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// ---- robot handlers ----

// createRobot godoc
// @Summary Create a robot
// @Description Create a new robot with just a name. Parts (head, body, hands, legs) are attached separately via the parts endpoints.
// @Tags robots
// @Accept json
// @Produce json
// @Param request body createRobotRequest true "Robot name"
// @Success 201 {object} Robot
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /robots [post]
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

// listRobots godoc
// @Summary List all robots
// @Description Returns every robot currently in the store, ordered by creation time.
// @Tags robots
// @Produce json
// @Success 200 {array} Robot
// @Failure 500 {object} ErrorResponse
// @Router /robots [get]
func (h *Handlers) listRobots(w http.ResponseWriter, r *http.Request) {
	robots, err := h.store.ListRobots(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, robots)
}

// getRobot godoc
// @Summary Get a robot
// @Description Get one robot by ID, including all of its attached parts.
// @Tags robots
// @Produce json
// @Param id path string true "Robot ID"
// @Success 200 {object} Robot
// @Failure 404 {object} ErrorResponse
// @Router /robots/{id} [get]
func (h *Handlers) getRobot(w http.ResponseWriter, r *http.Request) {
	robo, err := h.store.GetRobot(r.Context(), r.PathValue("id"))
	if err != nil {
		writeNotFoundOr500(w, err, "robot")
		return
	}
	writeJSON(w, http.StatusOK, robo)
}

// deleteRobot godoc
// @Summary Delete a robot
// @Description Delete a robot and all of its attached parts.
// @Tags robots
// @Param id path string true "Robot ID"
// @Success 204 "no body"
// @Failure 404 {object} ErrorResponse
// @Router /robots/{id} [delete]
func (h *Handlers) deleteRobot(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteRobot(r.Context(), r.PathValue("id")); err != nil {
		writeNotFoundOr500(w, err, "robot")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// getRobotStatus godoc
// @Summary Get a robot's text status
// @Description Human-readable one-line status summary (also what the status website displays).
// @Tags robots
// @Produce plain
// @Param id path string true "Robot ID"
// @Success 200 {string} string "status line"
// @Failure 404 {object} ErrorResponse
// @Router /robots/{id}/status [get]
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

// addPart godoc
// @Summary Attach a part to a robot
// @Description Attach a hardware part. Valid types: head, body, left_hand, right_hand, left_leg, right_leg.
// @Tags parts
// @Accept json
// @Produce json
// @Param id path string true "Robot ID"
// @Param request body addPartRequest true "Part type and name"
// @Success 201 {object} Part
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /robots/{id}/parts [post]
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

// listParts godoc
// @Summary List a robot's parts
// @Description Returns every part currently attached to the given robot.
// @Tags parts
// @Produce json
// @Param id path string true "Robot ID"
// @Success 200 {array} Part
// @Failure 404 {object} ErrorResponse
// @Router /robots/{id}/parts [get]
func (h *Handlers) listParts(w http.ResponseWriter, r *http.Request) {
	robo, err := h.store.GetRobot(r.Context(), r.PathValue("id"))
	if err != nil {
		writeNotFoundOr500(w, err, "robot")
		return
	}
	writeJSON(w, http.StatusOK, robo.Parts)
}

// updatePart godoc
// @Summary Update a part's status
// @Description Mark a part as "ok" or "damaged".
// @Tags parts
// @Accept json
// @Produce json
// @Param id path string true "Robot ID"
// @Param partID path string true "Part ID"
// @Param request body updatePartRequest true "New status"
// @Success 200 {object} Part
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /robots/{id}/parts/{partID} [patch]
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

// deletePart godoc
// @Summary Remove a part
// @Description Detach and delete a part from a robot.
// @Tags parts
// @Param id path string true "Robot ID"
// @Param partID path string true "Part ID"
// @Success 204 "no body"
// @Failure 404 {object} ErrorResponse
// @Router /robots/{id}/parts/{partID} [delete]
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
