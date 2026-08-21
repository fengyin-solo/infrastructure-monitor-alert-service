package service

import (
	"monitoralert/internal/model"
	"monitoralert/pkg/logger"
)

func RecordScopeAsync(scope *model.RequestScope, gate <-chan struct{}, sink *logger.ScopeSink, done chan<- struct{}) {
	go func() {
		defer func() { done <- struct{}{} }()
		<-gate
		sink.Record(&logger.ScopeRecord{Tenant: scope.Tenant, Labels: scope.Labels})
	}()
}
