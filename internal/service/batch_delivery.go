package service

import (
	"monitoralert/internal/model"
	"monitoralert/internal/store"
)

func ProcessDeliveryBatch(targets []model.BatchTarget, pool *store.DeliveryPool, session *store.DeliverySession, audit *store.DeliveryAudit) (err error) {
	defer func() { err = session.Commit() }()
	for _, target := range targets {
		handle, openErr := pool.Open()
		if openErr != nil { return openErr }
		defer handle.Close()
		session.Stage()
		audit.Success(target.Name)
		if target.Fail { return model.ErrTargetDelivery }
	}
	return nil
}
