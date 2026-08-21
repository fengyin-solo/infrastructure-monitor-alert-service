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

func TestAlertRetryCannotRegressResolvedState(t *testing.T) {
	mapped := alertUpdateFromRequest(createAlertRequest{Status: model.AlertStatusResolved, Version: 1})
	if mapped.Version != 1 {
		t.Fatalf("handler dropped expected version: %d", mapped.Version)
	}
	st := store.NewMemoryStore()
	svc := service.New(st, logger.New(), &config.Config{})
	base := &model.Alert{ID: "alert-a", RuleID: "rule-a", MetricID: "metric-a", Status: model.AlertStatusFiring, Severity: model.AlertSeverityCritical, Version: 1}
	if err := st.CreateAlert(base); err != nil {
		t.Fatal(err)
	}
	resolved, err := svc.UpdateAlert("alert-a", model.Alert{Status: model.AlertStatusResolved, Version: 1})
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Version != 2 || resolved.TransitionKey != "alert-a:resolved" {
		t.Fatalf("transition lacks stable version/key: %#v", resolved)
	}
	_, err = svc.UpdateAlert("alert-a", model.Alert{Status: model.AlertStatusFiring, Version: 1})
	if !errors.Is(err, store.ErrConflict) && !model.IsValidationError(err) {
		t.Fatalf("stale retry should be rejected, got %v", err)
	}
	detail, err := svc.GetAlert("alert-a")
	if err != nil {
		t.Fatal(err)
	}
	detail.Description = "stale callback"
	items, _, err := svc.ListAlerts(model.AlertFilter{}, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if items[0].Status != model.AlertStatusResolved || items[0].Description == "stale callback" {
		t.Fatalf("stored terminal state was polluted: %#v", items[0])
	}
}
