package sidedrawer_test

import (
	"strings"
	"testing"

	"webtyp.com/components/sidedrawer"
	"webtyp.com/dom"
	"webtyp.com/html"
)

type stubComp struct{ text string }

func (s *stubComp) String() string            { return "<div>" + s.text + "</div>" }
func (s *stubComp) GetID() string             { return "" }
func (s *stubComp) SetID(string)              {}
func (s *stubComp) Children() []dom.Component { return nil }

func TestSideDrawer_ToggleAndAriaContract(t *testing.T) {
	open := dom.NewBool(false)
	d := &sidedrawer.SideDrawer{
		Stage:    html.Div().Text("Live canvas"),
		Drawer:   html.Div().Text("Editor body"),
		TabLabel: "Edit",
		Open:     open,
	}

	el := d.Render()
	out := el.String()
	if !strings.Contains(out, "Live canvas") || !strings.Contains(out, "Editor body") {
		t.Fatalf("expected stage and drawer content, got %q", out)
	}
	if !strings.Contains(out, "aria-expanded='false'") {
		t.Fatalf("closed drawer must report aria-expanded='false', got %q", out)
	}
	if !strings.Contains(out, "aria-controls='") {
		t.Fatalf("toggle button must point aria-controls at minted panel id, got %q", out)
	}

	d.Show()
	if !open.Get() {
		t.Fatal("Show must set Open signal to true")
	}
	outOpen := el.String()
	if !strings.Contains(outOpen, "aria-expanded='true'") || !strings.Contains(outOpen, "data-open='true'") {
		t.Fatalf("open drawer must emit aria-expanded='true' and data-open='true', got %q", outOpen)
	}

	d.Hide()
	if open.Get() {
		t.Fatal("Hide must set Open signal to false")
	}
}

func TestSideDrawer_RendersRepeatedlyWithDefaultSignal(t *testing.T) {
	d := &sidedrawer.SideDrawer{
		Stage:  &stubComp{text: "Canvas"},
		Drawer: &stubComp{text: "Controls"},
	}
	first := d.Render().String()
	second := d.Render().String()
	if first == "" || second == "" {
		t.Fatal("Render must produce markup on repeated calls")
	}
}
