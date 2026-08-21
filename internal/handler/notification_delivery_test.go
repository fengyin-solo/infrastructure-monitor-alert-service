package handler

import (
	"errors"
	"testing"

	"monitoralert/internal/config"
	"monitoralert/internal/model"
	"monitoralert/internal/service"
	"monitoralert/internal/store"
	"monitoralert/pkg/logger"
)

func TestNotificationRetryPublishesAfterCommitBoundary(t *testing.T) {
	key := deliveryKeyFromRequest(deliveryAttemptRequest{AttemptKey: "alert-a:email"})
	if key != "alert-a:email" {
		t.Fatalf("handler lost delivery attempt key: %q", key)
	}
	st := store.NewMemoryStore()
	svc := service.New(st, logger.New(), &config.Config{})
	base := &model.Notification{ID: "notification-a", AlertID: "alert-a", ChannelID: "email-a", Status: model.NotificationStatusPending}
	if err := st.CreateNotification(base); err != nil {
		t.Fatal(err)
	}
	var published []string
	failed := errors.New("publisher unavailable")
	_, err := svc.DeliverNotification(base.ID, key, func(eventKey string) error {
		published = append(published, eventKey)
		return failed
	})
	if !errors.Is(err, service.ErrNotificationPublish) {
		t.Fatalf("expected typed publish error, got %v", err)
	}
	afterFailure, err := st.GetNotification(base.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterFailure.Status != model.NotificationStatusPending || len(afterFailure.AuditTrail) != 0 {
		t.Fatalf("failed publish leaked success state: %#v", afterFailure)
	}
	delivered, err := svc.DeliverNotification(base.ID, key, func(eventKey string) error {
		published = append(published, eventKey)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(published) != 2 || published[0] != published[1] {
		t.Fatalf("retry did not reuse stable event key: %#v", published)
	}
	if delivered.Status != model.NotificationStatusSent || len(delivered.AuditTrail) != 1 || delivered.AuditTrail[0] != "sent" {
		t.Fatalf("success audit did not converge: %#v", delivered)
	}
	delivered.AuditTrail[0] = "duplicate"
	stored, err := st.GetNotification(base.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.AuditTrail) != 1 || stored.AuditTrail[0] != "sent" {
		t.Fatalf("stored success audit was polluted: %#v", stored.AuditTrail)
	}
}
