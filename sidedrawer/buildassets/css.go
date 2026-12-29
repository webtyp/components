package buildassets

import (
	"webtyp.com/components/sidedrawer"
	"webtyp.com/css"
	"webtyp.com/widget"
	style "webtyp.com/widgetstyle"
)

// RenderCSS defines the stylesheet of sidedrawer using the widgetstyle DSL.
func RenderCSS() *css.Stylesheet {
	return style.For(&sidedrawer.SideDrawer{}).
		Root(
			style.Stack(style.SpaceNone),
			style.FillAndGrow(),
			style.Anchor(),
		).
		Part(sidedrawer.PartStage,
			style.Stack(style.SpaceNone),
			style.FillAndGrow(),
		).
		Part(sidedrawer.PartToggle,
			style.Docked(style.Parent, style.EdgeTop, style.SideEnd, style.Space3),
			style.Button(style.Accent),
			style.Round(style.RadiusFull),
			style.Raise(style.Floating),
			style.KeepSize(),
		).
		Part(sidedrawer.PartPanel,
			style.Drawer(style.SideEnd, style.Third, style.MotionFast),
			style.RevealedBy(widget.Open),
			style.As(style.Panel),
			style.Raise(style.Popover),
			style.Stack(style.SpaceNone),
		).
		On(css.Mobile, sidedrawer.PartPanel,
			style.Drawer(style.SideEnd, style.Most, style.MotionFast),
		).
		Part(sidedrawer.PartHeader,
			style.Row(style.Space2),
			style.CenterContent(),
			style.Pad(style.Space3),
			style.DividerBelow(),
			style.KeepSize(),
		).
		Part(sidedrawer.PartTitle,
			style.Heading(),
			style.Grow(),
		).
		Part(sidedrawer.PartClose,
			style.Button(style.Bare),
			style.KeepSize(),
		).
		Part(sidedrawer.PartBody,
			style.Stack(style.Space3),
			style.Pad(style.Space3),
			style.FillAndGrow(),
			style.Scroll(),
		).
		Stylesheet()
}
