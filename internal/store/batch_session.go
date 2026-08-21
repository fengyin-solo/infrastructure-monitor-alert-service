package store

import "errors"

var ErrDeliverySlotsExhausted = errors.New("通知连接槽已耗尽")

type DeliveryPool struct { active int; limit int }
type DeliveryHandle struct { pool *DeliveryPool; closed bool }

func NewDeliveryPool(limit int) *DeliveryPool { return &DeliveryPool{limit: limit} }
func (p *DeliveryPool) Open() (*DeliveryHandle, error) {
	if p.active >= p.limit { return nil, ErrDeliverySlotsExhausted }
	p.active++
	return &DeliveryHandle{pool: p}, nil
}
func (h *DeliveryHandle) Close() { if !h.closed { h.closed = true; h.pool.active-- } }
func (p *DeliveryPool) Active() int { return p.active }

type DeliverySession struct { pending int; committed int }
func (s *DeliverySession) Stage() { s.pending++ }
func (s *DeliverySession) Commit() error { s.committed += s.pending; s.pending = 0; return nil }
func (s *DeliverySession) Rollback() { s.pending = 0 }
func (s *DeliverySession) Committed() int { return s.committed }

type DeliveryAudit struct { entries []string }
func (a *DeliveryAudit) Success(name string) { a.entries = append(a.entries, name) }
func (a *DeliveryAudit) Count() int { return len(a.entries) }
