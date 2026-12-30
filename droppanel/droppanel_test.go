package droppanel

import (
	"strings"
	"testing"

	. "webtyp.com/dom"
	. "webtyp.com/html"
)

var _ Component = (*DropPanel)(nil)

// The panel is the popover of its control, in the top layer: a modal would take the person out of the row they pressed.
func TestRender_HangsFromItsControl(t *testing.T) {
	trigger := Button().Text("Waiting")
	html := strings.ReplaceAll((&DropPanel{Title: "Changes", Trigger: trigger, Content: P().Text("line")}).Render().String(), "'", `"`)
	for _, want := range []string{`popover="auto"`, `popovertarget="`, "Changes", "line"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q\ngot: %s", want, html)
		}
	}
	if strings.Contains(html, "<dialog") {
		t.Errorf("it must not be a modal dialog\ngot: %s", html)
	}
}
