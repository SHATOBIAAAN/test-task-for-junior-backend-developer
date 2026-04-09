package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	seriesdomain "example.com/taskservice/internal/domain/task_series"
	"example.com/taskservice/internal/transport/http/handlers"
	"example.com/taskservice/internal/usecase/task_series"
)

// ---- Mock Usecase ----

type mockSeriesUsecase struct {
	createFn  func(ctx context.Context, input task_series.CreateInput) (*seriesdomain.TaskSeries, error)
	updateFn  func(ctx context.Context, id int64, input task_series.UpdateInput) (*seriesdomain.TaskSeries, error)
	deleteFn  func(ctx context.Context, id int64) error
	previewFn func(ctx context.Context, input task_series.CreateInput) ([]time.Time, error)
}

func (m *mockSeriesUsecase) Create(ctx context.Context, input task_series.CreateInput) (*seriesdomain.TaskSeries, error) {
	return m.createFn(ctx, input)
}

func (m *mockSeriesUsecase) Update(ctx context.Context, id int64, input task_series.UpdateInput) (*seriesdomain.TaskSeries, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, input)
	}
	return nil, nil
}

func (m *mockSeriesUsecase) Delete(ctx context.Context, id int64) error {
	return m.deleteFn(ctx, id)
}

func (m *mockSeriesUsecase) Preview(ctx context.Context, input task_series.CreateInput) ([]time.Time, error) {
	return m.previewFn(ctx, input)
}

// ---- Helpers ----

func newSeriesHandler(u task_series.Usecase) http.Handler {
	h := handlers.NewTaskSeriesHandler(u)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/task-series/preview", h.Preview)
	mux.HandleFunc("POST /api/v1/task-series", h.Create)
	return mux
}

func postJSON(t *testing.T, handler http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	return w
}

// ---- Tests: Preview Handler ----

func TestPreviewHandler_ValidDailyInput(t *testing.T) {
	u := &mockSeriesUsecase{
		previewFn: func(ctx context.Context, input task_series.CreateInput) ([]time.Time, error) {
			return []time.Time{
				time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
			}, nil
		},
	}

	handler := newSeriesHandler(u)
	body := map[string]any{
		"title":      "Test",
		"type":       "daily",
		"interval":   2,
		"start_date": "2024-01-01T00:00:00Z",
	}
	w := postJSON(t, handler, "/api/v1/task-series/preview", body)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string][]time.Time
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal("failed to decode response:", err)
	}
	if len(resp["dates"]) != 2 {
		t.Errorf("expected 2 dates, got %d", len(resp["dates"]))
	}
}

func TestPreviewHandler_InvalidJSON(t *testing.T) {
	u := &mockSeriesUsecase{}
	h := handlers.NewTaskSeriesHandler(u)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/task-series/preview", bytes.NewBufferString("not json{{{"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.Preview(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestPreviewHandler_ValidationError(t *testing.T) {
	u := &mockSeriesUsecase{
		previewFn: func(ctx context.Context, input task_series.CreateInput) ([]time.Time, error) {
			return nil, task_series.ErrInvalidInput
		},
	}

	handler := newSeriesHandler(u)
	body := map[string]any{
		"title":      "",
		"type":       "daily",
		"start_date": "2024-01-01T00:00:00Z",
	}
	w := postJSON(t, handler, "/api/v1/task-series/preview", body)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPreviewHandler_EmptyDatesReturnsArray(t *testing.T) {
	u := &mockSeriesUsecase{
		previewFn: func(ctx context.Context, input task_series.CreateInput) ([]time.Time, error) {
			return []time.Time{}, nil
		},
	}

	handler := newSeriesHandler(u)
	body := map[string]any{
		"title":      "Test",
		"type":       "daily",
		"interval":   1,
		"start_date": "2024-01-01T00:00:00Z",
	}
	w := postJSON(t, handler, "/api/v1/task-series/preview", body)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	// Ensure body has a "dates" key with an empty array (not null)
	raw := w.Body.String()
	if raw == "" {
		t.Fatal("empty response body")
	}
	var resp map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatal("invalid JSON:", err)
	}
	if string(resp["dates"]) == "null" {
		t.Error("expected [], got null for empty dates")
	}
}

// ---- Tests: Create Handler ----

func TestCreateHandler_ValidSeriesReturns201(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	interval := 1
	u := &mockSeriesUsecase{
		createFn: func(ctx context.Context, input task_series.CreateInput) (*seriesdomain.TaskSeries, error) {
			return &seriesdomain.TaskSeries{
				ID:        1,
				Title:     input.Title,
				Type:      input.Type,
				Interval:  input.Interval,
				StartDate: now,
				IsActive:  true,
				CreatedAt: now,
			}, nil
		},
	}

	handler := newSeriesHandler(u)
	body := map[string]any{
		"title":      "Daily Rounds",
		"type":       "daily",
		"interval":   interval,
		"start_date": "2024-01-01T00:00:00Z",
	}
	w := postJSON(t, handler, "/api/v1/task-series", body)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal("decode error:", err)
	}
	if resp["id"] == nil {
		t.Error("response should contain 'id'")
	}
}

func TestCreateHandler_ServiceErrorReturns422(t *testing.T) {
	u := &mockSeriesUsecase{
		createFn: func(ctx context.Context, input task_series.CreateInput) (*seriesdomain.TaskSeries, error) {
			return nil, task_series.ErrInvalidInput
		},
	}

	handler := newSeriesHandler(u)
	body := map[string]any{
		"title":      "Bad",
		"type":       "daily",
		"start_date": "2024-01-01T00:00:00Z",
		// missing interval
	}
	w := postJSON(t, handler, "/api/v1/task-series", body)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d: %s", w.Code, w.Body.String())
	}
}
