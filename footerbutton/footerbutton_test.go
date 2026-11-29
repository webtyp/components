//go:build !wasm

package footerbutton

import (
	"strings"
	"testing"

	"webtyp.com/icons/undo"
)

func TestFooterButton_BoxesIconAndAppliesVariant(t *testing.T) {
	b := &FooterButton{
		Icon:    undo.Ref,
		Name:    "back",
		Label:   "Back",
		Variant: Back,
	}
	out := b.Render().String()
	if !strings.Contains(out, "footerbutton__back") {
		t.Errorf("expected back variant class, got:\n%s", out)
	}
	if !strings.Contains(out, "footerbutton__icon") {
		t.Errorf("expected boxed icon class, got:\n%s", out)
	}
	if !strings.Contains(out, "aria-label='Back'") {
		t.Errorf("expected aria-label, got:\n%s", out)
	}
}
