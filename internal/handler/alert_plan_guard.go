package handler

import (
	"fmt"

	"monitoralert/internal/model"
	"monitoralert/internal/store"
)

func readAlertPlan(cache *store.AlertPlanCache, id string) (plan *model.AlertPlan, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			plan = nil
			err = fmt.Errorf("cached plan panic: %v", recovered)
		}
	}()
	plan, err = cache.Get(id)
	if err != nil { return nil, err }
	_ = plan.Targets[1]
	return plan, nil
}
