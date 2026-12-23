package buildassets_test

import (
	"strings"
	"testing"

	listselectbuildassets "webtyp.com/components/listselect/buildassets"
	targetlistbuildassets "webtyp.com/components/targetlist/buildassets"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

type fakeList struct{}

func (fakeList) WidgetName() widget.Name { return "fakelist" }
func (fakeList) WidgetKind() widget.Kind { return widget.Combobox }

// ApplyRowInFlow is used by every list whose rows carry a trailing ⋮ (rowmenu).
// Without OneLine() (flex-wrap: nowrap) on the row, a long label pushes ⋮ onto
// a second line instead of wrapping the label text inside its Grow() box.
func TestApplyRowInFlowKeepsRowOnOneLine(t *testing.T) {
	s := widgetstyle.For(fakeList{}).
		Part("row", widgetstyle.Row(widgetstyle.Space2))
	listselectbuildassets.ApplyRowInFlow(s, "row")

	got := s.Stylesheet().String()
	if !strings.Contains(got, ".fakelist__row") || !strings.Contains(got, "flex-wrap: nowrap;") {
		t.Errorf("ApplyRowInFlow must pin the host row to flex-wrap: nowrap so ⋮ never wraps to a second line; got:\n%s", got)
	}
}

func TestTargetListRowPinsMenuOnOneLine(t *testing.T) {
	got := targetlistbuildassets.RenderCSS().String()
	if !strings.Contains(got, ".targetlist__row") || !strings.Contains(got, "flex-wrap: nowrap;") {
		t.Errorf("targetlist__row must emit flex-wrap: nowrap so ⋮ stays pinned while the label wraps; got:\n%s", got)
	}
}
