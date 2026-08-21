package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"monitoralert/internal/config"
	"monitoralert/internal/model"
	"monitoralert/internal/service"
	"monitoralert/internal/store"
	"monitoralert/pkg/httpx"
	"monitoralert/pkg/logger"
)

func newTestHandler() http.Handler {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	st := store.NewMemoryStore()
	svc := service.New(st, log, cfg)
	server := NewServer(svc, log, cfg)
	return server.Routes()
}

func TestHandler_CreateMetric(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge","unit":"%","description":"CPU usage"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expect 201, got %d", w.Code)
	}
	var resp httpx.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal resp: %v", err)
	}
	if resp.Code != 0 {
		t.Errorf("expect code 0, got %d", resp.Code)
	}
}

func TestHandler_CreateMetric_InvalidType(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"invalid"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expect 400, got %d", w.Code)
	}
}

func TestHandler_GetMetric(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"mem","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	var created httpx.Response
	json.Unmarshal(w.Body.Bytes(), &created)
	data, _ := json.Marshal(created.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	req2 := httptest.NewRequest(http.MethodGet, "/api/metrics/"+metric.ID, nil)
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Errorf("expect 200, got %d", w2.Code)
	}
}

func TestHandler_GetMetric_NotFound(t *testing.T) {
	app := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/metrics/not-exist", nil)
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expect 404, got %d", w.Code)
	}
}

func TestHandler_ListMetrics(t *testing.T) {
	app := newTestHandler()
	for _, name := range []string{"cpu", "mem", "disk"} {
		body := `{"name":"` + name + `","type":"gauge"}`
		req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/metrics?page=1&size=2", nil)
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expect 200, got %d", w.Code)
	}
	var resp httpx.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var result httpx.PageResult
	json.Unmarshal(data, &result)
	if result.Pagination.Size != 2 {
		t.Errorf("expect size 2, got %d", result.Pagination.Size)
	}
}

func TestHandler_UpdateMetric(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	var created httpx.Response
	json.Unmarshal(w.Body.Bytes(), &created)
	data, _ := json.Marshal(created.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	updateBody := `{"name":"cpu_v2","type":"counter"}`
	req2 := httptest.NewRequest(http.MethodPut, "/api/metrics/"+metric.ID, strings.NewReader(updateBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Errorf("expect 200, got %d", w2.Code)
	}
}

func TestHandler_DeleteMetric(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	var created httpx.Response
	json.Unmarshal(w.Body.Bytes(), &created)
	data, _ := json.Marshal(created.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	req2 := httptest.NewRequest(http.MethodDelete, "/api/metrics/"+metric.ID, nil)
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	if w2.Code != http.StatusNoContent {
		t.Errorf("expect 204, got %d", w2.Code)
	}
}

func TestHandler_CreateSample(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	var resp httpx.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	sampleBody := `{"metric_id":"` + metric.ID + `","value":42.5}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/samples", strings.NewReader(sampleBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	if w2.Code != http.StatusCreated {
		t.Errorf("expect 201, got %d", w2.Code)
	}
}

func TestHandler_CreateSample_InvalidMetric(t *testing.T) {
	app := newTestHandler()
	body := `{"metric_id":"not-exist","value":42.5}`
	req := httptest.NewRequest(http.MethodPost, "/api/samples", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expect 400, got %d", w.Code)
	}
}

func TestHandler_BatchCreateSamples(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	var resp httpx.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	batchBody := `{"samples":[{"metric_id":"` + metric.ID + `","value":10},{"metric_id":"` + metric.ID + `","value":20}]}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/samples/batch", strings.NewReader(batchBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	if w2.Code != http.StatusCreated {
		t.Errorf("expect 201, got %d", w2.Code)
	}
}

func TestHandler_AggregateSamples(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	var resp httpx.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	aggBody := `{"metric_id":"` + metric.ID + `","func":"sum"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/samples/aggregate", strings.NewReader(aggBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Errorf("expect 200, got %d", w2.Code)
	}
}

func TestHandler_CreateAlertRule(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	var resp httpx.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	ruleBody := `{"metric_id":"` + metric.ID + `","name":"cpu_high","condition":"gt","threshold":80,"severity":"critical","status":"enabled"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/alert-rules", strings.NewReader(ruleBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	if w2.Code != http.StatusCreated {
		t.Errorf("expect 201, got %d", w2.Code)
	}
}

func TestHandler_ListAlertRules_Filter(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	var resp httpx.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	ruleBody := `{"metric_id":"` + metric.ID + `","name":"cpu_high","condition":"gt","threshold":80,"severity":"critical","status":"enabled"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/alert-rules", strings.NewReader(ruleBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)

	req3 := httptest.NewRequest(http.MethodGet, "/api/alert-rules?status=enabled&severity=critical", nil)
	w3 := httptest.NewRecorder()
	app.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Errorf("expect 200, got %d", w3.Code)
	}
}

func TestHandler_CreateAlert(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	var resp httpx.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	ruleBody := `{"metric_id":"` + metric.ID + `","name":"cpu_high","condition":"gt","threshold":80,"severity":"critical","status":"enabled"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/alert-rules", strings.NewReader(ruleBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	var resp2 httpx.Response
	json.Unmarshal(w2.Body.Bytes(), &resp2)
	data2, _ := json.Marshal(resp2.Data)
	var rule model.AlertRule
	json.Unmarshal(data2, &rule)

	alertBody := `{"rule_id":"` + rule.ID + `","metric_id":"` + metric.ID + `","trigger_value":90,"status":"firing","severity":"critical"}`
	req3 := httptest.NewRequest(http.MethodPost, "/api/alerts", strings.NewReader(alertBody))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	app.ServeHTTP(w3, req3)
	if w3.Code != http.StatusCreated {
		t.Errorf("expect 201, got %d", w3.Code)
	}
}

func TestHandler_ListAlerts_Filter(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	var resp httpx.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	ruleBody := `{"metric_id":"` + metric.ID + `","name":"cpu_high","condition":"gt","threshold":80,"severity":"critical","status":"enabled"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/alert-rules", strings.NewReader(ruleBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	var resp2 httpx.Response
	json.Unmarshal(w2.Body.Bytes(), &resp2)
	data2, _ := json.Marshal(resp2.Data)
	var rule model.AlertRule
	json.Unmarshal(data2, &rule)

	alertBody := `{"rule_id":"` + rule.ID + `","metric_id":"` + metric.ID + `","trigger_value":90,"status":"firing","severity":"critical"}`
	req3 := httptest.NewRequest(http.MethodPost, "/api/alerts", strings.NewReader(alertBody))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	app.ServeHTTP(w3, req3)

	req4 := httptest.NewRequest(http.MethodGet, "/api/alerts?status=firing&severity=critical", nil)
	w4 := httptest.NewRecorder()
	app.ServeHTTP(w4, req4)
	if w4.Code != http.StatusOK {
		t.Errorf("expect 200, got %d", w4.Code)
	}
}

func TestHandler_CreateChannel(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"email","type":"email","address":"a@b.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/channels", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expect 201, got %d", w.Code)
	}
}

func TestHandler_CreateChannel_Conflict(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"email","type":"email","address":"a@b.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/channels", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	req2 := httptest.NewRequest(http.MethodPost, "/api/channels", strings.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	if w2.Code != http.StatusConflict {
		t.Errorf("expect 409, got %d", w2.Code)
	}
}

func TestHandler_ListChannels(t *testing.T) {
	app := newTestHandler()
	for _, name := range []string{"email", "webhook"} {
		body := `{"name":"` + name + `","type":"email","address":"a@b.com"}`
		req := httptest.NewRequest(http.MethodPost, "/api/channels", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/channels?type=email", nil)
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expect 200, got %d", w.Code)
	}
}

func TestHandler_CreateNotification(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	var resp httpx.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	ruleBody := `{"metric_id":"` + metric.ID + `","name":"cpu_high","condition":"gt","threshold":80,"severity":"critical","status":"enabled"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/alert-rules", strings.NewReader(ruleBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)
	var resp2 httpx.Response
	json.Unmarshal(w2.Body.Bytes(), &resp2)
	data2, _ := json.Marshal(resp2.Data)
	var rule model.AlertRule
	json.Unmarshal(data2, &rule)

	alertBody := `{"rule_id":"` + rule.ID + `","metric_id":"` + metric.ID + `","trigger_value":90,"status":"firing","severity":"critical"}`
	req3 := httptest.NewRequest(http.MethodPost, "/api/alerts", strings.NewReader(alertBody))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	app.ServeHTTP(w3, req3)
	var resp3 httpx.Response
	json.Unmarshal(w3.Body.Bytes(), &resp3)
	data3, _ := json.Marshal(resp3.Data)
	var alert model.Alert
	json.Unmarshal(data3, &alert)

	chBody := `{"name":"email","type":"email","address":"a@b.com"}`
	req4 := httptest.NewRequest(http.MethodPost, "/api/channels", strings.NewReader(chBody))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	app.ServeHTTP(w4, req4)
	var resp4 httpx.Response
	json.Unmarshal(w4.Body.Bytes(), &resp4)
	data4, _ := json.Marshal(resp4.Data)
	var ch model.Channel
	json.Unmarshal(data4, &ch)

	notifBody := `{"alert_id":"` + alert.ID + `","channel_id":"` + ch.ID + `","content":"test"}`
	req5 := httptest.NewRequest(http.MethodPost, "/api/notifications", strings.NewReader(notifBody))
	req5.Header.Set("Content-Type", "application/json")
	w5 := httptest.NewRecorder()
	app.ServeHTTP(w5, req5)
	if w5.Code != http.StatusCreated {
		t.Errorf("expect 201, got %d", w5.Code)
	}
}

func TestHandler_EvaluateRules(t *testing.T) {
	app := newTestHandler()
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	var resp httpx.Response
	json.Unmarshal(w.Body.Bytes(), &resp)
	data, _ := json.Marshal(resp.Data)
	var metric model.Metric
	json.Unmarshal(data, &metric)

	chBody := `{"name":"email","type":"email","address":"a@b.com"}`
	reqCh := httptest.NewRequest(http.MethodPost, "/api/channels", strings.NewReader(chBody))
	reqCh.Header.Set("Content-Type", "application/json")
	wCh := httptest.NewRecorder()
	app.ServeHTTP(wCh, reqCh)
	var respCh httpx.Response
	json.Unmarshal(wCh.Body.Bytes(), &respCh)
	dataCh, _ := json.Marshal(respCh.Data)
	var ch model.Channel
	json.Unmarshal(dataCh, &ch)

	ruleBody := `{"metric_id":"` + metric.ID + `","name":"cpu_high","condition":"gt","threshold":80,"severity":"critical","status":"enabled","channel_ids":["` + ch.ID + `"]}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/alert-rules", strings.NewReader(ruleBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	app.ServeHTTP(w2, req2)

	sampleBody := `{"metric_id":"` + metric.ID + `","value":90}`
	req3 := httptest.NewRequest(http.MethodPost, "/api/samples", strings.NewReader(sampleBody))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	app.ServeHTTP(w3, req3)

	req4 := httptest.NewRequest(http.MethodPost, "/api/evaluate", nil)
	w4 := httptest.NewRecorder()
	app.ServeHTTP(w4, req4)
	if w4.Code != http.StatusOK {
		t.Errorf("expect 200, got %d", w4.Code)
	}
}

func TestHandler_StatsRoutes(t *testing.T) {
	app := newTestHandler()
	routes := []string{
		"/api/stats/severity",
		"/api/stats/metric",
		"/api/stats/trend",
		"/api/stats/top-rules",
	}
	for _, route := range routes {
		req := httptest.NewRequest(http.MethodGet, route, nil)
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("expect 200 for %s, got %d", route, w.Code)
		}
	}
}

func TestHandler_BadRequest(t *testing.T) {
	app := newTestHandler()
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expect 400, got %d", w.Code)
	}
}

func TestHandler_NotFound(t *testing.T) {
	app := newTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/unknown", nil)
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expect 404, got %d", w.Code)
	}
}

func TestDecode_Body(t *testing.T) {
	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(map[string]string{"name": "cpu", "type": "gauge"})
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	newTestHandler().ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("expect 201, got %d", w.Code)
	}
}
