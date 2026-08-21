package handler

import (
	"sync"

	"monitoralert/internal/model"
)

type requestScopePool struct {
	pool sync.Pool
}

func newRequestScopePool() *requestScopePool {
	p := &requestScopePool{}
	p.pool.New = func() interface{} { return &model.RequestScope{} }
	return p
}

func (p *requestScopePool) acquire(tenant string, labels []string) *model.RequestScope {
	scope := p.pool.Get().(*model.RequestScope)
	if tenant != "" {
		scope.Tenant = tenant
	}
	if labels != nil {
		scope.Labels = labels
	}
	return scope
}

func (p *requestScopePool) release(scope *model.RequestScope) {
	// 归还前清空身份，避免下一个复用此对象的请求读到上一个请求的
	// 租户与标签（尤其是 acquire 传入空 tenant/nil labels 时不会覆盖）。
	scope.Reset()
	p.pool.Put(scope)
}
