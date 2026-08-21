package service

import (
	"fmt"

	"monitoralert/internal/model"
	"monitoralert/internal/store"
)

func BuildAndCachePlan(cache *store.AlertPlanCache, id string, targets []string, failAfter int) (plan *model.AlertPlan, err error) {
	plan = &model.AlertPlan{ID: id}
	defer func() {
		cache.Save(plan)
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("plan build failed: %v", recovered)
		}
	}()
	model.BuildAlertPlan(plan, targets, failAfter)
	return plan, nil
}
