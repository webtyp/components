package buildassets

import (
	"webtyp.com/components/usermenu"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the usermenu visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&usermenu.UserMenu{}).
		// Anchor, not a flow: the panel hangs off this element, and a corner
		// pin needs a positioned ancestor to hang from.
		Root(
			widgetstyle.Anchor(),
		).
		// The resting state: avatar and name, nothing else. Whatever a shell
		// puts here has to have a bounded width, and a name does.
		// Bare, not Subtle or Primary: the trigger lives on the app's primary
		// chrome (the header, and the drawer on a phone), where Subtle's muted
		// text is unreadable and a Primary fill draws a visible pill over the
		// gradient. No surface at all: the avatar and the name read on-primary,
		// the way the brand mark does.
		Part(usermenu.PartTrigger,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Interactive(widgetstyle.Bare),
			// A pill, not a 4px-cornered box, for the focus ring.
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.Pad(widgetstyle.Space1),
		).
		// IconMd, not IconLg: the trigger lives in the platform header, and a
		// 40px avatar inflated the bar past 65px. At 24px the header settles
		// near 40px. The brand mark mirrors this box — change both or neither.
		Part(usermenu.PartAvatar,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.HideOverflow(),
		).
		Part(usermenu.PartName,
			widgetstyle.FontSize(widgetstyle.TextBase),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		// In flow by default, which is what a phone wants: the menu lives inside
		// a drawer there, and a flyout sized to its content is wider than the
		// drawer — it would hang off the side as a second floating panel over
		// the content. Opening it should expand the drawer entry instead.
		Part(usermenu.PartPanel,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Width(widgetstyle.Full),
		).
		Part(usermenu.PartRoles,
			widgetstyle.Row(widgetstyle.Space1),
		).
		// The same chip box the rest of the system uses, so a role beside a
		// field legend or a list badge reads as the same kind of object.
		Part(usermenu.PartRole,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.ChipBox(),
			widgetstyle.CenterContent(),
		).
		// One preference under the other (theme, language).
		Part(usermenu.PartPrefs,
			widgetstyle.Stack(widgetstyle.Space2),
		).
		// Rows: one line each, the whole width — an icon, what it is, and at the end what it shows now. Hover and
		// focus outline the row in the accent; the one in effect is filled (outline = passing, fill = confirmed).
		Part(usermenu.PartRows,
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(usermenu.PartRow,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Interactive(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Width(widgetstyle.Full),
		).
		Part(usermenu.PartRowIcon, widgetstyle.IconBox(widgetstyle.IconSm)).
		Part(usermenu.PartRowLabel, widgetstyle.Grow(), widgetstyle.StartContent()).
		Part(usermenu.PartRowDetail,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Glyph(widgetstyle.Subtle),
			widgetstyle.KeepSize(),
		).
		When(widget.Current, usermenu.PartRow, widgetstyle.As(widgetstyle.Accent)).
		Cue(widget.Hover, usermenu.PartRow, widgetstyle.As(widgetstyle.AccentOutline)).
		Cue(widget.Focus, usermenu.PartRow, widgetstyle.As(widgetstyle.AccentOutline)).
		Part(usermenu.PartActions,
			widgetstyle.Row(widgetstyle.Space1),
		).
		// Secondary, not Primary: a menu action is a quiet exit, and the
		// gradient every primary control in the app wears would make logging
		// out the loudest thing on screen. Button() supplies the control box,
		// the surface's own radius and the hover/focus/press treatment — the
		// same recipe the app's other buttons use, which is the whole point of
		// tagging the slot's control with a part instead of leaving it bare.
		//
		// Full width because the panel is a narrow column: a shrink-wrapped
		// button floating in it reads as a stray label, not an action.
		Within(usermenu.PartActions, usermenu.PartAction,
			widgetstyle.Button(widgetstyle.Secondary),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.CenterContent(),
		).
		// Keeping its size is a HEADER concern: there the menu shares a row with
		// a message slot that will happily squeeze it. On a phone the menu sits
		// in a drawer narrower than its own content, and refusing to shrink
		// there makes it size to its widest role chip and hang out over the
		// content as a panel of its own.
		On(css.Tablet, "", widgetstyle.KeepSize()).
		On(css.Desktop, "", widgetstyle.KeepSize()).
		// From a tablet up the menu sits in a header row, where an inline panel
		// would push that row open and shove the content beneath it down every
		// time someone looked at who they were logged in as. There it hangs —
		// and a hanging panel needs a backdrop to catch the click that dismisses
		// it. Both are one mechanism, so both are gated on the same viewports:
		// on a phone the menu is an accordion inside the drawer, the drawer's
		// own overlay already dismisses it, and a viewport-sized backdrop there
		// would sit ON TOP of an in-flow panel and eat every tap meant for the
		// controls inside it.
		On(css.Tablet, usermenu.PartPanel,
			widgetstyle.Width(widgetstyle.Content),
			widgetstyle.Raise(widgetstyle.Floating),
			widgetstyle.Flyout(widgetstyle.SideEnd),
		).
		On(css.Tablet, usermenu.PartBackdrop,
			widgetstyle.Backdrop(widgetstyle.Viewport),
			widgetstyle.RevealedBy(widget.Open),
		).
		On(css.Desktop, usermenu.PartPanel,
			widgetstyle.Width(widgetstyle.Content),
			widgetstyle.Raise(widgetstyle.Floating),
			widgetstyle.Flyout(widgetstyle.SideEnd),
		).
		On(css.Desktop, usermenu.PartBackdrop,
			widgetstyle.Backdrop(widgetstyle.Viewport),
			widgetstyle.RevealedBy(widget.Open),
		).
		Stylesheet()
}
