package task_series

import (
	"time"
)

type SeriesType string

const (
	TypeDaily         SeriesType = "daily"
	TypeMonthly       SeriesType = "monthly"
	TypeSpecificDates SeriesType = "specific_dates"
	TypeEvenOdd       SeriesType = "even_odd"
)

func (t SeriesType) Valid() bool {
	switch t {
	case TypeDaily, TypeMonthly, TypeSpecificDates, TypeEvenOdd:
		return true
	default:
		return false
	}
}

type ParityType string

const (
	ParityEven ParityType = "even"
	ParityOdd  ParityType = "odd"
)

func (p ParityType) Valid() bool {
	switch p {
	case ParityEven, ParityOdd:
		return true
	default:
		return false
	}
}

type TaskSeries struct {
	ID                int64        `json:"id"`
	Title             string       `json:"title"`
	Description       string       `json:"description"`
	Type              SeriesType   `json:"type"`
	Interval          *int         `json:"interval,omitempty"`
	MonthDays         []int        `json:"month_days,omitempty"`
	Dates             []time.Time  `json:"dates,omitempty"`
	Parity            *ParityType  `json:"parity,omitempty"`
	StartDate         time.Time    `json:"start_date"`
	EndDate           *time.Time   `json:"end_date,omitempty"`
	LastGeneratedDate *time.Time   `json:"last_generated_date,omitempty"`
	IsActive          bool         `json:"is_active"`
	CreatedAt         time.Time    `json:"created_at"`
}
