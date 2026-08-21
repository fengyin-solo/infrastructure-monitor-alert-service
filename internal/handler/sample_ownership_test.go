package handler

import (
	"testing"

	"monitoralert/internal/config"
	"monitoralert/internal/model"
	"monitoralert/internal/service"
	"monitoralert/internal/store"
	"monitoralert/pkg/logger"
)

func TestSampleLabelsRemainIsolatedAcrossBatchAndReads(t *testing.T) {
	original := map[string]string{"host": "edge-a"}
	request := batchCreateSamplesRequest{Samples: []createSampleRequest{{MetricID: "metric-a", Value: 7, Labels: original}}}
	batch := sampleBatchFromRequest(request)
	original["host"] = "edge-b"
	if batch.Samples[0].Labels["host"] != "edge-a" {
		t.Fatalf("batch labels changed with request buffer: %q", batch.Samples[0].Labels["host"])
	}

	st := store.NewMemoryStore()
	svc := service.New(st, logger.New(), &config.Config{})
	if err := st.CreateMetric(&model.Metric{ID: "metric-a", Name: "cpu_load", Type: model.MetricTypeGauge}); err != nil {
		t.Fatal(err)
	}
	created, err := svc.CreateSample(batch.Samples[0])
	if err != nil {
		t.Fatal(err)
	}
	batch.Samples[0].Labels["host"] = "edge-c"
	first, err := svc.GetSample(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if first.Labels["host"] != "edge-a" {
		t.Fatalf("stored labels changed after caller mutation: %q", first.Labels["host"])
	}
	first.Labels["host"] = "edge-d"
	second, err := svc.GetSample(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if second.Labels["host"] != "edge-a" {
		t.Fatalf("later query was polluted by prior response: %q", second.Labels["host"])
	}
	snapshot := svc.SampleSnapshot(second)
	second.Labels["host"] = "edge-e"
	if snapshot.Labels["host"] != "edge-a" {
		t.Fatalf("asynchronous snapshot followed response mutation: %q", snapshot.Labels["host"])
	}
}
