package service

import (
	"monitoralert/internal/model"
	"monitoralert/pkg/logger"
)

func RecordScopeAsync(scope *model.RequestScope, gate <-chan struct{}, sink *logger.ScopeSink, done chan<- struct{}) {
	// 在放行 goroutine 之前同步快照请求身份：异步路径只能读取
	// 调用方此刻的值，绝不能在 gate 放行后回头读可能已被归还/复用
	// 的池化对象，否则日志会串到下一个请求的租户与标签上。
	// Labels 单独拷贝一份，避免与池化对象共享底层数组。
	snapshot := logger.ScopeRecord{
		Tenant: scope.Tenant,
		Labels: append([]string(nil), scope.Labels...),
	}
	go func() {
		defer func() { done <- struct{}{} }()
		<-gate
		sink.Record(&snapshot)
	}()
}
