---
PLAN: "feat: statusbutton — a state of the app in words, with a bubble, that opens what explains it"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Local execution:** when the delivery check passes, mark it 🟢 local in the F3b row of
> `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` and stop. Never push, tag or publish (skill `master-plan`
> «Local execution»). `components` has local work of other waves (`calendarslider`…): keep it; the wasm pass of
> `gotest` is already blocked by `calendarslider/web/client.go`, the native pass must stay ✅.

# components — StatusButton (offline-first F3b, part 2 of 4)

Master: `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` (D6, D9, D12). Before: `view/docs/PLAN_SYNC_STATUS.md`.
Next: `layout/docs/PLAN_SYNC_STATUS.md` uses it in the chassis' header.

## Why

- **D6/D9** The chassis shows this device's offline state as a bubble: amber while changes wait on the device, red
  when the server refused one; tapping it opens the tray. **D9** asks for the state in words beside the bubble, on
  hover and for screen readers («Offline since 10:42: 2 changes saved on this device»). No component draws a button
  with words, a bubble on its corner and nothing to show when all is well. `dbsync/ui` had one (deleted in F1b, it
  imported `components` from a data library).
- Skill `components`: two words — `StatusButton`; its sibling `ActionButton` does something, this one tells a state.

## Design gate

1. **Prior art:** `countbadge` (the bubble, an Anchor host), `actionbutton` (a button), the deleted `dbsync/ui`
   indicator.
2. **Novice-name test:** `statusbutton.StatusButton{Label, Detail, Badge, OnClick}`.
3. **Complexity ledger:** +1 package, 1 struct, 4 fields, 1 part.
4. **Where it belongs:** generic UI: `components`. It knows nothing of sync.
5. **What it deletes:** nothing.

## Stage 1 — the component (apply exactly)

New `statusbutton/statusbutton.go`:

```go
package statusbutton

import (
	"webtyp.com/components/countbadge"
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/widget"
)

// NameStatusButton is the widget name for statusbutton.
const NameStatusButton = widget.Name("statusbutton")

// PartLabel is the state in words, beside the bubble.
const PartLabel = widget.Part("label")

var (
	clsRoot  = NameStatusButton.Root()
	clsLabel = NameStatusButton.Class(PartLabel)
)

// StatusButton tells a state of the app in words, with a bubble on its top-end corner, and opens what explains it.
// It shows only while there is something to say: an empty Label hides it.
//
//	&statusbutton.StatusButton{Label: words, Detail: sentence, Badge: &countbadge.CountBadge{…}, OnClick: tray.Open}
type StatusButton struct {
	Element
	Label   *SignalString          // the state in a few words («Offline since 10:42»); "" hides the button. Required.
	Detail  *SignalString          // the whole state in a sentence: hover text and what a screen reader says; nil = Label
	Badge   *countbadge.CountBadge // the bubble; nil = none
	OnClick func()                 // nil = the button only tells
}

func (b *StatusButton) WidgetName() widget.Name { return NameStatusButton }
func (b *StatusButton) WidgetKind() widget.Kind { return widget.Disclosure }

func (b *StatusButton) Render() *Element {
	detail := b.Detail
	if detail == nil {
		detail = b.Label
	}
	btn := Button().Set(clsRoot.AsAttr()).Attr("type", "button").
		BindAttr("title", detail).
		BindAttr("aria-label", detail).
		BindStateFunc(widget.Open, func() bool { return b.Label.Get() != "" }).
		Child(Span().Set(clsLabel.AsAttr()).BindText(b.Label))
	if b.Badge != nil {
		btn.Child(b.Badge)
	}
	if b.OnClick != nil {
		btn.OnClick(func(Event) { b.OnClick() })
	}
	return btn
}
```

New `statusbutton/buildassets/css.go` (no build tag: the folder keeps it out of the page, skill `components`):

```go
package buildassets

import (
	"webtyp.com/components/statusbutton"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS: a quiet button (the state is not an action) that hosts the bubble on its corner, hidden while there is
// nothing to say.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&statusbutton.StatusButton{}).
		Root(widgetstyle.Button(widgetstyle.Secondary), widgetstyle.Anchor(), widgetstyle.RevealedBy(widget.Open)).
		Part(statusbutton.PartLabel, widgetstyle.FontSize(widgetstyle.TextSm)).
		Stylesheet()
}
```

If `widgetstyle.Validate` refuses `Button` with `Anchor` on one rule, that is a defect of `widgetstyle` (skill
`widget-styling`): stop and report it; never hand-compose the CSS.

`conformance_test.go`, all three registrations (skill `components`): the imports
`"webtyp.com/components/statusbutton"` and `statusbuttonbuildassets "webtyp.com/components/statusbutton/buildassets"`
(alphabetical), `buildAssetsCSS(statusbuttonbuildassets.RenderCSS),` in the `RenderCSS()` slice, and
`"statusbutton": &statusbutton.StatusButton{},` in `TestKindAllowsEveryState`.

`statusbutton/README.md`: what it is (the struct comment), the example, and «it knows nothing of what the state is».

## Stage 2 — tests

New `tests/statusbutton_test.go`:

```go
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
	for _, want := range []string{`type="button"`, ">Offline<", `aria-label="Offline: 2 changes saved on this device"`, "countbadge__badge", ">2<"} {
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
```

(`String()` is in `dom/element.go`, untagged: the test runs natively and in the browser pass alike.)

## Delivery check

```bash
gotest   # in components/: native ✅ (the wasm pass stays blocked by calendarslider, as before)
grep -rn "^//go:build" statusbutton/ tests/statusbutton_test.go   # → empty
```
