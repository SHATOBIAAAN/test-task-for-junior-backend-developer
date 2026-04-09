package task_series

import (
	"sort"
	"time"
)

// GenerateDates вычисляет точные даты будущих задач (без дубликатов и отсортировано).
// Функция не зависит от БД.
func GenerateDates(series TaskSeries, from, to time.Time) []time.Time {
	fromStr := truncateToMidnight(from)
	toStr := truncateToMidnight(to)
	start := truncateToMidnight(series.StartDate)

	if start.After(fromStr) {
		fromStr = start
	}

	if series.EndDate != nil {
		end := truncateToMidnight(*series.EndDate)
		if toStr.After(end) {
			toStr = end
		}
	}

	if fromStr.After(toStr) {
		return []time.Time{}
	}

	// Храним в map для дедупликации
	datesSet := make(map[int64]time.Time)

	switch series.Type {
	case TypeDaily:
		if series.Interval == nil || *series.Interval <= 0 {
			break
		}
		interval := *series.Interval

		// Находим первую валидную дату >= fromStr
		daysDiff := int(fromStr.Sub(start).Hours() / 24)
		if daysDiff < 0 {
			daysDiff = 0
		}
		
		remainder := daysDiff % interval
		var current time.Time
		if remainder == 0 {
			current = fromStr
		} else {
			current = fromStr.AddDate(0, 0, interval-remainder)
		}

		for !current.After(toStr) {
			datesSet[current.Unix()] = current
			current = current.AddDate(0, 0, interval)
		}

	case TypeMonthly:
		if len(series.MonthDays) == 0 {
			break
		}
		// Перебираем все дни от from до to
		current := fromStr
		for !current.After(toStr) {
			day := current.Day()
			for _, md := range series.MonthDays {
				if day == md {
					datesSet[current.Unix()] = current
					break
				}
			}
			current = current.AddDate(0, 0, 1)
		}

	case TypeEvenOdd:
		if series.Parity == nil {
			break
		}
		parity := *series.Parity
		current := fromStr
		for !current.After(toStr) {
			day := current.Day()
			isEven := day%2 == 0
			if (parity == ParityEven && isEven) || (parity == ParityOdd && !isEven) {
				datesSet[current.Unix()] = current
			}
			current = current.AddDate(0, 0, 1)
		}

	case TypeSpecificDates:
		for _, d := range series.Dates {
			dt := truncateToMidnight(d)
			if !dt.Before(fromStr) && !dt.After(toStr) {
				datesSet[dt.Unix()] = dt
			}
		}
	}

	// Сбор и сортировка
	var result []time.Time
	for _, v := range datesSet {
		result = append(result, v)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Before(result[j])
	})

	return result
}

func truncateToMidnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
