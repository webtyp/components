# AnchorPopover

A panel that opens from a control and shows where it came from. On a desktop it hangs under the control, with a
transparent click-outside catcher: the page stays sharp and readable. On a phone the same panel is a bottom sheet over a
wash **without blur**, so the control it came from is still recognisable. Use it for what is *consulted* from a control
(a history, a detail, a list). A dialog that must be answered (confirm, a short form) is `modaldialog`.

## Usage

```go
import "webtyp.com/components/anchorpopover"

trigger := Button().Attr("type", "button").Text("History")
p := &anchorpopover.AnchorPopover{Title: "History", Trigger: trigger, Content: list, OverTrigger: true}
row.Child(p) // renders the trigger itself
p.Close()    // also Open(), Toggle(), IsOpen()
```

## Properties

- `Title` (`lang.Text`): names the panel for screen readers and shows in its header.
- `Trigger` (`*dom.Element`): the control that opens it, built by the caller. Required (panics at render otherwise).
- `Content` (`dom.Component`): what floats. Required.
- `OverTrigger` (bool): open the panel over the control (starting at its top edge, covering it) instead of under it. Put the popover in a row of its own.

## Behaviour

- Opens on the trigger's press; closes with ×, Esc or a press outside; **the focus returns to the trigger**.
- Never taller than the screen (`dvh`): a long body scrolls inside, the header with its × stays.
- Trigger carries `aria-haspopup="dialog"` and `aria-expanded`; the panel is `role="dialog"` labelled by its title.
- Widget kind `Disclosure`, state `widget.Open` on the root.

## Placement

The root takes the room its row leaves and the panel is exactly that wide, so its two edges line up with the row it opens from:
put the popover in a row or column that has the width you want it to float over. An ancestor that clips (`overflow`) clips a desktop panel too, as it
does any dropdown; the phone sheet is fixed to the screen and is never clipped.

## Parts

`backdrop`, `panel` / `panel-over`, `handle` (phone only), `header`, `title`, `close`, `body`.

## Not done (owner decides when it hurts)

- `selectsearch` and `usermenu` keep their own private backdrop, flyout and open state. Moving them onto the shared recipes is worth it only if it deletes code without changing behaviour.
- The panel is not in the browser's top layer: a card with `overflow` can clip it. Fixing that needs the Popover API in `dom`.
