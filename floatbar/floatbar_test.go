//go:build !wasm

package floatbar

import (
	"strings"
	"testing"
)

func TestFloatBar_ActionsAndStatus(t *testing.T) {
	fb := &FloatBar{
		Actions: []Action{
			{Name: "move", Label: "Move", Active: true},
			{Name: "delete", Label: "Delete"},
		},
	}
	html := fb.Render().String()
	if !strings.Contains(html, "role='toolbar'") && !strings.Contains(html, `role="toolbar"`) {
		t.Fatalf("expected toolbar role, got: %s", html)
	}
	if !strings.Contains(html, "floatbar__action-active") || !strings.Contains(html, "move") {
		t.Fatalf("expected active move button, got: %s", html)
	}

	statusBar := &FloatBar{Status: "Lun · 09:30–12:00"}
	sHTML := statusBar.Render().String()
	if !strings.Contains(sHTML, "Lun · 09:30–12:00") || !strings.Contains(sHTML, "floatbar__status") {
		t.Fatalf("expected status readout, got: %s", sHTML)
	}

	infoBar := &FloatBar{
		Info: "Lun · 13:00–16:30",
		Actions: []Action{
			{Name: "edit", Label: "Edit"},
		},
	}
	iHTML := infoBar.Render().String()
	if !strings.Contains(iHTML, "floatbar__info") || !strings.Contains(iHTML, "Lun · 13:00–16:30") || !strings.Contains(iHTML, "edit") {
		t.Fatalf("expected info readout alongside actions, got: %s", iHTML)
	}
}
