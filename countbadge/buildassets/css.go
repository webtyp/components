package buildassets

import (
	"webtyp.com/components/countbadge"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the countbadge visual contract using the style DSL.
//
// The bubble is OnEdge(EdgeTop, SideEnd): centred on the host's top-end
// corner, half outside and half inside — the notification-bubble placement.
// OnEdge is absolute, so the host's box never depends on the count; that is
// the whole point of this component (an in-flow counter stretches its
// button the moment it appears).
//
// As(Notice) by default, As(Warning) and As(Danger) for the other two levels
// (see Level). Every surface fixes its own figure colour, so a bubble inside a
// current nav item (which paints its text white) keeps its figure. No ChipBox: a bubble shrink-wraps its
// own figure — "7" is round, "128" is a pill — instead of lining up with a
// column that does not exist here.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&countbadge.CountBadge{}).
		Part(countbadge.PartBadge,
			widgetstyle.OnEdge(widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.SpaceNone, widgetstyle.SpaceNone),
			widgetstyle.As(widgetstyle.Notice),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.PadInline(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(countbadge.PartWarning,
			widgetstyle.As(widgetstyle.Warning),
		).
		Part(countbadge.PartError,
			widgetstyle.As(widgetstyle.Danger),
		).
		Stylesheet()
}
