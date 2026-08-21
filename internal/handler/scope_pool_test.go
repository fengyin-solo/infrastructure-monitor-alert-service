package handler

import (
	"testing"

	"monitoralert/internal/service"
	"monitoralert/pkg/logger"
)

func TestAsyncScopeIsolatedAfterPoolReuse(t *testing.T) {
	pool := newRequestScopePool()
	sink := &logger.ScopeSink{}
	gate := make(chan struct{})
	done := make(chan struct{}, 1)
	first := pool.acquire("tenant-a", []string{"critical"})
	service.RecordScopeAsync(first, gate, sink, done)
	pool.release(first)
	second := pool.acquire("tenant-b", []string{"warning"})
	if first != second {
		t.Fatal("test requires the same pooled object to force the lifecycle overlap")
	}
	pool.release(second)
	close(gate)
	<-done
	record := sink.Last()
	if record.Tenant != "tenant-a" || len(record.Labels) != 1 || record.Labels[0] != "critical" {
		t.Fatalf("async record crossed request boundary: %#v", record)
	}
	clean := pool.acquire("", nil)
	if clean.Tenant != "" || len(clean.Labels) != 0 {
		t.Fatalf("pooled scope retained prior identity: %#v", clean)
	}
	probe := &logger.ScopeRecord{Tenant: "tenant-c", Labels: []string{"info"}}
	sink.Record(probe)
	probe.Labels[0] = "mutated"
	if sink.Last().Labels[0] != "info" {
		t.Fatalf("logger retained caller-owned labels: %#v", sink.Last())
	}
}
