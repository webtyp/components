//go:build !wasm

package pagedots

import (
	"strings"
	"testing"
)

func TestPageDots_HidesSinglePageAndMarksActive(t *testing.T) {
	single := &PageDots{Pages: []string{"Only one"}}
	if got := single.Render(); got != nil {
		t.Fatalf("expected nil for single page, got %v", got)
	}

	dots := &PageDots{
		Pages:  []string{"Floor 1", "Floor 2", "Floor 3"},
		Active: 1,
	}
	el := dots.Render()
	if el == nil {
		t.Fatal("expected element for 3 pages")
	}
	kids := el.Children()
	if len(kids) != 3 {
		t.Fatalf("expected 3 dot buttons, got %d", len(kids))
	}
	out := el.String()
	if !strings.Contains(out, "aria-label='Floor 2'") || !strings.Contains(out, "aria-current='true'") {
		t.Errorf("expected active dot with aria-label and aria-current, got:\n%s", out)
	}
	if !strings.Contains(out, "data-selected") {
		t.Errorf("expected active dot to carry data-selected, got:\n%s", out)
	}
}
