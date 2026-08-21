package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSON(t *testing.T) {
	w := httptest.NewRecorder()
	JSON(w, http.StatusOK, 0, "ok", map[string]string{"key": "value"})
	if w.Code != http.StatusOK {
		t.Errorf("expect 200, got %d", w.Code)
	}
	var resp Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Code != 0 {
		t.Errorf("expect code 0, got %d", resp.Code)
	}
	if resp.Message != "ok" {
		t.Errorf("expect message ok, got %s", resp.Message)
	}
}

func TestOK(t *testing.T) {
	w := httptest.NewRecorder()
	OK(w, "data")
	if w.Code != http.StatusOK {
		t.Errorf("expect 200, got %d", w.Code)
	}
}

func TestCreated(t *testing.T) {
	w := httptest.NewRecorder()
	Created(w, "data")
	if w.Code != http.StatusCreated {
		t.Errorf("expect 201, got %d", w.Code)
	}
}

func TestNoContent(t *testing.T) {
	w := httptest.NewRecorder()
	NoContent(w)
	if w.Code != http.StatusNoContent {
		t.Errorf("expect 204, got %d", w.Code)
	}
}

func TestBadRequest(t *testing.T) {
	w := httptest.NewRecorder()
	BadRequest(w, "bad request")
	if w.Code != http.StatusBadRequest {
		t.Errorf("expect 400, got %d", w.Code)
	}
}

func TestNotFound(t *testing.T) {
	w := httptest.NewRecorder()
	NotFound(w, "not found")
	if w.Code != http.StatusNotFound {
		t.Errorf("expect 404, got %d", w.Code)
	}
}

func TestConflict(t *testing.T) {
	w := httptest.NewRecorder()
	Conflict(w, "conflict")
	if w.Code != http.StatusConflict {
		t.Errorf("expect 409, got %d", w.Code)
	}
}

func TestInternalError(t *testing.T) {
	w := httptest.NewRecorder()
	InternalError(w, "error")
	if w.Code != http.StatusInternalServerError {
		t.Errorf("expect 500, got %d", w.Code)
	}
}

func TestDecode(t *testing.T) {
	body := `{"name":"cpu","type":"gauge"}`
	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(body))
	var dst struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if err := Decode(req, &dst); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if dst.Name != "cpu" {
		t.Errorf("expect cpu, got %s", dst.Name)
	}
}

func TestDecode_MultipleJSON(t *testing.T) {
	body := `{"name":"cpu"}{"name":"mem"}`
	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(body))
	var dst struct {
		Name string `json:"name"`
	}
	err := Decode(req, &dst)
	if err == nil {
		t.Errorf("expect error for multiple json")
	}
}

func TestDecode_InvalidJSON(t *testing.T) {
	body := `not json`
	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(body))
	var dst struct{}
	err := Decode(req, &dst)
	if err == nil {
		t.Errorf("expect error for invalid json")
	}
}

func TestDecode_LargeBody(t *testing.T) {
	var sb strings.Builder
	sb.WriteString(`{"data":"`)
	for i := 0; i < 1<<21; i++ {
		sb.WriteByte('a')
	}
	sb.WriteString(`"}`)
	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(sb.String()))
	var dst map[string]string
	err := Decode(req, &dst)
	if err == nil {
		t.Errorf("expect error for large body")
	}
}

func TestParsePagination(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test?page=2&size=50", nil)
	pp := ParsePagination(req, 20, 100)
	if pp.Page != 2 {
		t.Errorf("expect page 2, got %d", pp.Page)
	}
	if pp.Size != 50 {
		t.Errorf("expect size 50, got %d", pp.Size)
	}
}

func TestParsePagination_Defaults(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	pp := ParsePagination(req, 20, 100)
	if pp.Page != 1 {
		t.Errorf("expect page 1, got %d", pp.Page)
	}
	if pp.Size != 20 {
		t.Errorf("expect size 20, got %d", pp.Size)
	}
}

func TestParsePagination_MaxSize(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test?size=200", nil)
	pp := ParsePagination(req, 20, 100)
	if pp.Size != 100 {
		t.Errorf("expect size 100, got %d", pp.Size)
	}
}

func TestParsePagination_InvalidPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test?page=0&size=10", nil)
	pp := ParsePagination(req, 20, 100)
	if pp.Page != 1 {
		t.Errorf("expect page 1, got %d", pp.Page)
	}
}

func TestPageResult(t *testing.T) {
	pr := PageResult{
		Items: []string{"a", "b"},
		Pagination: Pagination{
			Page:  1,
			Size:  10,
			Total: 2,
		},
	}
	b, err := json.Marshal(pr)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(b), "items") {
		t.Errorf("expect items in json")
	}
}

func TestResponse(t *testing.T) {
	resp := Response{
		Code:    0,
		Message: "ok",
		Data:    map[string]int{"count": 5},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(b), "count") {
		t.Errorf("expect count in json")
	}
}

func TestDecode_EmptyBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(""))
	var dst struct{}
	err := Decode(req, &dst)
	if err == nil {
		t.Errorf("expect error for empty body")
	}
}

func TestDecode_NilBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	var dst struct{}
	err := Decode(req, &dst)
	if err == nil {
		t.Errorf("expect error for nil body")
	}
}

func TestDecode_IOError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/test", io.NopCloser(&errorReader{}))
	var dst struct{}
	err := Decode(req, &dst)
	if err == nil {
		t.Errorf("expect error for io error")
	}
}

type errorReader struct{}

func (e *errorReader) Read(p []byte) (n int, err error) {
	return 0, errors.New("read error")
}

func TestUnauthorized(t *testing.T) {
	w := httptest.NewRecorder()
	Unauthorized(w, "unauthorized")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expect 401, got %d", w.Code)
	}
}

func TestForbidden(t *testing.T) {
	w := httptest.NewRecorder()
	Forbidden(w, "forbidden")
	if w.Code != http.StatusForbidden {
		t.Errorf("expect 403, got %d", w.Code)
	}
}

func TestJSONContentType(t *testing.T) {
	w := httptest.NewRecorder()
	OK(w, nil)
	ct := w.Header().Get("Content-Type")
	if ct != "application/json; charset=utf-8" {
		t.Errorf("expect json content type, got %s", ct)
	}
}

func TestDecode_ValidArray(t *testing.T) {
	body := `[1,2,3]`
	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(body))
	var dst []int
	if err := Decode(req, &dst); err != nil {
		t.Fatalf("decode array: %v", err)
	}
	if len(dst) != 3 {
		t.Errorf("expect 3 elements, got %d", len(dst))
	}
}

func TestDecode_NestedObject(t *testing.T) {
	body := `{"user":{"name":"alice","age":30}}`
	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(body))
	var dst struct {
		User struct {
			Name string `json:"name"`
			Age  int    `json:"age"`
		} `json:"user"`
	}
	if err := Decode(req, &dst); err != nil {
		t.Fatalf("decode nested: %v", err)
	}
	if dst.User.Name != "alice" {
		t.Errorf("expect alice, got %s", dst.User.Name)
	}
}

func TestPagination_ZeroSize(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test?size=0", nil)
	pp := ParsePagination(req, 20, 100)
	if pp.Size != 20 {
		t.Errorf("expect default size 20, got %d", pp.Size)
	}
}

func TestPagination_NegativeValues(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/test?page=-1&size=-5", nil)
	pp := ParsePagination(req, 20, 100)
	if pp.Page != 1 {
		t.Errorf("expect page 1, got %d", pp.Page)
	}
	if pp.Size != 20 {
		t.Errorf("expect size 20, got %d", pp.Size)
	}
}

func TestDecode_MaxBody(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString(`{"key":"`)
	for i := 0; i < 1<<20; i++ {
		buf.WriteByte('x')
	}
	buf.WriteString(`"}`)
	req := httptest.NewRequest(http.MethodPost, "/test", &buf)
	var dst map[string]string
	err := Decode(req, &dst)
	if err == nil {
		t.Errorf("expect error for body at limit")
	}
}
