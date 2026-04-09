package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	seriesdomain "example.com/taskservice/internal/domain/task_series"
	seriesusecase "example.com/taskservice/internal/usecase/task_series"
)

type TaskSeriesHandler struct {
	usecase seriesusecase.Usecase
}

func NewTaskSeriesHandler(usecase seriesusecase.Usecase) *TaskSeriesHandler {
	return &TaskSeriesHandler{usecase: usecase}
}

type seriesMutationDTO struct {
	Title       string                   `json:"title"`
	Description string                   `json:"description"`
	Type        seriesdomain.SeriesType  `json:"type"`
	Interval    *int                     `json:"interval,omitempty"`
	MonthDays   []int                    `json:"month_days,omitempty"`
	Dates       []time.Time              `json:"dates,omitempty"`
	Parity      *seriesdomain.ParityType `json:"parity,omitempty"`
	StartDate   time.Time                `json:"start_date"`
	EndDate     *time.Time               `json:"end_date,omitempty"`
}

type seriesDTO struct {
	ID                int64                    `json:"id"`
	Title             string                   `json:"title"`
	Description       string                   `json:"description"`
	Type              seriesdomain.SeriesType  `json:"type"`
	Interval          *int                     `json:"interval,omitempty"`
	MonthDays         []int                    `json:"month_days,omitempty"`
	Dates             []time.Time              `json:"dates,omitempty"`
	Parity            *seriesdomain.ParityType `json:"parity,omitempty"`
	StartDate         time.Time                `json:"start_date"`
	EndDate           *time.Time               `json:"end_date,omitempty"`
	LastGeneratedDate *time.Time               `json:"last_generated_date,omitempty"`
	IsActive          bool                     `json:"is_active"`
	CreatedAt         time.Time                `json:"created_at"`
}

func newSeriesDTO(s *seriesdomain.TaskSeries) seriesDTO {
	return seriesDTO{
		ID:                s.ID,
		Title:             s.Title,
		Description:       s.Description,
		Type:              s.Type,
		Interval:          s.Interval,
		MonthDays:         s.MonthDays,
		Dates:             s.Dates,
		Parity:            s.Parity,
		StartDate:         s.StartDate,
		EndDate:           s.EndDate,
		LastGeneratedDate: s.LastGeneratedDate,
		IsActive:          s.IsActive,
		CreatedAt:         s.CreatedAt,
	}
}

func (h *TaskSeriesHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input seriesMutationDTO
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	ucInput := seriesusecase.CreateInput{
		Title:       input.Title,
		Description: input.Description,
		Type:        input.Type,
		Interval:    input.Interval,
		MonthDays:   input.MonthDays,
		Dates:       input.Dates,
		Parity:      input.Parity,
		StartDate:   input.StartDate,
		EndDate:     input.EndDate,
	}

	created, err := h.usecase.Create(r.Context(), ucInput)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}

	writeJSON(w, http.StatusCreated, newSeriesDTO(created))
}

func (h *TaskSeriesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid id"))
		return
	}

	err = h.usecase.Delete(r.Context(), id)
	if err != nil {
		if err.Error() == "not found" {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskSeriesHandler) Update(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid id"))
		return
	}

	var input seriesMutationDTO
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	ucInput := seriesusecase.UpdateInput{
		Title:       input.Title,
		Description: input.Description,
		Type:        input.Type,
		Interval:    input.Interval,
		MonthDays:   input.MonthDays,
		Dates:       input.Dates,
		Parity:      input.Parity,
		StartDate:   input.StartDate,
		EndDate:     input.EndDate,
	}

	updated, err := h.usecase.Update(r.Context(), id, ucInput)
	if err != nil {
		if err.Error() == "not found" {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}

	writeJSON(w, http.StatusOK, newSeriesDTO(updated))
}

func (h *TaskSeriesHandler) Preview(w http.ResponseWriter, r *http.Request) {
	var input seriesMutationDTO
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	ucInput := seriesusecase.CreateInput{
		Title:       input.Title,
		Description: input.Description,
		Type:        input.Type,
		Interval:    input.Interval,
		MonthDays:   input.MonthDays,
		Dates:       input.Dates,
		Parity:      input.Parity,
		StartDate:   input.StartDate,
		EndDate:     input.EndDate,
	}

	dates, err := h.usecase.Preview(r.Context(), ucInput)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}

	if dates == nil {
		dates = []time.Time{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"dates": dates,
	})
}
