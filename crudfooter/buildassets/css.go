package buildassets

import (
	"webtyp.com/components/crudfooter"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// Apply adds the crud footer skin to s, the host widget's sheet (crudview, a reservation desk…). The host passes its
// own sheet, as it does for listselect: the part names are crudfooter.Part*, and the classes come out under the host's
// widget name, so the footer of every screen is painted by this one block and cannot drift from the others.
//
// The sheet's widget kind must admit widget.Open — the only state this block uses.
func Apply(s *widgetstyle.Sheet) *widgetstyle.Sheet {
	return s.
		// The footer is a Row of icon buttons (see crudfooter.Render). Every button answers to --control-height — the same
		// token the search bar measures by — so the two ends of the column
		// agree by construction instead of by hand-tuned padding. Grow, not
		// Full: each button takes its share of the free space and yields to
		// its siblings. Glyph IconMd + Pad Space2 = 40px of content, so the
		// ControlBox floor lands the bar at exactly 50px on every
		// breakpoint — no mobile bump (the old IconLg overrides inflated the
		// bar to 64 on phones, matching nothing).
		// Button() carries the surface, the control box and the radius, so the
		// As+Round+Pad+ControlBox quartet this rule used to spell out is gone —
		// it was the hand-composition Button's doc warns about, and it is why the
		// confirm modal below could drift to a different radius without anything
		// noticing. Grow() stays: it is this footer's own decision that the bar
		// fills the row, not part of what a button is.
		Part(crudfooter.PartAction,
			widgetstyle.Button(widgetstyle.Primary),
			widgetstyle.Grow(),
			widgetstyle.CenterContent(),
		).
		// Same box as action, same surface: delete reads as the footer's
		// leading button, not as an alarm. No MediaBox: a square chip next
		// to a growing bar can never measure equal. Anchor: the button is
		// the positioning reference for its countbadge bubble, which rides
		// the top-end corner out of the flow — relative costs nothing visual.
		//
		// Row(SpaceNone) is not cosmetic: this part carries RevealedBy(Open),
		// so its base rule ends `display:none` and the @layer states reveal
		// re-emits only `display: <displayFor(flowType)>`. Without a flow that
		// is `block`, and CenterContent()'s flex centring goes inert on the
		// shown button — the glyph strands at the leading edge. A flow makes
		// the reveal restore `display:flex`, so CenterContent applies in every
		// mode. Same fix, same reason as components/listselect/css.go:23-31.
		// (action, above, needs no flow: it is never display:none, so its
		// CenterContent flex always stands.)
		Part(crudfooter.PartDelete,
			widgetstyle.Button(widgetstyle.Primary),
			widgetstyle.Grow(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.Anchor(),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(crudfooter.PartEdit,
			widgetstyle.Button(widgetstyle.Primary),
			widgetstyle.Grow(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.Anchor(),
			widgetstyle.RevealedBy(widget.Open),
		).
		// Row only: how much room the footer takes is the host's decision (a chassis footer fills its band, a footer
		// inside a column keeps its height under the list).
		Part(crudfooter.PartFooter,
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.Width(widgetstyle.Full),
		).
		// No As(): action-new is the icon INSIDE the Primary "action" button, not
		// a surface of its own. As(Primary) gave it a second Primary box —
		// background + border-radius + (under css.SetGradient) its own gradient
		// slice — a visible square over the button. It inherits the button's
		// white currentColor, exactly like action-cancel below.
		Part(crudfooter.PartNew,
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		Part(crudfooter.PartCancel,
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		// Boxed like action-new/cancel above: a bare <svg> paints at its
		// intrinsic size and dwarfs the button. Same token, so all three
		// footer glyphs measure equal on every breakpoint.
		Part(crudfooter.PartDeleteIcon,
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		Part(crudfooter.PartEditIcon,
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		Part(crudfooter.PartEditDone,
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		// On a phone the footer travels as ONE row: platformd already docks
		// the aside-footer slot (see platformd/css.go), so docking a single
		// button here as well would rip it out of the row and strand its
		// siblings at full width. No per-button Docked, on any breakpoint:
		// every footer button keeps the same Grow box it has on desktop.
		// ControlBox's min-height stays on everywhere, so the row keeps the
		// control token as its measure instead of hugging the glyphs. The
		// glyphs stay IconMd on every breakpoint too: the old mobile IconLg
		// bump inflated the bar to 64px on phones, matching nothing.
		//
		// Exact 50px squares on mobile from the same pair as every square
		// control (FontSize TextLg + IconBox Lg = 2.5em of 1.25rem): the
		// docked slot is shrink-to-fit, so Grow has no free space to share
		// and the buttons would render content-sized (40px) — the IconBox
		// owns the 50 instead. Desktop keeps the Grow bars (static parent,
		// height already 50 via ControlBox). border-box keeps Pad inside
		// the 50; the Md glyphs ride 30px inside on the buttons' 20px type.
		On(css.Mobile, crudfooter.PartAction, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.IconBox(widgetstyle.IconLg)).
		On(css.Mobile, crudfooter.PartDelete, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.IconBox(widgetstyle.IconLg)).
		On(css.Mobile, crudfooter.PartEdit, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.IconBox(widgetstyle.IconLg)).
		// Amber while open, matching the selection language the list already
		// uses: the button IS what is currently "selected" in the sense that
		// its own panel is the one on screen. Cancelling (closing) drops it
		// back to Primary blue, since at that point nothing is active anymore.
		When(widget.Open, crudfooter.PartAction,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		// Red while deleting, matching the rows it will act on: the rule
		// selects Within the footer's Open state, which holds exactly in
		// delete mode (see Render) — normal mode stays Primary blue. A When
		// on the button itself cannot say this: the button's own Open means
		// "visible", true in normal mode too, and Disclosure admits no
		// other state. Solid Danger (not DangerWash): the commit button is
		// itself a destructive surface, so it carries the white glyph
		// (--color-on-danger) instead of the wash's dark text.
		WhenWithin(widget.Open, crudfooter.PartFooter, crudfooter.PartDelete,
			widgetstyle.As(widgetstyle.Danger),
		).
		// The delete-confirmation modal's holder must not cost the frame a flex
		// share: as a plain in-flow child of platformd's card split it would take a
		When(widget.Open, crudfooter.PartNew,
			widgetstyle.RevealedBy(widget.Open),
		).
		When(widget.Open, crudfooter.PartEditIcon,
			widgetstyle.RevealedBy(widget.Open),
		)
}

// ApplySave adds the skin of the save button, for the hosts that draw one (CrudFooter.SaveOn): a screen whose record is
// committed explicitly, not on every change. Apart from Apply because a host without it would ship classes no markup uses.
func ApplySave(s *widgetstyle.Sheet) *widgetstyle.Sheet {
	return s.
		// Save: the explicit commit of a record that needs one (a booking with payment and voucher). Same box as edit — it takes
		// edit's place in the footer, never beside it, because a record being saved is not being bulk-edited.
		Part(crudfooter.PartSave,
			widgetstyle.Button(widgetstyle.Primary),
			widgetstyle.Grow(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.Anchor(),
			widgetstyle.RevealedBy(widget.Open),
		).
		// Dead ✔ (nothing to commit yet): grey, like every other disabled surface, so it never reads as a live button.
		When(widget.Disabled, crudfooter.PartSave, widgetstyle.As(widgetstyle.Inactive)).
		Part(crudfooter.PartSaveIcon,
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		On(css.Mobile, crudfooter.PartSave, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.IconBox(widgetstyle.IconLg))
}
