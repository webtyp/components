package listselect_test

import (
	"testing"

	"webtyp.com/components/listselect"
	"webtyp.com/widget"
)

// A marked row is Edit while nothing is armed and Danger once the danger tone is: pure state, no page.
func TestRowOfEditAndDanger(t *testing.T) {
	var m listselect.Mode
	m.SetOn(true)
	m.Toggle("b")
	r := listselect.RowOf(&m, "b", widget.Name("uitest"))
	if !r.Edit.Get() {
		t.Error("Edit must be true for the marked row without the danger tone")
	}
	if r.Danger.Get() {
		t.Error("Danger must be false for the marked row without the danger tone")
	}
	m.SetDanger(true)
	if r.Edit.Get() {
		t.Error("Edit must be false once the danger tone is armed")
	}
	if !r.Danger.Get() {
		t.Error("Danger must be true once the danger tone is armed")
	}
}
