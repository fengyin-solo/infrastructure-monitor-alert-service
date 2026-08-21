package service

import (
	"errors"
	"sort"
	"time"

	"monitoralert/internal/model"
	"monitoralert/pkg/idgen"
)

var ErrNotificationPublish = errors.New("通知发布失败")

func (s *Service) CreateNotification(input model.Notification) (*model.Notification, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetAlert(input.AlertID); err != nil {
		return nil, model.NewValidationError("alert_id", "告警不存在")
	}
	if _, err := s.store.GetChannel(input.ChannelID); err != nil {
		return nil, model.NewValidationError("channel_id", "通知渠道不存在")
	}
	n := &model.Notification{
		ID:        idgen.Hex(),
		AlertID:   input.AlertID,
		ChannelID: input.ChannelID,
		Status:    model.NotificationStatusPending,
		Content:   input.Content,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateNotification(n); err != nil {
		return nil, err
	}
	return n, nil
}

func (s *Service) GetNotification(id string) (*model.Notification, error) {
	return s.store.GetNotification(id)
}

func (s *Service) ListNotifications(filter model.NotificationFilter, page, size int) ([]*model.Notification, int, error) {
	all := s.store.ListNotifications()
	matched := make([]*model.Notification, 0, len(all))
	for _, n := range all {
		if filter.Match(n) {
			matched = append(matched, n)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Notification{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateNotificationStatus(id string, status string) (*model.Notification, error) {
	n, err := s.store.GetNotification(id)
	if err != nil {
		return nil, err
	}
	switch status {
	case model.NotificationStatusSent:
		n.MarkSent()
	case model.NotificationStatusFailed:
		n.MarkFailed()
	default:
		return nil, model.NewValidationError("status", "通知状态不合法")
	}
	if err := s.store.UpdateNotification(n); err != nil {
		return nil, err
	}
	return n, nil
}

func (s *Service) DeleteNotification(id string) error {
	return s.store.DeleteNotification(id)
}

func (s *Service) DeliverNotification(id, attemptKey string, publish func(string) error) (*model.Notification, error) {
	n, err := s.store.GetNotification(id)
	if err != nil {
		return nil, err
	}

	// 已经成功过：不重复投递，直接返回当前已收敛的成功状态。
	if n.Status == model.NotificationStatusSent {
		return n.Clone(), nil
	}

	// 先算出稳定的对外事件键（不含时间戳/版本号），重试复用同一个键。
	eventKey := n.DeliveryEventKey(attemptKey)

	// 先投递，投递成功后再落库成功状态与审计。
	// 这样失败轮不会留下 sent 状态或成功审计，重试天然收敛到一次成功。
	if err := publish(eventKey); err != nil {
		// 失败轮保持原状态（pending/failed），不写成功审计，不持久化成功状态。
		return n.Clone(), errors.Join(ErrNotificationPublish, err)
	}

	n.DeliveryVersion++
	n.PublishedKey = eventKey
	n.MarkSent()
	n.AuditTrail = append(n.AuditTrail, "sent")
	if err := s.store.UpdateNotification(n); err != nil {
		return nil, err
	}
	return n.Clone(), nil
}
