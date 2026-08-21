package handler

import (
	"net/http"

	"monitoralert/internal/model"
	"monitoralert/pkg/httpx"
)

func (s *Server) registerAlertRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/alerts", s.createAlert)
	mux.HandleFunc("GET /api/alerts", s.listAlerts)
	mux.HandleFunc("GET /api/alerts/{id}", s.getAlert)
	mux.HandleFunc("PUT /api/alerts/{id}", s.updateAlert)
	mux.HandleFunc("DELETE /api/alerts/{id}", s.deleteAlert)
}

type createAlertRequest struct {
	RuleID       string  `json:"rule_id"`
	MetricID     string  `json:"metric_id"`
	TriggerValue float64 `json:"trigger_value"`
	Status       string  `json:"status"`
	Severity     string  `json:"severity"`
	Description  string  `json:"description"`
	Version      int64   `json:"version"`
}

func alertUpdateFromRequest(req createAlertRequest) model.Alert {
	return model.Alert{Status: req.Status, TriggerValue: req.TriggerValue, Description: req.Description, Version: req.Version}
}

func (s *Server) createAlert(w http.ResponseWriter, r *http.Request) {
	var req createAlertRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateAlert(model.Alert{
		RuleID:       req.RuleID,
		MetricID:     req.MetricID,
		TriggerValue: req.TriggerValue,
		Status:       req.Status,
		Severity:     req.Severity,
		Description:  req.Description,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listAlerts(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AlertFilter{
		Status:   r.URL.Query().Get("status"),
		Severity: r.URL.Query().Get("severity"),
		RuleID:   r.URL.Query().Get("rule_id"),
		MetricID: r.URL.Query().Get("metric_id"),
	}
	items, total, err := s.svc.ListAlerts(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.GetAlert(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) updateAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createAlertRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.UpdateAlert(id, alertUpdateFromRequest(req))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

func (s *Server) deleteAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAlert(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
