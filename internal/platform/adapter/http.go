package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	catapp "github.com/enterprise-labs/fits-transient-pipeline/internal/catalog/application"
	catd "github.com/enterprise-labs/fits-transient-pipeline/internal/catalog/domain"
	jobapp "github.com/enterprise-labs/fits-transient-pipeline/internal/job/application"
	pipe "github.com/enterprise-labs/fits-transient-pipeline/internal/pipeline/application"
	pd "github.com/enterprise-labs/fits-transient-pipeline/internal/platform/domain"
	pi "github.com/enterprise-labs/fits-transient-pipeline/internal/platform/infrastructure"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

type Server struct {
	config    pd.Config
	pipeline  *pipe.Service
	jobs      *jobapp.Manager
	catalog   *catapp.Service
	metrics   *pi.Metrics
	logger    *slog.Logger
	requestID uint64
	ready     atomic.Bool
}

func New(c pd.Config, p *pipe.Service, j *jobapp.Manager, catalog *catapp.Service, m *pi.Metrics, l *slog.Logger) *Server {
	s := &Server{config: c, pipeline: p, jobs: j, catalog: catalog, metrics: m, logger: l}
	s.ready.Store(true)
	return s
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.readiness)
	mux.HandleFunc("/metrics", s.metricsHandler)
	mux.HandleFunc("/v1/exposures", s.exposures)
	mux.HandleFunc("/v1/process", s.process)
	mux.HandleFunc("/v1/candidates", s.candidates)
	mux.HandleFunc("/v1/catalog", s.catalogHandler)
	mux.HandleFunc("/v1/jobs", s.jobsHandler)
	mux.HandleFunc("/v1/jobs/run", s.runJob)
	return s.middleware(mux)
}
func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.metrics.Request()
		id := atomic.AddUint64(&s.requestID, 1)
		w.Header().Set("X-Request-ID", fmt.Sprintf("fits-%d", id))
		if strings.HasPrefix(r.URL.Path, "/v1/") && s.config.Token != "" && r.Header.Get("Authorization") != "Bearer "+s.config.Token {
			writeError(w, 401, "authentication required")
			return
		}
		defer func() {
			if recovered := recover(); recovered != nil {
				s.metrics.Failure()
				writeError(w, 500, "internal panic")
			}
		}()
		ctx, cancel := context.WithTimeout(r.Context(), s.config.RequestTimeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
func (s *Server) readiness(w http.ResponseWriter, _ *http.Request) {
	if !s.ready.Load() {
		writeError(w, 503, "not ready")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
func (s *Server) metricsHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	io.WriteString(w, s.metrics.Text())
}
func (s *Server) exposures(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, 200, s.pipeline.List())
	case http.MethodPost:
		id := r.URL.Query().Get("id")
		r.Body = http.MaxBytesReader(w, r.Body, s.config.MaxUpload)
		size, _ := strconv.ParseInt(r.Header.Get("Content-Length"), 10, 64)
		exposure, err := s.pipeline.Import(r.Context(), id, r.Body, size)
		if err != nil {
			s.metrics.Failure()
			writeError(w, 422, err.Error())
			return
		}
		s.metrics.Import()
		writeJSON(w, 201, exposure)
	default:
		writeError(w, 405, "method not allowed")
	}
}
func (s *Server) process(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "method not allowed")
		return
	}
	var req struct {
		ExposureID  string `json:"exposure_id"`
		ReferenceID string `json:"reference_id"`
	}
	if !decode(w, r, &req) {
		return
	}
	result, err := s.pipeline.Process(r.Context(), req.ExposureID, req.ReferenceID)
	if err != nil {
		s.metrics.Failure()
		writeError(w, 422, err.Error())
		return
	}
	s.metrics.Processed()
	writeJSON(w, 200, result)
}
func (s *Server) candidates(w http.ResponseWriter, r *http.Request) {
	items, err := s.pipeline.Candidates(r.Context(), r.URL.Query().Get("exposure_id"))
	if err != nil {
		writeError(w, 404, err.Error())
		return
	}
	writeJSON(w, 200, items)
}
func (s *Server) catalogHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "method not allowed")
		return
	}
	var req struct {
		Version string      `json:"version"`
		Stars   []catd.Star `json:"stars"`
	}
	if !decode(w, r, &req) {
		return
	}
	if err := s.catalog.Publish(r.Context(), req.Version, req.Stars); err != nil {
		writeError(w, 422, err.Error())
		return
	}
	writeJSON(w, 201, map[string]interface{}{"version": req.Version, "stars": len(req.Stars)})
}
func (s *Server) jobsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, 200, s.jobs.List())
	case http.MethodPost:
		var req struct {
			ID          string `json:"id"`
			ExposureID  string `json:"exposure_id"`
			ReferenceID string `json:"reference_id"`
			Priority    int    `json:"priority"`
		}
		if !decode(w, r, &req) {
			return
		}
		job, err := s.jobs.Create(r.Context(), req.ID, req.ExposureID, req.ReferenceID, req.Priority)
		if err != nil {
			writeError(w, 409, err.Error())
			return
		}
		writeJSON(w, 201, job)
	case http.MethodDelete:
		if err := s.jobs.Cancel(r.Context(), r.URL.Query().Get("id")); err != nil {
			writeError(w, 404, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"status": "cancelled"})
	default:
		writeError(w, 405, "method not allowed")
	}
}
func (s *Server) runJob(w http.ResponseWriter, r *http.Request) {
	job, err := s.jobs.Lease(r.Context(), "http-worker", 30*time.Second)
	if err != nil {
		writeError(w, 404, err.Error())
		return
	}
	_ = s.jobs.Checkpoint(r.Context(), job.ID, "http-worker", "parsed")
	result, processErr := s.pipeline.Process(r.Context(), job.ExposureID, job.ReferenceID)
	if processErr != nil {
		_ = s.jobs.Fail(r.Context(), job.ID, "http-worker", processErr)
		writeError(w, 422, processErr.Error())
		return
	}
	_ = s.jobs.Checkpoint(r.Context(), job.ID, "http-worker", "detected")
	_ = s.jobs.Complete(r.Context(), job.ID, "http-worker")
	writeJSON(w, 200, result)
}
func decode(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		writeError(w, 400, "invalid JSON: "+err.Error())
		return false
	}
	return true
}
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
