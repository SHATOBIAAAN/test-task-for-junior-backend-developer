package worker

import (
	"context"
	"log/slog"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	seriesdomain "example.com/taskservice/internal/domain/task_series"
	seriesrepo "example.com/taskservice/internal/repository/postgres"
)

type GeneratorJob struct {
	repo   *seriesrepo.TaskSeriesRepository
	logger *slog.Logger
	ticker *time.Ticker
	done   chan bool
}

func NewGeneratorJob(repo *seriesrepo.TaskSeriesRepository, logger *slog.Logger) *GeneratorJob {
	return &GeneratorJob{
		repo:   repo,
		logger: logger,
		ticker: time.NewTicker(time.Hour), // раз в час
		done:   make(chan bool),
	}
}

func (j *GeneratorJob) Start() {
	go func() {
		for {
			select {
			case <-j.done:
				return
			case <-j.ticker.C:
				j.ProcessBatches()
			}
		}
	}()
	// Run once on startup
	go j.ProcessBatches()
}

func (j *GeneratorJob) Stop() {
	j.ticker.Stop()
	j.done <- true
}

func (j *GeneratorJob) ProcessBatches() {
	ctx := context.Background()
	j.logger.Info("starting TaskSeries generator job pass")

	runTimeCtx := time.Now().UTC()
	limitHorizon := runTimeCtx.AddDate(0, 0, 30) // Подливаем только на месяц вперед в воркере

	for {
		tx, err := j.repo.BeginTx(ctx)
		if err != nil {
			j.logger.Error("failed to begin transaction for generator job", "error", err)
			return
		}

		// Берем батч в 100 серий, эксклюзивно блокируя (SKIP LOCKED)
		seriesBatch, err := j.repo.GetActiveTx(ctx, tx, 100, runTimeCtx)
		if err != nil {
			tx.Rollback(ctx)
			j.logger.Error("failed to get active series", "error", err)
			return
		}

		if len(seriesBatch) == 0 {
			tx.Rollback(ctx)
			break
		}

		for _, series := range seriesBatch {
			from := runTimeCtx
			if series.LastGeneratedDate != nil {
				from = series.LastGeneratedDate.AddDate(0, 0, 1)
			} else if series.StartDate.After(from) {
				from = series.StartDate
			}

			// Если генерация по времени зашла за end_date, игнорируем
			if series.EndDate != nil && from.After(*series.EndDate) {
				continue
			}

			to := limitHorizon
			dates := seriesdomain.GenerateDates(series, from, to)

			if len(dates) > 0 {
				tasks := make([]taskdomain.Task, len(dates))
				for i, d := range dates {
					tasks[i] = taskdomain.Task{
						Title:       series.Title,
						Description: series.Description,
						Status:      taskdomain.StatusNew,
						TargetDate:  d,
						SeriesID:    &series.ID,
					}
				}

				if err := j.repo.BulkInsertTasks(ctx, tx, tasks); err != nil {
					j.logger.Error("failed to bulk insert tasks in job", "series_id", series.ID, "error", err)
					continue
				}
			}

			// Всегда сдвигаем курсор до 'to', так как мы проверили весь диапазон [from, to]
			if err := j.repo.UpdateCursorTx(ctx, tx, series.ID, to); err != nil {
				j.logger.Error("failed to update cursor in job", "series_id", series.ID, "error", err)
			}
		}

		if err := tx.Commit(ctx); err != nil {
			j.logger.Error("failed to commit transaction in generator job", "error", err)
		}
	}

	j.logger.Info("completed TaskSeries generator job pass")
}
