package task_series

import (
	"context"
	"errors"
	"fmt"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	seriesdomain "example.com/taskservice/internal/domain/task_series"
)

const MaxGenerateDays = 90

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*seriesdomain.TaskSeries, error) {
	if err := validateCreateInput(input); err != nil {
		return nil, err
	}

	series := &seriesdomain.TaskSeries{
		Title:       input.Title,
		Description: input.Description,
		Type:        input.Type,
		Interval:    input.Interval,
		MonthDays:   input.MonthDays,
		Dates:       input.Dates,
		Parity:      input.Parity,
		StartDate:   truncateToMidnight(input.StartDate),
		IsActive:    true,
		CreatedAt:   time.Now().UTC(),
	}

	if input.EndDate != nil {
		ed := truncateToMidnight(*input.EndDate)
		series.EndDate = &ed
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	created, err := s.repo.Create(ctx, tx, series)
	if err != nil {
		return nil, err
	}

	// Генерация первых задач
	limitDate := created.StartDate.AddDate(0, 0, MaxGenerateDays)
	dates := seriesdomain.GenerateDates(*created, created.StartDate, limitDate)

	if len(dates) > 0 {
		tasks := make([]taskdomain.Task, len(dates))
		for i, d := range dates {
			tasks[i] = taskdomain.Task{
				Title:       created.Title,
				Description: created.Description,
				Status:      taskdomain.StatusNew,
				TargetDate:  d,
				SeriesID:    &created.ID,
			}
		}
		if err := s.repo.BulkInsertTasks(ctx, tx, tasks); err != nil {
			return nil, fmt.Errorf("bulk insert error: %w", err)
		}

		// Update cursor
		created.LastGeneratedDate = &dates[len(dates)-1]
		if err := s.repo.UpdateCursorTx(ctx, tx, created.ID, *created.LastGeneratedDate); err != nil {
			return nil, err
		}
	} else {
		// Update cursor beyond limit even if empty to prevent infinite loops
		created.LastGeneratedDate = &limitDate
		if err := s.repo.UpdateCursorTx(ctx, tx, created.ID, *created.LastGeneratedDate); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// Update — обновляет правила серии.
// Стратегия: сохраняем задачи в статусе in_progress/done, удаляем только будущие new-задачи,
// перегенерируем их по новым правилам.
func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*seriesdomain.TaskSeries, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	// Validate via shared logic (reuse CreateInput validation)
	ci := CreateInput{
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
	if err := validateCreateInput(ci); err != nil {
		return nil, err
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !existing.IsActive {
		return nil, fmt.Errorf("%w: series is inactive", ErrInvalidInput)
	}

	// Build updated series model
	updated := &seriesdomain.TaskSeries{
		ID:          existing.ID,
		Title:       input.Title,
		Description: input.Description,
		Type:        input.Type,
		Interval:    input.Interval,
		MonthDays:   input.MonthDays,
		Dates:       input.Dates,
		Parity:      input.Parity,
		StartDate:   truncateToMidnight(input.StartDate),
		IsActive:    true,
		CreatedAt:   existing.CreatedAt,
	}
	if input.EndDate != nil {
		ed := truncateToMidnight(*input.EndDate)
		updated.EndDate = &ed
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// 1. Persist updated rules
	result, err := s.repo.UpdateTx(ctx, tx, updated)
	if err != nil {
		return nil, err
	}

	// 2. Delete future tasks with status 'new' — preserve in_progress & done
	now := truncateToMidnight(time.Now().UTC())
	if err := s.repo.DeleteFutureNewTasksTx(ctx, tx, id, now); err != nil {
		return nil, err
	}

	// 3. Regenerate tasks from today with new rules
	limitDate := now.AddDate(0, 0, MaxGenerateDays)
	dates := seriesdomain.GenerateDates(*result, now, limitDate)

	if len(dates) > 0 {
		tasks := make([]taskdomain.Task, len(dates))
		for i, d := range dates {
			tasks[i] = taskdomain.Task{
				Title:       result.Title,
				Description: result.Description,
				Status:      taskdomain.StatusNew,
				TargetDate:  d,
				SeriesID:    &result.ID,
			}
		}
		if err := s.repo.BulkInsertTasks(ctx, tx, tasks); err != nil {
			return nil, fmt.Errorf("bulk insert error: %w", err)
		}
		result.LastGeneratedDate = &dates[len(dates)-1]
		if err := s.repo.UpdateCursorTx(ctx, tx, result.ID, *result.LastGeneratedDate); err != nil {
			return nil, err
		}
	} else {
		result.LastGeneratedDate = &limitDate
		if err := s.repo.UpdateCursorTx(ctx, tx, result.ID, limitDate); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return result, nil
}

func (s *Service) Preview(ctx context.Context, input CreateInput) ([]time.Time, error) {
	if err := validateCreateInput(input); err != nil {
		return nil, err
	}

	series := &seriesdomain.TaskSeries{
		Type:      input.Type,
		Interval:  input.Interval,
		MonthDays: input.MonthDays,
		Dates:     input.Dates,
		Parity:    input.Parity,
		StartDate: truncateToMidnight(input.StartDate),
	}

	if input.EndDate != nil {
		ed := truncateToMidnight(*input.EndDate)
		series.EndDate = &ed
	}

	limitDate := series.StartDate.AddDate(0, 0, MaxGenerateDays)
	dates := seriesdomain.GenerateDates(*series, series.StartDate, limitDate)
	
	// Max limit response payload length for preview
	if len(dates) > 100 {
		dates = dates[:100] 
	}
	
	return dates, nil
}

func validateCreateInput(input CreateInput) error {
	if input.Title == "" {
		return errors.New("title is required")
	}

	if !input.Type.Valid() {
		return errors.New("invalid series type")
	}

	if input.EndDate != nil && input.EndDate.Before(input.StartDate) {
		return errors.New("end date cannot be before start date")
	}

	switch input.Type {
	case seriesdomain.TypeDaily:
		if input.Interval == nil || *input.Interval <= 0 {
			return errors.New("interval must be positive for daily repetition")
		}
	case seriesdomain.TypeMonthly:
		if len(input.MonthDays) == 0 {
			return errors.New("month_days required for monthly repetition")
		}
		if len(input.MonthDays) > 31 {
			return errors.New("cannot have more than 31 month_days")
		}
	case seriesdomain.TypeSpecificDates:
		if len(input.Dates) == 0 {
			return errors.New("dates required for specific_dates repetition")
		}
		if len(input.Dates) > 100 {
			return errors.New("cannot have more than 100 specific dates")
		}
	case seriesdomain.TypeEvenOdd:
		if input.Parity == nil || !input.Parity.Valid() {
			return errors.New("parity must be 'even' or 'odd'")
		}
	}

	return nil
}

func truncateToMidnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
