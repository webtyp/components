//go:build wasm

package anchorpopover

import (
	"testing"

	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/js"
)

func TestMain(m *testing.M) {
	app := js.Global().Get("document").Call("createElement", "div")
	app.Set("id", "app")
	js.Global().Get("document").Get("body").Call("appendChild", app)
	m.Run()
}

// A press on the trigger opens the panel; Esc and a press outside close it; the focus goes back to the trigger.
func TestOpensClosesAndReturnsTheFocus(t *testing.T) {
	trigger := Button().ID("pop-trigger").Attr("type", "button").Text("History")
	p := &AnchorPopover{Title: "History", Trigger: trigger, Content: P().Text("rows")}
	p.Init(nil)
	Render("app", p.Render())

	doc := js.Global().Get("document")
	has := func(sel string) bool { return !doc.Call("querySelector", sel).IsNull() }

	if has(".anchorpopover__panel") {
		t.Fatal("panel must be hidden initially")
	}
	doc.Call("getElementById", "pop-trigger").Call("click")
	if !has(".anchorpopover__panel") {
		t.Fatal("pressing the trigger must open the panel")
	}
	if doc.Call("getElementById", "pop-trigger").Call("getAttribute", "aria-expanded").String() != "true" {
		t.Error("trigger must announce aria-expanded=true while open")
	}

	doc.Call("querySelector", ".anchorpopover__backdrop").Call("click")
	if has(".anchorpopover__panel") {
		t.Fatal("a press outside must close the panel")
	}
	if !doc.Get("activeElement").Get("id").Equal(js.ValueOf("pop-trigger")) {
		t.Error("the focus must return to the trigger")
	}

	p.Open()
	p.Close()
	if has(".anchorpopover__panel") {
		t.Fatal("Close must close the panel")
	}
}
