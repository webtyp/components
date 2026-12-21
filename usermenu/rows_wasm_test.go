//go:build wasm

package usermenu_test

import (
	"testing"
	"webtyp.com/js"

	"webtyp.com/components/usermenu"
	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/widget"
)

// sel is the CSS selector of a part of the menu.
func sel(p widget.Part) string { return "." + usermenu.NameUserMenu.Class(p).String() }

// A row of the menu says what it is and what it shows now; pressing it runs Choose; the one in effect is marked
// current, so a screen reader and the accent both say which it is.
func TestUserMenu_RowsChooseAndMarkTheOneInEffect(t *testing.T) {
	domtest.Mount(t, "app")
	chosen := ""
	m := &usermenu.UserMenu{Name: "Ana", Rows: []usermenu.Row{
		{Label: "General practice", Current: true, Choose: func() { chosen = "general" }},
		{Label: "Gastroscopy room", Detail: "camera + joystick", Choose: func() { chosen = "gastro" }},
	}}
	if err := dom.Render("app", m); err != nil {
		t.Fatalf("Render: %v", err)
	}
	rows := js.Global().Get("document").Call("querySelectorAll", sel(usermenu.PartRow))
	if rows.Length() != 2 {
		t.Fatalf("got %d rows, want 2", rows.Length())
	}
	if rows.Index(0).Call("getAttribute", "aria-current").String() != "true" || rows.Index(1).Call("hasAttribute", "aria-current").Bool() {
		t.Error("only the row in effect is marked current")
	}
	if got := domtest.Text(sel(usermenu.PartRowDetail)); got != "camera + joystick" {
		t.Errorf("detail = %q, want %q", got, "camera + joystick")
	}
	rows.Index(1).Call("click")
	if chosen != "gastro" {
		t.Errorf("pressing the second row chose %q, want gastro", chosen)
	}
}
