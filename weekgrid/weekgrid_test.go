//go:build !wasm

package weekgrid

import (
	"strings"
	"testing"
)

func TestLayoutDay_SequentialMorningUsesFullWidth(t *testing.T) {
	bands := []Band{
		{ID: "a", Day: 1, StartMin: 8 * 60, EndMin: 10*60 + 30},
		{ID: "b", Day: 1, StartMin: 10*60 + 30, EndMin: 13 * 60},
	}
	lanes := LayoutDay(bands)
	if lanes[0].Count != 1 || lanes[1].Count != 1 {
		t.Fatalf("sequential bands should each use full width (Count=1), got %+v", lanes)
	}
}

func TestLayoutDay_OverlappingBandsSplitSideBySide(t *testing.T) {
	bands := []Band{
		{ID: "a", Day: 3, StartMin: 14 * 60, EndMin: 17*60 + 30, Conflict: true},
		{ID: "b", Day: 3, StartMin: 15*60 + 30, EndMin: 18 * 60, Conflict: true},
	}
	lanes := LayoutDay(bands)
	if lanes[0].Count != 2 || lanes[1].Count != 2 || lanes[0].Index == lanes[1].Index {
		t.Fatalf("overlapping bands should split into 2 distinct lanes, got %+v", lanes)
	}
}

func TestSnapMin(t *testing.T) {
	if got := SnapMin(9*60+14, 30); got != 9*60 {
		t.Fatalf("SnapMin(9:14, 30) = %d, want 540", got)
	}
	if got := SnapMin(9*60+15, 30); got != 9*60+30 {
		t.Fatalf("SnapMin(9:15, 30) = %d, want 570", got)
	}
}

func TestWeekGrid_RenderIncludesDaysAndBands(t *testing.T) {
	wg := &WeekGrid{
		Days: []Day{
			{Weekday: 1, Label: "Lun", OpenMin: 8 * 60, CloseMin: 18 * 60},
			{Weekday: 2, Label: "Mar", OpenMin: 8 * 60, CloseMin: 18 * 60},
		},
		Bands: []Band{
			{ID: "s1", Day: 1, StartMin: 9 * 60, EndMin: 12 * 60, Label: "Dra. Ana"},
			{ID: "s2", Day: 2, StartMin: 10 * 60, EndMin: 13 * 60}, // sin nombre: muestra rango horario
		},
		BandButtonName: "room-edit-shift",
	}
	html := wg.Render().String()
	for _, want := range []string{"Lun", "Mar", "Dra. Ana", "10:00–13:00", "room-edit-shift"} {
		if !strings.Contains(html, want) {
			t.Fatalf("rendered HTML missing %q:\n%s", want, html)
		}
	}
}
