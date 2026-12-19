//go:build !wasm

package listselect_test

import (
	"strings"
	"testing"

	"webtyp.com/components/listselect"
	"webtyp.com/html"
	"webtyp.com/icons/calendar"
)

func TestZeroValueIsNormalMode(t *testing.T) {
	var m listselect.Mode
	if m.On().Get() {
		t.Error("Mode{} zero value must not be in selection mode")
	}
	if len(m.CheckedIDs([]string{"a", "b"})) != 0 {
		t.Error("Mode{} zero value must have no checked items")
	}
}

func TestToggleMarksAndUnmarks(t *testing.T) {
	var m listselect.Mode
	m.SetOn(true)

	if m.IsChecked("1") {
		t.Error("item 1 should not be checked initially")
	}

	m.Toggle("1")
	if !m.IsChecked("1") {
		t.Error("item 1 should be checked after toggle")
	}

	m.Toggle("1")
	if m.IsChecked("1") {
		t.Error("item 1 should be unchecked after second toggle")
	}
}

func TestLeavingModeClearsTheMarks(t *testing.T) {
	var m listselect.Mode
	m.SetOn(true)
	m.Toggle("1")
	m.Toggle("2")

	if !m.IsChecked("1") || !m.IsChecked("2") {
		t.Fatal("items should be checked")
	}

	m.SetOn(false)
	m.SetOn(true)

	if m.IsChecked("1") || m.IsChecked("2") {
		t.Error("leaving selection mode must clear marks")
	}
}

func TestCheckedIDsFollowTheGivenOrder(t *testing.T) {
	var m listselect.Mode
	m.SetOn(true)

	// Tap in reverse order: 3rd item, then 1st item
	m.Toggle("3")
	m.Toggle("1")

	renderOrder := []string{"1", "2", "3"}
	checked := m.CheckedIDs(renderOrder)

	if len(checked) != 2 {
		t.Fatalf("expected 2 checked items, got %d", len(checked))
	}
	if checked[0] != "1" || checked[1] != "3" {
		t.Errorf("CheckedIDs must follow render order [1, 3], got %v", checked)
	}
}

func TestOnChangeReportsTheCount(t *testing.T) {
	var m listselect.Mode
	var lastCount int
	m.OnChange = func(n int) {
		lastCount = n
	}

	m.SetOn(true)
	m.Toggle("1")
	if lastCount != 1 {
		t.Errorf("expected count 1, got %d", lastCount)
	}

	m.Toggle("2")
	if lastCount != 2 {
		t.Errorf("expected count 2, got %d", lastCount)
	}

	m.Toggle("1")
	if lastCount != 1 {
		t.Errorf("expected count 1, got %d", lastCount)
	}

	m.SetOn(false)
	if lastCount != 0 {
		t.Errorf("expected count 0 on SetOn(false), got %d", lastCount)
	}
}

func TestDangerToneDefaultsOff(t *testing.T) {
	var m listselect.Mode
	if m.Danger().Get() {
		t.Error("the danger tone must default to off")
	}
}

func TestSetDangerRoundtrip(t *testing.T) {
	var m listselect.Mode
	m.SetDanger(true)
	if !m.Danger().Get() {
		t.Error("SetDanger(true) must arm the tone")
	}
	m.SetDanger(false)
	if m.Danger().Get() {
		t.Error("SetDanger(false) must disarm the tone")
	}
}

func TestCheckAllMarksEveryIDInOrder(t *testing.T) {
	var m listselect.Mode
	m.SetOn(true)
	m.CheckAll([]string{"a", "b", "c"})
	if m.Count() != 3 {
		t.Fatalf("Count = %d, want 3", m.Count())
	}
	got := m.CheckedIDs([]string{"a", "b", "c"})
	if len(got) != 3 || got[0] != "a" || got[2] != "c" {
		t.Errorf("CheckedIDs = %v, want [a b c]", got)
	}
}

func TestClearUnmarksButStaysInSelectionMode(t *testing.T) {
	var m listselect.Mode
	m.SetOn(true)
	m.CheckAll([]string{"a", "b"})
	m.Clear()
	if m.Count() != 0 {
		t.Errorf("Clear must unmark everything, Count = %d", m.Count())
	}
	if !m.On().Get() {
		t.Errorf("Clear must NOT leave selection mode")
	}
}

func TestCheckAllOwnsItsBackingArray(t *testing.T) {
	var m listselect.Mode
	m.SetOn(true)
	src := []string{"a", "b"}
	m.CheckAll(src)
	src[0] = "MUTATED"
	if m.IsChecked("MUTATED") || !m.IsChecked("a") {
		t.Errorf("CheckAll must copy, not alias, the caller's slice")
	}
}

func TestCheckAllFiresOnChangeWithTotal(t *testing.T) {
	var m listselect.Mode
	var last int
	m.OnChange = func(n int) { last = n }
	m.SetOn(true)
	m.CheckAll([]string{"a", "b", "c"})
	if last != 3 {
		t.Errorf("OnChange got %d, want 3", last)
	}
	m.Clear()
	if last != 0 {
		t.Errorf("OnChange after Clear got %d, want 0", last)
	}
}

func TestMarkDefaultsToPencilAndHostCanChangeIt(t *testing.T) {
	var m listselect.Mode
	row := listselect.RowOf(&m, "1", "demo")
	if got := row.Check.String(); !strings.Contains(got, `#pencil`) {
		t.Errorf("default mark must be the pencil, got %s", got)
	}
	m = listselect.Mode{Mark: calendar.Ref}
	row = listselect.RowOf(&m, "1", "demo")
	if got := row.Check.String(); !strings.Contains(got, `#calendar`) || strings.Contains(got, `#pencil`) {
		t.Errorf("host mark must replace the pencil, got %s", got)
	}
}

func TestHeaderWithLeadPutsTheHostControlFirst(t *testing.T) {
	var m listselect.Mode
	lead := html.Button().Attr("name", "lead-info")
	out := listselect.HeaderWithLead(&m, func() []string { return nil }, "host", lead).String()
	i, c := strings.Index(out, "lead-info"), strings.Index(out, "host__sel-count")
	if i < 0 || c < 0 || i > c {
		t.Errorf("the lead must come before the count:\n%s", out)
	}
	if strings.Contains(out, "sel-spacer") {
		t.Errorf("a lead replaces the spacer:\n%s", out)
	}
}

func TestSelectableSkipsRowsThatCannotBeMarked(t *testing.T) {
	m := listselect.Mode{Selectable: func(id string) bool { return id != "done" }}
	m.SetOn(true)
	m.Toggle("done")
	if m.Count() != 0 {
		t.Error("a row that is not selectable must not be marked by a tap")
	}
	m.CheckAll([]string{"a", "done", "b"})
	if m.Count() != 2 || m.IsChecked("done") {
		t.Errorf("select all must skip the rows that cannot be marked, got %d", m.Count())
	}
}
