package handler

import (
	"net/http"
	"time"

	"monitoralert/internal/model"
	"monitoralert/pkg/httpx"
)

func (s *Server) registerSampleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/samples", s.createSample)
	mux.HandleFunc("POST /api/samples/batch", s.batchCreateSamples)
	mux.HandleFunc("GET /api/samples", s.listSamples)
	mux.HandleFunc("GET /api/samples/{id}", s.getSample)
	mux.HandleFunc("POST /api/samples/aggregate", s.aggregateSamples)
	mux.HandleFunc("DELETE /api/samples/{id}", s.deleteSample)
}

type createSampleRequest struct {
	MetricID string            `json:"metric_id"`
	Value    float64           `json:"value"`
	Labels   map[string]string `json:"labels"`
}

func (s *Server) createSample(w http.ResponseWriter, r *http.Request) {
	var req createSampleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	samp, err := s.svc.CreateSample(model.Sample{MetricID: req.MetricID, Value: req.Value, Labels: req.Labels})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, samp)
}

type batchCreateSamplesRequest struct {
	Samples []createSampleRequest `json:"samples"`
}

func sampleBatchFromRequest(req batchCreateSamplesRequest) model.SampleBatchRequest {
	batch := model.SampleBatchRequest{Samples: make([]model.Sample, 0, len(req.Samples))}
	for _, rs := range req.Samples {
		// 复制标签，切断与请求缓冲区的引用关系，避免后续修改请求
		// 影响已转入 service 层的样本。
		batch.Samples = append(batch.Samples, model.Sample{MetricID: rs.MetricID, Value: rs.Value, Labels: model.CloneLabels(rs.Labels)})
	}
	return batch
}

func (s *Server) batchCreateSamples(w http.ResponseWriter, r *http.Request) {
	var req batchCreateSamplesRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	batch := sampleBatchFromRequest(req)
	results, err := s.svc.BatchCreateSamples(batch)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, results)
}

func (s *Server) listSamples(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SampleFilter{
		MetricID: r.URL.Query().Get("metric_id"),
	}
	if st := r.URL.Query().Get("start_time"); st != "" {
		if t, err := time.Parse(time.RFC3339, st); err == nil {
			filter.StartTime = t
		}
	}
	if et := r.URL.Query().Get("end_time"); et != "" {
		if t, err := time.Parse(time.RFC3339, et); err == nil {
			filter.EndTime = t
		}
	}
	items, total, err := s.svc.ListSamples(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSample(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	samp, err := s.svc.GetSample(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, samp)
}

type aggregateSamplesRequest struct {
	MetricID  string    `json:"metric_id"`
	Func      string    `json:"func"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

func (s *Server) aggregateSamples(w http.ResponseWriter, r *http.Request) {
	var req aggregateSamplesRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	agg, err := s.svc.AggregateSamples(model.AggregateRequest{MetricID: req.MetricID, Func: req.Func, StartTime: req.StartTime, EndTime: req.EndTime})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, agg)
}

func (s *Server) deleteSample(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteSample(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
