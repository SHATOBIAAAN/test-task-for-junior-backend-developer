package task_series

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	taskdomain "example.com/taskservice/internal/domain/task"
	seriesdomain "example.com/taskservice/internal/domain/task_series"
)

type Repository interface {
	BeginTx(ctx context.Context) (pgx.Tx, error)
	Create(ctx context.Context, tx pgx.Tx, series *seriesdomain.TaskSeries) (*seriesdomain.TaskSeries, error)
	UpdateTx(ctx context.Context, tx pgx.Tx, series *seriesdomain.TaskSeries) (*seriesdomain.TaskSeries, error)
	BulkInsertTasks(ctx context.Context, tx pgx.Tx, tasks []taskdomain.Task) error
	DeleteFutureNewTasksTx(ctx context.Context, tx pgx.Tx, seriesID int64, from time.Time) error
	GetActiveTx(ctx context.Context, tx pgx.Tx, limit int, runTime time.Time) ([]seriesdomain.TaskSeries, error)
	UpdateCursorTx(ctx context.Context, tx pgx.Tx, seriesID int64, lastGenerated time.Time) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*seriesdomain.TaskSeries, error)
}

type CreateInput struct {
	Title       string
	Description string
	Type        seriesdomain.SeriesType
	Interval    *int
	MonthDays   []int
	Dates       []time.Time
	Parity      *seriesdomain.ParityType
	StartDate   time.Time
	EndDate     *time.Time
}

type UpdateInput struct {
	Title       string
	Description string
	Type        seriesdomain.SeriesType
	Interval    *int
	MonthDays   []int
	Dates       []time.Time
	Parity      *seriesdomain.ParityType
	StartDate   time.Time
	EndDate     *time.Time
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*seriesdomain.TaskSeries, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*seriesdomain.TaskSeries, error)
	Delete(ctx context.Context, id int64) error
	Preview(ctx context.Context, input CreateInput) ([]time.Time, error)
}
