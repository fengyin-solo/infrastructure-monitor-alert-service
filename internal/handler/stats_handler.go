package handler

import (
	"net/http"
	"time"

	"monitoralert/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/evaluate", s.evaluateRules)
	mux.HandleFunc("GET /api/stats/severity", s.alertSeverityStats)
	mux.HandleFunc("GET /api/stats/metric", s.alertMetricStats)
	mux.HandleFunc("GET /api/stats/trend", s.alertTrend)
	mux.HandleFunc("GET /api/stats/top-rules", s.topFiringRules)
}

func (s *Server) evaluateRules(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.EvaluateRules(); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]string{"status": "ok"})
}

func (s *Server) alertSeverityStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.AlertSeverityStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) alertMetricStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.svc.AlertMetricStats()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) alertTrend(w http.ResponseWriter, r *http.Request) {
	start, _ := time.Parse(time.RFC3339, r.URL.Query().Get("start"))
	end, _ := time.Parse(time.RFC3339, r.URL.Query().Get("end"))
	slot := 60
	if v := r.URL.Query().Get("slot_minutes"); v != "" {
		if d, err := time.ParseDuration(v + "m"); err == nil {
			slot = int(d.Minutes())
		}
	}
	stats, err := s.svc.AlertTrend(start, end, slot)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}

func (s *Server) topFiringRules(w http.ResponseWriter, r *http.Request) {
	n := 10
	if v := r.URL.Query().Get("n"); v != "" {
		if parsed, err := time.ParseDuration(v + "m"); err == nil {
			n = int(parsed.Minutes())
		}
	}
	stats, err := s.svc.TopFiringRules(n)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}
