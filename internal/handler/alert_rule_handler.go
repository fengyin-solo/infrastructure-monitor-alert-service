package handler

import (
	"net/http"

	"monitoralert/internal/model"
	"monitoralert/pkg/httpx"
)

func (s *Server) registerAlertRuleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/alert-rules", s.createAlertRule)
	mux.HandleFunc("GET /api/alert-rules", s.listAlertRules)
	mux.HandleFunc("GET /api/alert-rules/{id}", s.getAlertRule)
	mux.HandleFunc("PUT /api/alert-rules/{id}", s.updateAlertRule)
	mux.HandleFunc("DELETE /api/alert-rules/{id}", s.deleteAlertRule)
}

type createAlertRuleRequest struct {
	MetricID   string   `json:"metric_id"`
	Name       string   `json:"name"`
	Condition  string   `json:"condition"`
	Threshold  float64  `json:"threshold"`
	Duration   int      `json:"duration"`
	Severity   string   `json:"severity"`
	Status     string   `json:"status"`
	ChannelIDs []string `json:"channel_ids"`
}

func (s *Server) createAlertRule(w http.ResponseWriter, r *http.Request) {
	var req createAlertRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	ar, err := s.svc.CreateAlertRule(model.AlertRule{
		MetricID:   req.MetricID,
		Name:       req.Name,
		Condition:  req.Condition,
		Threshold:  req.Threshold,
		Duration:   req.Duration,
		Severity:   req.Severity,
		Status:     req.Status,
		ChannelIDs: req.ChannelIDs,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, ar)
}

func (s *Server) listAlertRules(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AlertRuleFilter{
		MetricID: r.URL.Query().Get("metric_id"),
		Status:   r.URL.Query().Get("status"),
		Severity: r.URL.Query().Get("severity"),
		Keyword:  r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListAlertRules(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAlertRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ar, err := s.svc.GetAlertRule(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, ar)
}

func (s *Server) updateAlertRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req createAlertRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	ar, err := s.svc.UpdateAlertRule(id, model.AlertRule{
		MetricID:   req.MetricID,
		Name:       req.Name,
		Condition:  req.Condition,
		Threshold:  req.Threshold,
		Duration:   req.Duration,
		Severity:   req.Severity,
		Status:     req.Status,
		ChannelIDs: req.ChannelIDs,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, ar)
}

func (s *Server) deleteAlertRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAlertRule(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
