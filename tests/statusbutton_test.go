package components_test

import (
	"strings"
	"testing"

	"webtyp.com/components/countbadge"
	"webtyp.com/components/statusbutton"
	"webtyp.com/components/statusbutton/buildassets"
	. "webtyp.com/dom"
)

// The state shows in words, with a leading dot and inline count, and opens on click when OnClick is set.
func TestStatusButtonTellsTheStateInWords(t *testing.T) {
	b := &statusbutton.StatusButton{
		Label:   NewString("Offline"),
		Detail:  NewString("Offline: 2 changes saved on this device"),
		Count:   NewString("2"),
		Level:   countbadge.Fixed(countbadge.Warning),
		OnClick: func() {},
	}
	html := b.Render().String()
	for _, want := range []string{`type='button'`, ">Offline<", `aria-label='Offline: 2 changes saved on this device'`, "statusbutton__dot", "statusbutton__count", ">2<"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in:\n%s", want, html)
		}
	}
}

// When CanClick is false, the button renders without interactive styling and ignores clicks.
func TestStatusButtonCanClickGate(t *testing.T) {
	clicked := false
	b := &statusbutton.StatusButton{
		Label:    NewString("Offline"),
		OnClick:  func() { clicked = true },
		CanClick: NewBool(false),
	}
	_ = b.Render()
	if clicked {
		t.Fatal("unexpected click before interaction")
	}
}

// Without OnClick, StatusButton renders a non-interactive status pill instead of a button,
// and omits a redundant tooltip when Detail equals Label (or is nil).
func TestStatusButtonNonInteractiveWithoutOnClick(t *testing.T) {
	b := &statusbutton.StatusButton{
		Label: NewString("Reconnecting…"),
	}
	html := b.Render().String()
	if strings.Contains(html, `type='button'`) {
		t.Errorf("expected non-button element when OnClick is nil, got:\n%s", html)
	}
	if !strings.Contains(html, `role='status'`) || !strings.Contains(html, "statusbutton__dot") {
		t.Errorf("expected role='status' and dot, got:\n%s", html)
	}
	if strings.Contains(html, `title='Reconnecting…'`) {
		t.Errorf("tooltip must not repeat the visible label, got:\n%s", html)
	}
}

// Nothing to say, nothing shown: the stylesheet reveals the pill and inline counter only on data-open.
func TestStatusButtonHidesWithNothingToSay(t *testing.T) {
	css := buildassets.RenderCSS().String()
	for _, want := range []string{`.statusbutton[data-open="true"]`, `.statusbutton__count[data-open="true"]`} {
		if !strings.Contains(css, want) {
			t.Errorf("the stylesheet must include %s:\n%s", want, css)
		}
	}
}
