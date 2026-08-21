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
	p.pool.Put(scope)
}
