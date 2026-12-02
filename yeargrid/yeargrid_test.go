//go:build !wasm

package yeargrid

import (
	"strings"
	"testing"
)

func TestDaysInMonth_LeapAndRegular(t *testing.T) {
	if got := DaysInMonth(2024, 2); got != 29 {
		t.Fatalf("2024 Feb = %d, want 29", got)
	}
	if got := DaysInMonth(2026, 2); got != 28 {
		t.Fatalf("2026 Feb = %d, want 28", got)
	}
	if got := DaysInMonth(2026, 4); got != 30 {
		t.Fatalf("2026 Apr = %d, want 30", got)
	}
}

func TestYearGrid_RenderMarksAndInvalidDays(t *testing.T) {
	yg := &YearGrid{
		Year:       2026,
		TodayYear:  2026,
		TodayMonth: 12,
		TodayDay:   1,
		Marks: []DayMark{
			{Month: 5, Day: 1, Label: "Día del Trabajo", Kind: KindHoliday},
			{Month: 7, Day: 15, Label: "Fumigación", Kind: KindClosure},
		},
	}
	html := yg.Render().String()
	for _, want := range []string{"2026", "yg-05-01", "yeargrid__cell-holiday", "Día del Trabajo", "yg-07-15", "yeargrid__cell-closure", "Fumigación", "yeargrid__cell-invalid", "yeargrid__today-dot"} {
		if !strings.Contains(html, want) {
			t.Fatalf("rendered HTML missing %q", want)
		}
	}
	if strings.Contains(html, "yg-02-30") || strings.Contains(html, "yg-04-31") {
		t.Fatalf("invalid dates should not render clickable buttons")
	}
}

func TestYearGrid_UnavailableDayIsBlockedWithReason(t *testing.T) {
	yg := &YearGrid{
		Year: 2026,
		Marks: []DayMark{
			{Month: 6, Day: 21, Label: "Pueblos Indígenas", Kind: KindHoliday},
			{Month: 6, Day: 21, Label: "Domingo: no se atiende", Kind: KindUnavailable},
			{Month: 6, Day: 28, Label: "Domingo: no se atiende", Kind: KindUnavailable},
		},
	}
	html := yg.Render().String()
	if strings.Contains(html, "yg-06-21") || strings.Contains(html, "yg-06-28") {
		t.Fatalf("unavailable days must not render clickable buttons")
	}
	for _, want := range []string{"yeargrid__cell-off", "Domingo: no se atiende", "Pueblos Indígenas", "aria-disabled"} {
		if !strings.Contains(html, want) {
			t.Fatalf("rendered HTML missing %q", want)
		}
	}
	if !strings.Contains(html, "yg-06-20") {
		t.Fatalf("available days must stay clickable")
	}
}
