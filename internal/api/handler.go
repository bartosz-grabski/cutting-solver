package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/bgrabski/cutting-solver/internal/jobs"
	"github.com/bgrabski/cutting-solver/internal/model"
	"github.com/bgrabski/cutting-solver/internal/solver"
)

// Handler holds dependencies for API handlers.
type Handler struct {
	store   *jobs.Store
	worker  *jobs.Worker
	logger  *zap.Logger
	version string
}

// NewHandler creates a new Handler.
func NewHandler(store *jobs.Store, worker *jobs.Worker, logger *zap.Logger, version string) *Handler {
	return &Handler{store: store, worker: worker, logger: logger, version: version}
}

// Router builds the chi router with all routes registered.
func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(RequestID)
	r.Use(CORS)
	r.Use(Logger(h.logger))
	r.Use(Recovery(h.logger))

	r.Get("/v1/health", h.Health)
	r.Post("/v1/solve", h.Solve)
	r.Post("/v1/jobs", h.CreateJob)
	r.Get("/v1/jobs/{job_id}", h.GetJob)
	r.Delete("/v1/jobs/{job_id}", h.CancelJob)
	r.Get("/openapi.yaml", ServeOpenAPI)

	return r
}

// Health returns {"status":"ok","version":"..."}.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"version": h.version,
	})
}

// Solve handles POST /v1/solve — synchronous solve.
func (h *Handler) Solve(w http.ResponseWriter, r *http.Request) {
	var req model.SolveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	result, err := solver.Solve(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// CreateJob handles POST /v1/jobs — async job creation.
func (h *Handler) CreateJob(w http.ResponseWriter, r *http.Request) {
	var req model.SolveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	id := uuid.New().String()
	h.store.Create(id, &req)
	h.worker.Enqueue(id)
	writeJSON(w, http.StatusAccepted, map[string]string{
		"job_id": id,
		"status": string(jobs.StatusPending),
	})
}

// GetJob handles GET /v1/jobs/{job_id}.
func (h *Handler) GetJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "job_id")
	j := h.store.Get(id)
	if j == nil {
		writeError(w, http.StatusNotFound, "job not found")
		return
	}
	writeJSON(w, http.StatusOK, j)
}

// CancelJob handles DELETE /v1/jobs/{job_id}.
func (h *Handler) CancelJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "job_id")
	ok := h.store.Cancel(id)
	if !ok {
		writeError(w, http.StatusNotFound, "job not found or already terminal")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
