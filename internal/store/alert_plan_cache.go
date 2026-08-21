package store

import "monitoralert/internal/model"

type AlertPlanCache struct { plans map[string]*model.AlertPlan }

func NewAlertPlanCache() *AlertPlanCache { return &AlertPlanCache{plans: make(map[string]*model.AlertPlan)} }

func (c *AlertPlanCache) Save(plan *model.AlertPlan) { c.plans[plan.ID] = plan }

func (c *AlertPlanCache) Get(id string) (*model.AlertPlan, error) {
	plan, ok := c.plans[id]
	if !ok { return nil, ErrNotFound }
	return plan, nil
}
