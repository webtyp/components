package buildassets

import (
	"webtyp.com/components/listgap"
	listselectbuildassets "webtyp.com/components/listselect/buildassets"
	"webtyp.com/components/targethour"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the targethour visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return sheet().Stylesheet()
}

// sheet builds the style Sheet.
func sheet() *widgetstyle.Sheet {
	s := widgetstyle.For(&targethour.TargetHour{}).Root(
		widgetstyle.Fill(),
		widgetstyle.Stack(widgetstyle.SpaceNone),
	)
	listgap.Apply(s, targethour.PartList)
	s.On(css.Mobile, targethour.PartList, listgap.MobileOpts()...)
	listselectbuildassets.ApplyRow(s, targethour.PartRow)
	listselectbuildassets.ApplyEdgeTag(s, targethour.PartBadge)
	listselectbuildassets.ApplyHeader(s)

	return s.
		Part(targethour.PartRow,
			widgetstyle.Anchor(),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.ControlBox(),
			widgetstyle.As(widgetstyle.Page),
			widgetstyle.Interactive(widgetstyle.Page),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(targethour.PartFree,
			widgetstyle.Anchor(),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.ControlBox(),
			widgetstyle.Interactive(widgetstyle.Page),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.As(widgetstyle.Subtle),
			// Dashed leading edge: visually a "still to fill" row, never a
			// fully booked record. Kept as a side inset so the row keeps its
			// Interactive(Page) surface over the whole box.
			widgetstyle.PadInline(widgetstyle.Space3),
		).
		Part(targethour.PartFreeAdd,
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
		).
		Part(targethour.PartContent,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Grow(),
			widgetstyle.Pad(widgetstyle.Space2),
		).
		Part(targethour.PartHour,
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
			widgetstyle.CenterContent(),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.Pad(widgetstyle.Space2),
		).
		Part(targethour.PartLabel,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Grow(),
		).
		When(widget.Selected, targethour.PartRow,
			widgetstyle.As(widgetstyle.Accent),
		).
		When(widget.Locked, targethour.PartRow,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		When(widget.Busy, targethour.PartRow,
			widgetstyle.As(widgetstyle.Subtle),
		).
		Cue(widget.Hover, targethour.PartRow,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Cue(widget.Focus, targethour.PartRow,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Cue(widget.Press, targethour.PartRow,
			widgetstyle.As(widgetstyle.Accent),
		)
}
