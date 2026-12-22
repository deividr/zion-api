package usecase

import (
	"errors"
	"testing"

	"github.com/deividr/zion-api/internal/domain"
)

func TestParseReportPeriodRejectsInvalidRanges(t *testing.T) {
	cases := map[string][2]string{
		"malformed start":    {"21/12/2026", "2026-12-27"},
		"missing end":        {"2026-12-21", ""},
		"end before start":   {"2026-12-27", "2026-12-21"},
		"longer than a year": {"2025-01-01", "2026-12-31"},
	}

	for name, period := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := parseReportPeriod(period[0], period[1]); !errors.Is(err, domain.ErrInvalidReportPeriod) {
				t.Errorf("err = %v, want ErrInvalidReportPeriod", err)
			}
		})
	}
}

func TestPreviousReportPeriodHasTheSameLengthRightBeforeIt(t *testing.T) {
	week, err := parseReportPeriod("2026-12-21", "2026-12-27")
	if err != nil {
		t.Fatal(err)
	}

	previous := previousReportPeriod(week)
	if got := previous.Start.Format(domain.ReportDateLayout) + ".." + previous.End.Format(domain.ReportDateLayout); got != "2026-12-14..2026-12-20" {
		t.Errorf("previous = %s, want 2026-12-14..2026-12-20", got)
	}

	day, _ := parseReportPeriod("2026-03-01", "2026-03-01")
	previous = previousReportPeriod(day)
	if got := previous.Start.Format(domain.ReportDateLayout) + ".." + previous.End.Format(domain.ReportDateLayout); got != "2026-02-28..2026-02-28" {
		t.Errorf("previous = %s, want 2026-02-28..2026-02-28", got)
	}
}
