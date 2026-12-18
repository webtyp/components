package buildassets

import (
	"webtyp.com/components/anchorpopover"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the anchorpopover visual contract.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&anchorpopover.AnchorPopover{}).
		// The root is the containing block the panel hangs from, and it takes the room its row leaves: the panel is exactly as wide as
		// that room, so both of its edges line up with the row it opens from and it is never wider than the card it sits in — a
		// card clips what leaves it.
		Root(widgetstyle.Anchor(), widgetstyle.Grow()).
		// Desktop: the click-outside catcher is transparent (the page stays readable and sharp). Phone: a wash WITHOUT blur,
		// so the control the sheet came from is still recognisable behind it.
		Part(anchorpopover.PartBackdrop, widgetstyle.Backdrop(widgetstyle.Viewport)).
		On(css.Mobile, anchorpopover.PartBackdrop, widgetstyle.SharpVeil()).
		// Capped + the body's Scroll() are a PAIR (see Capped): a long body scrolls inside, the panel never leaves the screen.
		Part(anchorpopover.PartPanel, append(panelLook(), widgetstyle.Flyout(widgetstyle.SideStart))...).
		// OverTrigger: the same panel starts at the top of its anchor and covers the control.
		Part(anchorpopover.PartPanelOver, append(panelLook(), widgetstyle.Flyout(widgetstyle.SideStart), widgetstyle.Overlap())...).
		// Phone: the same panel becomes a sheet resting on the bottom edge.
		On(css.Mobile, anchorpopover.PartPanel, widgetstyle.BottomSheet(widgetstyle.MotionBase)).
		On(css.Mobile, anchorpopover.PartPanelOver, widgetstyle.BottomSheet(widgetstyle.MotionBase)).
		// The handle is the phone sheet's cue; Tablet and Desktop have a flyout, no handle.
		Part(anchorpopover.PartHandle, widgetstyle.As(widgetstyle.Inset), widgetstyle.Round(widgetstyle.RadiusFull), widgetstyle.Width(widgetstyle.Third), widgetstyle.KeepSize()).
		On(css.Tablet, anchorpopover.PartHandle, widgetstyle.Hide()).
		On(css.Desktop, anchorpopover.PartHandle, widgetstyle.Hide()).
		Part(anchorpopover.PartHeader, widgetstyle.Row(widgetstyle.Space2), widgetstyle.OneLine(), widgetstyle.CenterContent(), widgetstyle.KeepSize()).
		Part(anchorpopover.PartTitle, widgetstyle.Heading(), widgetstyle.Grow()).
		Part(anchorpopover.PartClose, widgetstyle.Button(widgetstyle.Subtle), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.KeepSize()).
		Part(anchorpopover.PartBody, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.Scroll()).
		Stylesheet()
}

func panelLook() []widgetstyle.Option {
	return []widgetstyle.Option{
		widgetstyle.Stack(widgetstyle.Space2),
		widgetstyle.As(widgetstyle.Panel),
		widgetstyle.Round(widgetstyle.RadiusLg),
		widgetstyle.Pad(widgetstyle.Space3),
		widgetstyle.Raise(widgetstyle.Popover),
		widgetstyle.Width(widgetstyle.Full),
		widgetstyle.Capped(widgetstyle.ExtentMost),
	}
}
