package components_test

import (
	"strings"
	"testing"

	"webtyp.com/components/countbadge"
	"webtyp.com/components/statusbutton"
	"webtyp.com/components/statusbutton/buildassets"
	. "webtyp.com/dom"
)

// The state shows in words, with its bubble, and the whole sentence is the hover text and the accessible name.
func TestStatusButtonTellsTheStateInWords(t *testing.T) {
	b := &statusbutton.StatusButton{
		Label:  NewString("Offline"),
		Detail: NewString("Offline: 2 changes saved on this device"),
		Badge:  &countbadge.CountBadge{Count: NewString("2"), Visible: NewBool(true)},
	}
	html := b.Render().String()
	for _, want := range []string{`type='button'`, ">Offline<", `aria-label='Offline: 2 changes saved on this device'`, "countbadge__badge", ">2<"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in:\n%s", want, html)
		}
	}
}

// Nothing to say, nothing shown: the stylesheet reveals the button only on the state Render binds to its Label.
func TestStatusButtonHidesWithNothingToSay(t *testing.T) {
	css := buildassets.RenderCSS().String()
	if !strings.Contains(css, `.statusbutton[data-open="true"]`) {
		t.Errorf("the stylesheet must reveal .statusbutton on data-open:\n%s", css)
	}
	if !strings.Contains(css, "position: relative") {
		t.Errorf("the button must anchor its bubble (position: relative):\n%s", css)
	}
}
