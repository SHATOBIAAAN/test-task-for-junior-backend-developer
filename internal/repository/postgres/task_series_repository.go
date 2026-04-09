package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
	seriesdomain "example.com/taskservice/internal/domain/task_series"
)

type TaskSeriesRepository struct {
	pool *pgxpool.Pool
}

func NewTaskSeriesRepository(pool *pgxpool.Pool) *TaskSeriesRepository {
	return &TaskSeriesRepository{pool: pool}
}

func (r *TaskSeriesRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}

func (r *TaskSeriesRepository) Create(ctx context.Context, tx pgx.Tx, series *seriesdomain.TaskSeries) (*seriesdomain.TaskSeries, error) {
	const query = `
		INSERT INTO task_series (
			title, description, type, interval, month_days, dates,
			parity, start_date, end_date, last_generated_date, is_active, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		) RETURNING id
	`

	var id int64
	err := tx.QueryRow(ctx, query,
		series.Title, series.Description, series.Type, series.Interval, series.MonthDays,
		series.Dates, series.Parity, series.StartDate, series.EndDate,
		series.LastGeneratedDate, series.IsActive, series.CreatedAt,
	).Scan(&id)

	if err != nil {
		return nil, err
	}

	series.ID = id
	return series, nil
}

func (r *TaskSeriesRepository) BulkInsertTasks(ctx context.Context, tx pgx.Tx, tasks []taskdomain.Task) error {
	if len(tasks) == 0 {
		return nil
	}

	titles := make([]string, len(tasks))
	descriptions := make([]string, len(tasks))
	statuses := make([]string, len(tasks))
	seriesIDs := make([]int64, len(tasks))
	targetDates := make([]any, len(tasks)) // pgx handle dates better as time.Time or any

	for i, t := range tasks {
		titles[i] = t.Title
		descriptions[i] = t.Description
		statuses[i] = string(t.Status)
		if t.SeriesID != nil {
			seriesIDs[i] = *t.SeriesID
		}
		targetDates[i] = t.TargetDate
	}

	const query = `
		INSERT INTO tasks (title, description, status, series_id, target_date)
		SELECT * FROM UNNEST($1::text[], $2::text[], $3::text[], $4::bigint[], $5::date[])
		ON CONFLICT (series_id, target_date) DO NOTHING
	`

	_, err := tx.Exec(ctx, query, titles, descriptions, statuses, seriesIDs, targetDates)
	return err
}

func (r *TaskSeriesRepository) UpdateTx(ctx context.Context, tx pgx.Tx, series *seriesdomain.TaskSeries) (*seriesdomain.TaskSeries, error) {
	const query = `
		UPDATE task_series
		SET title = $1, description = $2, type = $3, interval = $4, month_days = $5,
		    dates = $6, parity = $7, start_date = $8, end_date = $9
		WHERE id = $10
		RETURNING id, title, description, type, interval, month_days, dates,
		          parity, start_date, end_date, last_generated_date, is_active, created_at
	`

	var s seriesdomain.TaskSeries
	err := tx.QueryRow(ctx, query,
		series.Title, series.Description, series.Type, series.Interval, series.MonthDays,
		series.Dates, series.Parity, series.StartDate, series.EndDate, series.ID,
	).Scan(
		&s.ID, &s.Title, &s.Description, &s.Type, &s.Interval, &s.MonthDays, &s.Dates,
		&s.Parity, &s.StartDate, &s.EndDate, &s.LastGeneratedDate, &s.IsActive, &s.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// DeleteFutureNewTasksTx удаляет будущие задачи серии со статусом 'new'.
// Задачи в статусе in_progress и done — сохраняются.
func (r *TaskSeriesRepository) DeleteFutureNewTasksTx(ctx context.Context, tx pgx.Tx, seriesID int64, from time.Time) error {
	const query = `
		DELETE FROM tasks
		WHERE series_id = $1
		  AND target_date >= $2
		  AND status = 'new'
	`
	_, err := tx.Exec(ctx, query, seriesID, from)
	return err
}

func (r *TaskSeriesRepository) GetActiveTx(ctx context.Context, tx pgx.Tx, limit int, runTime time.Time) ([]seriesdomain.TaskSeries, error) {
	const query = `
		SELECT id, title, description, type, interval, month_days, dates,
			   parity, start_date, end_date, last_generated_date, is_active, created_at
		FROM task_series
		WHERE is_active = true 
		  AND (last_generated_date IS NULL OR last_generated_date < $1)
		FOR UPDATE SKIP LOCKED LIMIT $2
	`

	rows, err := tx.Query(ctx, query, runTime, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []seriesdomain.TaskSeries
	for rows.Next() {
		var s seriesdomain.TaskSeries
		err := rows.Scan(
			&s.ID, &s.Title, &s.Description, &s.Type, &s.Interval, &s.MonthDays, &s.Dates,
			&s.Parity, &s.StartDate, &s.EndDate, &s.LastGeneratedDate, &s.IsActive, &s.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, s)
	}

	return result, rows.Err()
}

func (r *TaskSeriesRepository) UpdateCursor(ctx context.Context, seriesID int64, lastGenerated time.Time) error {
	const query = `UPDATE task_series SET last_generated_date = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, lastGenerated, seriesID)
	return err
}

func (r *TaskSeriesRepository) UpdateCursorTx(ctx context.Context, tx pgx.Tx, seriesID int64, lastGenerated time.Time) error {
	const query = `UPDATE task_series SET last_generated_date = $1 WHERE id = $2`
	_, err := tx.Exec(ctx, query, lastGenerated, seriesID)
	return err
}

func (r *TaskSeriesRepository) Delete(ctx context.Context, id int64) error {
	const query = `UPDATE task_series SET is_active = false WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("not found")
	}
	return nil
}

func (r *TaskSeriesRepository) GetByID(ctx context.Context, id int64) (*seriesdomain.TaskSeries, error) {
	const query = `
		SELECT id, title, description, type, interval, month_days, dates,
			   parity, start_date, end_date, last_generated_date, is_active, created_at
		FROM task_series
		WHERE id = $1
	`

	var s seriesdomain.TaskSeries
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.Title, &s.Description, &s.Type, &s.Interval, &s.MonthDays, &s.Dates,
		&s.Parity, &s.StartDate, &s.EndDate, &s.LastGeneratedDate, &s.IsActive, &s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("not found")
		}
		return nil, err
	}
	return &s, nil
}
