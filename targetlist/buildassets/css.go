package buildassets

import (
	"webtyp.com/components/listgap"
	listselectbuildassets "webtyp.com/components/listselect/buildassets"
	"webtyp.com/components/targetlist"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the targetlist visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return sheet().Stylesheet()
}

// sheet builds the style Sheet.
func sheet() *widgetstyle.Sheet {
	s := widgetstyle.For(&targetlist.TargetList{}).Root(
		widgetstyle.Fill(),
		widgetstyle.Stack(widgetstyle.SpaceNone),
	)
	listgap.Apply(s, targetlist.PartList)
	s.On(css.Mobile, targetlist.PartList, listgap.MobileOpts()...)
	listselectbuildassets.ApplyRowInFlow(s, targetlist.PartRow)
	listselectbuildassets.ApplyEdgeTag(s, targetlist.PartBadge)
	listselectbuildassets.ApplyHeader(s)

	return s.
		Part(targetlist.PartRow,
			widgetstyle.Anchor(),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.ControlBox(),
			widgetstyle.As(widgetstyle.Page),
			widgetstyle.Interactive(widgetstyle.Page),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(targetlist.PartLabel,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Grow(),
		).
		// The ⋮ of the row (components/rowmenu): at the end of the line, never shrunk by a long label.
		Part(targetlist.PartRowMenu, widgetstyle.KeepSize()).
		// The badge is data (a code), not an action: neutral and outlined, never
		// the primary fill, which belongs to action buttons. It rides the row's
		// bottom-right edge, out of the flow (OnEdge), so the label always has
		// the row's whole width and the badge never moves — it does not wrap
		// under the label when the two do not fit side by side.
		Part(targetlist.PartAlertDot,
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Danger),
			widgetstyle.RevealedBy(widget.Open),
		).
		When(widget.Selected, targetlist.PartRow,
			widgetstyle.As(widgetstyle.Accent),
		).
		When(widget.RecentlyChanged, targetlist.PartRow,
			widgetstyle.As(widgetstyle.AccentOutline),
		).
		// Outline for a passing state, fill for a confirmed one: hover and focus
		// outline the row in the accent and leave its content alone; pressed and
		// selected fill it.
		Cue(widget.Hover, targetlist.PartRow,
			widgetstyle.As(widgetstyle.AccentOutline),
		).
		Cue(widget.Focus, targetlist.PartRow,
			widgetstyle.As(widgetstyle.AccentOutline),
		).
		Cue(widget.Press, targetlist.PartRow,
			widgetstyle.As(widgetstyle.Accent),
		)
}
