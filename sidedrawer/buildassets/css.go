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
			style.Row(style.SpaceNone),
			style.OneLine(),
			style.Fill(),
			style.Anchor(),
		).
		// The stage scrolls inside its own column, so a long page never pushes the drawer away.
		Part(sidedrawer.PartStage,
			style.Stack(style.SpaceNone),
			style.Grow(),
			style.Scroll(),
		).
		Part(sidedrawer.PartToggle,
			style.Docked(style.Parent, style.EdgeTop, style.SideEnd, style.Space3),
			style.Button(style.Accent),
			style.Round(style.RadiusFull),
			style.Raise(style.Floating),
			style.KeepSize(),
		).
		Part(sidedrawer.PartPanel,
			style.Stack(style.SpaceNone),
			style.Width(style.Compact),
			style.KeepSize(),
			style.Fill(),
			style.As(style.Panel),
			style.Divider(style.SideStart),
			style.RevealedBy(widget.Open),
		).
		On(css.Mobile, sidedrawer.PartPanel,
			style.Backdrop(style.Parent),
			style.Raise(style.Popover),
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
		Part(sidedrawer.PartTop,
			style.Stack(style.SpaceNone),
			style.Pad(style.Space3),
			style.PadEdge(style.EdgeBottom, style.SpaceNone),
			style.KeepSize(),
		).
		Part(sidedrawer.PartBody,
			style.Stack(style.Space3),
			style.Pad(style.Space3),
			style.Grow(),
			style.Scroll(),
		).
		Part(sidedrawer.PartFooter,
			style.Stack(style.Space2),
			style.Pad(style.Space3),
			style.KeepSize(),
		).
		Stylesheet()
}
