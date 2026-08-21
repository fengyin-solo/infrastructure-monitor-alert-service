package handler

import (
	"errors"
	"testing"

	"monitoralert/internal/service"
	"monitoralert/internal/store"
)

func TestFailedPlanBuildDoesNotLeakPartialCache(t *testing.T) {
	cache := store.NewAlertPlanCache()
	plan, err := service.BuildAndCachePlan(cache, "plan-a", []string{"email", "webhook"}, 1)
	if err == nil || plan != nil {
		t.Errorf("first build should return only an error, plan=%#v err=%v", plan, err)
	}
	_, err = readAlertPlan(cache, "plan-a")
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("failed build remained visible to later request: %v", err)
	}
}
