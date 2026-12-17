//go:build !wasm

package modaldialog

import (
	"testing"

	. "webtyp.com/dom"
	. "webtyp.com/fmt"
)

var (
)

func TestModal_Render(t *testing.T) {
	m := &ModalDialog{
		Title:   "My Modal",
		Content: &simpleComponent{html: "<p>Content</p>"},
	}
	m.Init(nil)
	m.visible.Set(true)

	html := m.Render().String()

	// Check main container
	if !Contains(html, "class='modaldialog'") {
		t.Error("expected modaldialog class")
	}

	// Check internal structure
	if Contains(html, "class='modaldialog__backdrop'") {
		t.Error("unexpected click-catcher backdrop: the root is the wash and the click target")
	}
	if !Contains(html, "class='modaldialog__panel'") {
		t.Error("expected content container")
	}
	if !Contains(html, "class='modaldialog__header'") {
		t.Error("expected header")
	}
	if !Contains(html, "<h2 class='modaldialog__title'>My Modal</h2>") { // H2 factory renders <h2>...</h2>
		t.Error("expected title")
	}
	if !Contains(html, "<p>Content</p>") {
		t.Error("expected content")
	}

	// Test hidden — with lazy Show, content is unmounted when not visible.
	m.visible.Set(false)
	htmlHidden := m.Render().String()
	if Contains(htmlHidden, "<h2 class='modaldialog__title'>My Modal</h2>") {
		t.Error("expected content to be unmounted when not visible")
	}
}

type simpleComponent struct {
	html string
}

func (s *simpleComponent) String() string        { return s.html }
func (s *simpleComponent) GetID() string         { return "" }
func (s *simpleComponent) SetID(id string)       {}
func (s *simpleComponent) Children() []Component { return nil }
