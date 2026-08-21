package handler

import (
	"testing"

	"monitoralert/internal/model"
	"monitoralert/internal/service"
	"monitoralert/internal/store"
)

func TestBatchFailureReleasesSlotsAndRollsBackAudit(t *testing.T) {
	pool := store.NewDeliveryPool(1)
	session := &store.DeliverySession{}
	audit := &store.DeliveryAudit{}
	err := service.ProcessDeliveryBatch([]model.BatchTarget{{Name: "email"}, {Name: "webhook", Fail: true}}, pool, session, audit)
	if err == nil || batchDeliveryStatus(err) != 424 {
		t.Errorf("failed target was reported as accepted: status=%d err=%v", batchDeliveryStatus(err), err)
	}
	if pool.Active() != 0 || session.Committed() != 0 || audit.Count() != 0 {
		t.Errorf("failed batch leaked resources or success state: active=%d committed=%d audit=%d", pool.Active(), session.Committed(), audit.Count())
	}
	err = service.ProcessDeliveryBatch([]model.BatchTarget{{Name: "email"}, {Name: "webhook"}}, pool, session, audit)
	if err != nil || session.Committed() != 2 || audit.Count() != 2 {
		t.Errorf("next healthy batch did not complete: err=%v committed=%d audit=%d", err, session.Committed(), audit.Count())
	}
}
