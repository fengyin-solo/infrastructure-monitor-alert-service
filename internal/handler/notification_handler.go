package handler

import (
	"net/http"

	"monitoralert/internal/model"
	"monitoralert/pkg/httpx"
)

func (s *Server) registerNotificationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/notifications", s.createNotification)
	mux.HandleFunc("GET /api/notifications", s.listNotifications)
	mux.HandleFunc("GET /api/notifications/{id}", s.getNotification)
	mux.HandleFunc("PUT /api/notifications/{id}/status", s.updateNotificationStatus)
	mux.HandleFunc("DELETE /api/notifications/{id}", s.deleteNotification)
}

type createNotificationRequest struct {
	AlertID   string `json:"alert_id"`
	ChannelID string `json:"channel_id"`
	Content   string `json:"content"`
}

func (s *Server) createNotification(w http.ResponseWriter, r *http.Request) {
	var req createNotificationRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.CreateNotification(model.Notification{AlertID: req.AlertID, ChannelID: req.ChannelID, Content: req.Content})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, n)
}

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.NotificationFilter{
		AlertID:   r.URL.Query().Get("alert_id"),
		ChannelID: r.URL.Query().Get("channel_id"),
		Status:    r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListNotifications(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getNotification(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	n, err := s.svc.GetNotification(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

type updateNotificationStatusRequest struct {
	Status string `json:"status"`
}

type deliveryAttemptRequest struct {
	AttemptKey string `json:"attempt_key"`
}

func deliveryKeyFromRequest(req deliveryAttemptRequest) string {
	return req.AttemptKey
}

func (s *Server) updateNotificationStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateNotificationStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.UpdateNotificationStatus(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

func (s *Server) deleteNotification(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteNotification(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
