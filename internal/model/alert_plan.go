package model

type AlertPlan struct {
	ID string
	Targets []string
	Complete bool
}

func BuildAlertPlan(plan *AlertPlan, targets []string, failAfter int) {
	for index, target := range targets {
		plan.Targets = append(plan.Targets, target)
		if index+1 == failAfter {
			panic("target adapter failed")
		}
	}
	plan.Complete = true
}
