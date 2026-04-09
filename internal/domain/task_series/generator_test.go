package task_series

import (
	"reflect"
	"testing"
	"time"
)

func date(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

func ptr[T any](v T) *T { return &v }

func TestGenerateDates_Daily(t *testing.T) {
	t.Run("every 3 days basic", func(t *testing.T) {
		s := TaskSeries{
			Type:      TypeDaily,
			Interval:  ptr(3),
			StartDate: date(2023, 10, 1),
		}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 10))
		want := []time.Time{date(2023, 10, 1), date(2023, 10, 4), date(2023, 10, 7), date(2023, 10, 10)}
		assertDates(t, got, want)
	})

	t.Run("every 1 day", func(t *testing.T) {
		s := TaskSeries{
			Type:      TypeDaily,
			Interval:  ptr(1),
			StartDate: date(2023, 10, 1),
		}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 3))
		want := []time.Time{date(2023, 10, 1), date(2023, 10, 2), date(2023, 10, 3)}
		assertDates(t, got, want)
	})

	t.Run("from middle of series — offset aligned to start", func(t *testing.T) {
		// start=Oct1, interval=3 → Oct1, Oct4, Oct7...
		// from=Oct5 → first valid date is Oct7
		s := TaskSeries{
			Type:      TypeDaily,
			Interval:  ptr(3),
			StartDate: date(2023, 10, 1),
		}
		got := GenerateDates(s, date(2023, 10, 5), date(2023, 10, 12))
		want := []time.Time{date(2023, 10, 7), date(2023, 10, 10)}
		assertDates(t, got, want)
	})

	t.Run("nil interval returns empty", func(t *testing.T) {
		s := TaskSeries{Type: TypeDaily, StartDate: date(2023, 10, 1)}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 10))
		if len(got) != 0 {
			t.Errorf("expected empty, got %v", got)
		}
	})

	t.Run("zero interval returns empty", func(t *testing.T) {
		s := TaskSeries{Type: TypeDaily, Interval: ptr(0), StartDate: date(2023, 10, 1)}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 10))
		if len(got) != 0 {
			t.Errorf("expected empty, got %v", got)
		}
	})

	t.Run("respects end_date", func(t *testing.T) {
		end := date(2023, 10, 5)
		s := TaskSeries{
			Type:      TypeDaily,
			Interval:  ptr(2),
			StartDate: date(2023, 10, 1),
			EndDate:   &end,
		}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 10))
		want := []time.Time{date(2023, 10, 1), date(2023, 10, 3), date(2023, 10, 5)}
		assertDates(t, got, want)
	})
}

func TestGenerateDates_Monthly(t *testing.T) {
	t.Run("1st and 15th of each month", func(t *testing.T) {
		s := TaskSeries{
			Type:      TypeMonthly,
			MonthDays: []int{1, 15},
			StartDate: date(2023, 10, 1),
		}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 11, 15))
		want := []time.Time{
			date(2023, 10, 1), date(2023, 10, 15),
			date(2023, 11, 1), date(2023, 11, 15),
		}
		assertDates(t, got, want)
	})

	t.Run("empty month_days returns empty", func(t *testing.T) {
		s := TaskSeries{Type: TypeMonthly, StartDate: date(2023, 10, 1)}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 31))
		if len(got) != 0 {
			t.Errorf("expected empty, got %v", got)
		}
	})

	t.Run("day 31 skipped in months without it", func(t *testing.T) {
		s := TaskSeries{
			Type:      TypeMonthly,
			MonthDays: []int{31},
			StartDate: date(2023, 10, 1),
		}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 11, 30))
		// November has no 31st — only October 31
		want := []time.Time{date(2023, 10, 31)}
		assertDates(t, got, want)
	})
}

func TestGenerateDates_EvenOdd(t *testing.T) {
	t.Run("even days only", func(t *testing.T) {
		s := TaskSeries{
			Type:      TypeEvenOdd,
			Parity:    ptr(ParityEven),
			StartDate: date(2023, 10, 1),
		}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 6))
		want := []time.Time{date(2023, 10, 2), date(2023, 10, 4), date(2023, 10, 6)}
		assertDates(t, got, want)
	})

	t.Run("odd days only", func(t *testing.T) {
		s := TaskSeries{
			Type:      TypeEvenOdd,
			Parity:    ptr(ParityOdd),
			StartDate: date(2023, 10, 1),
		}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 5))
		want := []time.Time{date(2023, 10, 1), date(2023, 10, 3), date(2023, 10, 5)}
		assertDates(t, got, want)
	})

	t.Run("nil parity returns empty", func(t *testing.T) {
		s := TaskSeries{Type: TypeEvenOdd, StartDate: date(2023, 10, 1)}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 5))
		if len(got) != 0 {
			t.Errorf("expected empty, got %v", got)
		}
	})
}

func TestGenerateDates_SpecificDates(t *testing.T) {
	t.Run("returns only dates in range", func(t *testing.T) {
		s := TaskSeries{
			Type: TypeSpecificDates,
			Dates: []time.Time{
				date(2023, 10, 5),
				date(2023, 10, 15),
				date(2023, 10, 25),
			},
			StartDate: date(2023, 10, 1),
		}
		// Cut off the 25th
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 20))
		want := []time.Time{date(2023, 10, 5), date(2023, 10, 15)}
		assertDates(t, got, want)
	})

	t.Run("time is truncated to midnight", func(t *testing.T) {
		s := TaskSeries{
			Type:      TypeSpecificDates,
			Dates:     []time.Time{time.Date(2023, 10, 5, 14, 30, 0, 0, time.UTC)},
			StartDate: date(2023, 10, 1),
		}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 10))
		want := []time.Time{date(2023, 10, 5)}
		assertDates(t, got, want)
	})

	t.Run("duplicates in input deduplicated", func(t *testing.T) {
		s := TaskSeries{
			Type:      TypeSpecificDates,
			Dates:     []time.Time{date(2023, 10, 5), date(2023, 10, 5)},
			StartDate: date(2023, 10, 1),
		}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 10))
		if len(got) != 1 {
			t.Errorf("expected 1 unique date, got %d: %v", len(got), got)
		}
	})
}

func TestGenerateDates_Bounds(t *testing.T) {
	t.Run("from after to returns empty", func(t *testing.T) {
		s := TaskSeries{Type: TypeDaily, Interval: ptr(1), StartDate: date(2023, 10, 1)}
		got := GenerateDates(s, date(2023, 10, 10), date(2023, 10, 1))
		if len(got) != 0 {
			t.Errorf("expected empty, got %v", got)
		}
	})

	t.Run("start_date after from shifts range", func(t *testing.T) {
		// StartDate=Oct10, but from=Oct1 → generation starts from Oct10
		s := TaskSeries{Type: TypeDaily, Interval: ptr(1), StartDate: date(2023, 10, 10)}
		got := GenerateDates(s, date(2023, 10, 1), date(2023, 10, 12))
		want := []time.Time{date(2023, 10, 10), date(2023, 10, 11), date(2023, 10, 12)}
		assertDates(t, got, want)
	})

	t.Run("from non-midnight is truncated correctly", func(t *testing.T) {
		s := TaskSeries{
			Type:      TypeDaily,
			Interval:  ptr(1),
			StartDate: date(2023, 10, 1),
		}
		fromWithTime := time.Date(2023, 10, 2, 15, 30, 0, 0, time.UTC)
		got := GenerateDates(s, fromWithTime, date(2023, 10, 4))
		// from truncated to Oct2, so Oct2, Oct3, Oct4
		want := []time.Time{date(2023, 10, 2), date(2023, 10, 3), date(2023, 10, 4)}
		assertDates(t, got, want)
	})
}

func assertDates(t *testing.T, got, want []time.Time) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\ngot:  %v\nwant: %v", formatDates(got), formatDates(want))
	}
}

func formatDates(dates []time.Time) []string {
	s := make([]string, len(dates))
	for i, d := range dates {
		s[i] = d.Format("2006-01-02")
	}
	return s
}
