//go:build wasm

package modaldialog

import (
	"testing"
	"time"

	. "webtyp.com/dom"
	"webtyp.com/js"
)

func TestMain(m *testing.M) {
	app := js.Global().Get("document").Call("createElement", "div")
	app.Set("id", "app")
	js.Global().Get("document").Get("body").Call("appendChild", app)
	m.Run()
}

// TestModalClickContract pins the restructure of PLAN.md Stage 4: there is no
// click-catcher sibling anymore — the root IS the wash and the click target
// (a click on it closes the dialog), and the panel stops the click from
// reaching it (interacting with the dialog never closes it). The panel wins
// by being the wash's own in-flow child, so the click model needs no stacking.
func TestModalClickContract(t *testing.T) {
	m := &ModalDialog{
		Title:   "Confirm",
		Content: NewElement("button").ID("dlg-ok").Text("OK"),
	}
	m.Init(nil)
	root := m.Render()
	Render("app", root)

	doc := js.Global().Get("document")
	visible := func() bool {
		dl := doc.Call("querySelector", ".modaldialog")
		return !dl.IsNull() && !dl.IsUndefined()
	}

	if visible() {
		t.Fatal("dialog must be hidden initially")
	}

	m.Open()
	if !visible() {
		t.Fatal("dialog must be visible after Open()")
	}

	// Clicking the wash (the root itself) closes the dialog.
	doc.Call("querySelector", ".modaldialog").Call("click")
	if visible() {
		t.Error("click on the wash must close the dialog")
	}

	// Clicking inside the panel must not close it.
	m.Open()
	doc.Call("querySelector", ".modaldialog__panel").Call("click")
	if !visible() {
		t.Error("click on the panel must not close the dialog")
	}

	// Clicking a control inside the panel must not close it either.
	m.Open()
	doc.Call("querySelector", "#dlg-ok").Call("click")
	if !visible() {
		t.Error("click on panel content must not close the dialog")
	}
	m.Close()
	time.Sleep(100 * time.Millisecond)
}

// Open shows the dialog in the browser's top layer (a <dialog> shown with showModal): nothing the page draws — a
// card's scroll fade, a transformed panel, a z-index — can clip or cover it. Esc closes it natively and the dialog
// follows (Close is not needed).
func TestModalDialog_OpensInTheTopLayer(t *testing.T) {
	m := &ModalDialog{Title: "Confirm", Content: NewElement("p").Text("sure?")}
	m.Init(nil)
	Render("app", m.Render())
	m.Open()
	dl := js.Global().Get("document").Call("querySelector", "dialog.modaldialog")
	if dl.IsNull() || !dl.Call("matches", ":modal").Bool() {
		t.Fatal("an open dialog must be a <dialog> shown modally (top layer)")
	}

	dl.Call("close") // what the browser does on Esc; its close event arrives a task later
	time.Sleep(100 * time.Millisecond)
	if m.visible.Get() {
		t.Error("a dialog the browser closed (Esc) must be closed for the component too")
	}
	m.Open()
	if !js.Global().Get("document").Call("querySelector", "dialog.modaldialog").Call("matches", ":modal").Bool() {
		t.Error("a dialog closed by Esc must open again")
	}
	m.Close()
	time.Sleep(100 * time.Millisecond)
}

// A dialog that FillsScreen takes most of the screen: what it shows is read from a distance (a check beside a
// machine), not a short question.
func TestModalDialog_FillsScreenUsesTheLargePanel(t *testing.T) {
	m := &ModalDialog{Title: "Peripherals", Content: NewElement("p").Text("check"), FillsScreen: true}
	m.Init(nil)
	Render("app", m.Render())
	m.Open()
	doc := js.Global().Get("document")
	if doc.Call("querySelector", "."+string(clsModalPanelFull)).IsNull() {
		t.Fatal("a dialog that fills the screen must draw its large panel")
	}
	if !doc.Call("querySelector", "."+string(clsModalContent)).IsNull() {
		t.Error("a dialog that fills the screen must not draw the content-sized panel")
	}
	m.Close()
	time.Sleep(100 * time.Millisecond)
}
