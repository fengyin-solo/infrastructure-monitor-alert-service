package handler

import (
	"testing"

	"monitoralert/internal/model"
	"monitoralert/internal/service"
	"monitoralert/internal/store"
)

func TestDeliveryErrorsControlRetryAndCommit(t *testing.T) {
	rejectedLedger := store.NewDeliveryCommitLog()
	rejectedCalls := 0
	rejectedErr := service.DeliverWithRetry(rejectedLedger, "reject-a", func() error {
		rejectedCalls++
		return model.ErrDeliveryRejected
	})
	if rejectedCalls != 1 || rejectedLedger.Count() != 0 || deliveryStatus(rejectedErr) != 409 {
		t.Errorf("business rejection retried or committed: calls=%d commits=%d status=%d err=%v", rejectedCalls, rejectedLedger.Count(), deliveryStatus(rejectedErr), rejectedErr)
	}
	temporaryLedger := store.NewDeliveryCommitLog()
	temporaryCalls := 0
	temporaryErr := service.DeliverWithRetry(temporaryLedger, "temporary-a", func() error {
		temporaryCalls++
		if temporaryCalls == 1 { return model.ErrDeliveryTemporary }
		return nil
	})
	if temporaryCalls != 2 || temporaryLedger.Count() != 1 || deliveryStatus(temporaryErr) != 200 {
		t.Errorf("temporary recovery did not converge: calls=%d commits=%d status=%d err=%v", temporaryCalls, temporaryLedger.Count(), deliveryStatus(temporaryErr), temporaryErr)
	}
}
