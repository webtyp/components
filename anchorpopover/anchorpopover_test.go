package anchorpopover

import (
	"testing"

	. "webtyp.com/dom"
	. "webtyp.com/html"
)

var _ Component = (*AnchorPopover)(nil)

func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil || r.(string) != want {
			t.Errorf("want panic %q, got %v", want, r)
		}
	}()
	f()
}

func TestRenderRequiresTriggerAndContent(t *testing.T) {
	mustPanic(t, "anchorpopover: Trigger is required", func() {
		p := &AnchorPopover{Content: P()}
		p.Init(nil)
		p.Render()
	})
	mustPanic(t, "anchorpopover: Content is required", func() {
		p := &AnchorPopover{Trigger: Button()}
		p.Init(nil)
		p.Render()
	})
}

func TestOpenCloseToggleKeepTheState(t *testing.T) {
	p := &AnchorPopover{Title: "History", Trigger: Button(), Content: P()}
	p.Init(nil)
	p.Render()
	if p.IsOpen() {
		t.Fatal("starts closed")
	}
	p.Open()
	if !p.IsOpen() {
		t.Fatal("Open must open")
	}
	p.Toggle()
	if p.IsOpen() {
		t.Fatal("Toggle on an open panel must close it")
	}
	p.Toggle()
	if !p.IsOpen() {
		t.Fatal("Toggle on a closed panel must open it")
	}
	p.Close()
	p.Close() // closing twice is harmless
	if p.IsOpen() {
		t.Fatal("Close must close")
	}
}
