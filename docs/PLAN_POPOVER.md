---
PLAN: "feat(components): anchorpopover — one reusable popover, anchored on desktop and a bottom sheet on phones"
EXECUTOR: local
REVIEWER: none
---

> Read `AGENTS.md` at the root of each repo first. Local execution: no push, no tag, never `git stash`.
> Skills: **api-design**, **components** (two-word name, widget identity, conformance), **widget-styling**, **ui-consistency**, **dom-elements**.
> **Status 2026-12-18: stages 0–3 executed locally and verified in `mjosefa-cms` (desktop and 320×568 phone).** Name `anchorpopover` approved by the owner.
> Deviations: the recipe is `SharpVeil()` (not `SharpVeil`: that name was retired on purpose for being stage-lighting jargon, see `widgetstyle/docs/MIGRATION.md`),
> the sheet is `BottomSheet(m)` (`Sheet` is a type), the widget kind is `Disclosure` (one layer under a modal), and the desktop panel is as wide as
> its container (≤ 24rem) because a card with `overflow` clips a flyout. Known limit: a top-layer popover (immune to clipping) needs the browser Popover API in `dom`; not done.
> Placement (2026-12-18, owner choice A): the panel opens **over** its trigger (`OverTrigger`, recipe `widgetstyle.Overlap()`), covering it, with
> the same width as the trigger's row; `AlignEnd`/`AnchorToParent` were tried and removed. Animation from the trigger is not done: `widgetstyle` only fades
> reveals that stay mounted.
> Pending: stage 4 (optional), remove the temporary `replace` lines (`components/go.mod`, `appointment_booking/go.mod` + `stories/go.mod`, `mjosefa-cms/go.mod`), publish in order.
> Repos in order: `widgetstyle` → `components` → `veltylabs/modules/appointment_booking`.

## Stage 0 — done (2026-12-18): a dialog is never taller than the screen

`modaldialog` panel had no ceiling, so a long body grew past the screen and the whole dialog scrolled with its header cut off.
Fixed with `widgetstyle.Capped(ExtentNear)` (new step, 90dvh) on both panels + test `modaldialog/buildassets/css_test.go`.
Verified on a 320×568 phone emulation: panel 28→540 px of 568, body scrolls inside.

## Problem

A modal blurs the page and hides where it came from: the history opened from "Historial (6)" reads as an unrelated sheet.
A consultation that belongs to a control needs an **anchored** surface (desktop) / **bottom sheet** (phone), no blur, page still readable.

## Design gate (api-design)

1. **Prior art — what exists in this ecosystem (searched 2026-12-18).**
   - `modaldialog.ModalDialog`: blocking `<dialog>` in the top layer, blur wash (`Veil`). Right for decisions, wrong for consultations.
   - `selectsearch` dropdown: `Backdrop(Viewport)` transparent + `Flyout` + `Capped(ExtentMost)` + `Raise(Popover)`; phone adds `Veil()`. It is an
     anchored popover hard-wired to a listbox. `usermenu` panel does the same for a menu (`trigger, backdrop, panel` order).
   - `tapinfotip`: in-flow disclosure, not floating: stays as is.
   - `widgetstyle`: `Anchor()` + `Flyout(Side)` (hangs under the nearest positioned ancestor, inline edge only), `Docked(scope, edge, side, gap)`,
     `Drawer(side,…)` (full-height inline edge), `Capped(Extent)`, `Veil()` (**always blurs**: `--veil-blur`). Nothing for a bottom sheet; no wash without blur.
   - Other frameworks: Radix/Floating UI Popover, Material menu + bottom sheet, iOS popover → sheet on compact width.
   - **Verdict: nothing reusable as a content popover exists → create one, extracted from the `selectsearch`/`usermenu` pattern, not a third copy.**
2. **Novice-name test.** `anchorpopover.AnchorPopover` (*how* it sits: anchored; *class*: popover). A novice guessing the name for "a floating panel that opens from a button" finds it.
3. **Complexity ledger.** Adds: 1 component (≈120 lines Go + css), 2 `widgetstyle` recipes (`SharpVeil`, `Sheet`). Removes: the open/close/backdrop/Esc/focus-return code each
   anchored panel rewrites (below). Net negative once `selectsearch` and `usermenu` adopt it (stage 4, optional, owner decides).
4. **Where it belongs.** Component in `webtyp/components/anchorpopover`; recipes in `widgetstyle`; consumers only pass `Trigger` and `Content`.
5. **What it deletes.** The history `ModalDialog` use in `appointment_booking` (stage 3). Stage 4 (optional): the private backdrop+flyout+open-state in `selectsearch` and `usermenu`.

## Contract (what the component promises)

```go
// Trigger is the button the person presses; Content is what floats.
p := &anchorpopover.AnchorPopover{Title: "History", Trigger: triggerEl, Content: list}
p.Open(); p.Close(); p.Toggle()
```

- Desktop (≥ `css.Mobile` breakpoint): `Anchor()` on the root, `Flyout` under the trigger, `Capped(ExtentMost)`, body `Scroll()`, **transparent** click-outside
  backdrop, no blur, `Raise(Popover)`. Opens/closes with a short scale-from-trigger transition (`MotionBase`, off under `prefers-reduced-motion`).
- Phone: bottom sheet docked to the bottom edge, full width, `Capped(ExtentMost)`, handle + title + ×, **scrim without blur**, body scrolls inside.
- Both: `aria-haspopup="dialog"`, `aria-expanded` on the trigger, panel `role="dialog"` + `aria-labelledby`; Esc and outside click close; **focus returns to the trigger**;
  never taller than the screen (dvh); `widget.Kind` = `Disclosure` and state `widget.Open` like the other overlays. Illegal states: Content nil or Trigger nil fails `Init` loudly.

## Stages

| # | Repo | Work | Done when |
|---|---|---|---|
| 1 | `widgetstyle` | `SharpVeil()` (wash with **no** blur, same colour logic as `Veil`) and `BottomSheet(m Motion)` (docked to the bottom edge of the viewport, full inline size, slides in with `RevealedBy(widget.Open)`; pair with `Capped`). Validate rejects `Sheet` + `Width`, like `Drawer`. Document both in `docs/SPECS.md`. | `gotest` green; one test per recipe (emits `backdrop-filter` never for `SharpVeil`; `Sheet` emits bottom inset) |
| 2 | `components` | New `anchorpopover/` (`anchorpopover.go`, `buildassets/css.go`, `README.md`), registered in `conformance_test.go` and `docs/CATALOG.md`. Tests (behaviour): Open/Close/Toggle, Esc closes, outside click closes, focus returns to the trigger (wasm test, same style as `modal_wasm_test.go`), Init fails without Trigger/Content. | `gotest` green in `components` |
| 3 | `appointment_booking` | In `ui/deskview.go` replace `histModal` + `histLink` by one `AnchorPopover` whose trigger is the "History (N)" button (keep `PartDeskHistLink` style, drop `modaldialog` import). `bookAgainFromHistory` and `clearPatient` call `Close()`. Update story `h_booking_04` if the selector changes. | `gotest` green; visual check in `mjosefa-cms` desktop **and** phone emulation: opens from the link, no blur, list scrolls inside, Esc/outside closes, focus back on the link |
| 4 | `selectsearch`, `usermenu` (optional, owner decides) | Move their private open/backdrop/flyout code onto the shared recipes only if it deletes code without changing behaviour. | no visual diff; tests unchanged |

## Out of scope

Tooltips (`title`), the in-flow `tapinfotip`, and menus with roving focus (`usermenu` keeps its own keyboard logic).

## Questions for the owner before stage 2

- Name: `anchorpopover` OK, or do you prefer another?
- Should the desktop popover dim the page lightly (`SharpVeil`) or not at all? Proposed: not at all on desktop, `SharpVeil` only on the phone sheet.
- Stage 4: migrate `selectsearch`/`usermenu` now or leave them until they hurt?
