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

func TestWeekGrid_LeftRailIncludesNonExactBandHours(t *testing.T) {
	wg := &WeekGrid{
		Days: []Day{
			{Weekday: 1, Label: "Lun", OpenMin: 8 * 60, CloseMin: 17*60 + 30},
			{Weekday: 6, Label: "Sáb", OpenMin: 8*60 + 30, CloseMin: 12*60 + 30},
		},
		Bands: []Band{
			{ID: "b1", Day: 1, StartMin: 13 * 60, EndMin: 16*60 + 30, Label: "Marta"},
			{ID: "b2", Day: 6, StartMin: 8*60 + 30, EndMin: 12*60 + 30, Label: "Matias"},
		},
	}
	html := wg.Render().String()
	for _, want := range []string{"08:00", "08:30", "12:30", "13:00", "16:30", "17:30", `data-guide-min='990'`} {
		if !strings.Contains(html, want) {
			t.Fatalf("left hour rail / guide missing %q:\n%s", want, html)
		}
	}
	for _, unwanted := range []string{"09:30", "10:00", "14:30", "17:00"} {
		if strings.Contains(html, unwanted) {
			t.Fatalf("left hour rail should not include unused hour %q:\n%s", unwanted, html)
		}
	}
}

func TestWeekGrid_HorizontalLabelsOption(t *testing.T) {
	vert := (&WeekGrid{
		Days:  []Day{{Weekday: 1, Label: "Lun", OpenMin: 8 * 60, CloseMin: 17 * 60}},
		Bands: []Band{{ID: "b1", Day: 1, StartMin: 8 * 60, EndMin: 12 * 60, Label: "Dra. Ana"}},
	}).Render().String()
	if !strings.Contains(vert, "data-orient='vertical'") {
		t.Fatalf("default WeekGrid should use vertical labels:\n%s", vert)
	}
	horiz := (&WeekGrid{
		Days:             []Day{{Weekday: 1, Label: "Lun", OpenMin: 8 * 60, CloseMin: 17 * 60}},
		Bands:            []Band{{ID: "b1", Day: 1, StartMin: 8 * 60, EndMin: 17*60 + 30}},
		HorizontalLabels: true,
	}).Render().String()
	if !strings.Contains(horiz, "data-orient='horizontal'") {
		t.Fatalf("HorizontalLabels=true should use horizontal labels:\n%s", horiz)
	}
}

func TestWeekGrid_SelectedBandShowsTimeInfoInFloatBar(t *testing.T) {
	wg := &WeekGrid{
		Days: []Day{
			{Weekday: 1, Label: "Lun", OpenMin: 8 * 60, CloseMin: 17 * 60},
		},
		Bands: []Band{
			{ID: "b1", Day: 1, StartMin: 13 * 60, EndMin: 16*60 + 30, Label: "Marta"},
		},
		selectedID: "b1",
	}
	html := wg.Render().String()
	if !strings.Contains(html, "floatbar__info") || !strings.Contains(html, "Lun · 13:00–16:30") {
		t.Fatalf("selected band floatbar missing exact time info:\n%s", html)
	}
}

func TestWeekGrid_FloatBarShowsOnlyWiredActions(t *testing.T) {
	base := func(onEdit, onDelete func(Band)) string {
		wg := &WeekGrid{
			Days:       []Day{{Weekday: 1, Label: "Lun", OpenMin: 8 * 60, CloseMin: 17 * 60}},
			Bands:      []Band{{ID: "b1", Day: 1, StartMin: 9 * 60, EndMin: 13 * 60}},
			OnEdit:     onEdit,
			OnDelete:   onDelete,
			selectedID: "b1",
		}
		return wg.Render().String()
	}

	delOnly := base(nil, func(Band) {})
	if !strings.Contains(delOnly, `name='`+ButtonDelete+`'`) {
		t.Fatalf("expected delete button when OnDelete is wired:\n%s", delOnly)
	}
	if strings.Contains(delOnly, `name='`+ButtonEdit+`'`) {
		t.Fatalf("did not expect edit button when OnEdit is nil:\n%s", delOnly)
	}

	editOnly := base(func(Band) {}, nil)
	if !strings.Contains(editOnly, `name='`+ButtonEdit+`'`) {
		t.Fatalf("expected edit button when OnEdit is wired:\n%s", editOnly)
	}
	if strings.Contains(editOnly, `name='`+ButtonDelete+`'`) {
		t.Fatalf("did not expect delete button when OnDelete is nil:\n%s", editOnly)
	}
}
