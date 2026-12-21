//go:build wasm

package segmentedcontrol_test

import (
	"testing"
	"webtyp.com/js"

	"webtyp.com/components/segmentedcontrol"
	"webtyp.com/dom"
)

func TestMain(m *testing.M) {
	doc := js.Global().Get("document")
	app := doc.Call("getElementById", "app")
	if app.IsNull() || app.IsUndefined() {
		app = doc.Call("createElement", "div")
		app.Set("id", "app")
		doc.Get("body").Call("appendChild", app)
	}
	m.Run()
}

func TestSegmentedControl_Click(t *testing.T) {
	app := js.Global().Get("document").Call("getElementById", "app")
	app.Set("innerHTML", "")

	var selected string
	comp := &segmentedcontrol.SegmentedControl{
		Options: []segmentedcontrol.Option{
			{Value: "A", Label: "A"},
			{Value: "B", Label: "B"},
		},
		Selected: "A",
		OnChange: func(val string) {
			selected = val
		},
	}
	comp.Init(nil)
	dom.Render("app", comp)

	buttons := app.Call("querySelectorAll", "button")
	if buttons.Length() < 2 {
		t.Fatalf("expected at least 2 buttons, got %d", buttons.Length())
	}

	buttons.Index(1).Call("click")
	if selected != "B" {
		t.Fatalf("expected selected to be 'B', got %q", selected)
	}
}

// A tap marks the chosen tab as selected for a screen reader too, and only that one.
func TestSegmentedControl_TappedTabSaysItIsSelected(t *testing.T) {
	app := js.Global().Get("document").Call("getElementById", "app")
	app.Set("innerHTML", "")

	comp := &segmentedcontrol.SegmentedControl{
		Options:  []segmentedcontrol.Option{{Value: "day", Label: "Day"}, {Value: "week", Label: "Week"}},
		Selected: "day",
	}
	comp.Init(nil)
	dom.Render("app", comp)

	tabs := app.Call("querySelectorAll", `[role="tab"]`)
	tabs.Index(1).Call("click")
	if got := tabs.Index(1).Call("getAttribute", "aria-selected").String(); got != "true" {
		t.Errorf("the tapped tab says so: want aria-selected=true, got %q", got)
	}
	if got := tabs.Index(0).Call("getAttribute", "aria-selected").String(); got != "false" {
		t.Errorf("the other tab is not selected: want false, got %q", got)
	}
}
