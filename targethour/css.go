//go:build !wasm

package targethour

import (
	"webtyp.com/components/listgap"
	"webtyp.com/components/listselect"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the targethour visual contract using the style DSL.
func (t *TargetHour) RenderCSS() *css.Stylesheet {
	return t.sheet().Stylesheet()
}

// sheet builds the style Sheet.
func (t *TargetHour) sheet() *widgetstyle.Sheet {
	s := widgetstyle.For(t).Root(
		widgetstyle.Fill(),
		widgetstyle.Stack(widgetstyle.SpaceNone),
	)
	listgap.Apply(s, PartList)
	s.On(css.Mobile, PartList, listgap.MobileOpts()...)
	listselect.ApplyRow(s, PartRow)
	listselect.ApplyHeader(s)

	return s.
		Part(PartRow,
			widgetstyle.Anchor(),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.ControlBox(),
			widgetstyle.As(widgetstyle.Page),
			widgetstyle.Interactive(widgetstyle.Page),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(PartFree,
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
		Part(PartFreeAdd,
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
		).
		Part(PartContent,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Grow(),
			widgetstyle.Pad(widgetstyle.Space2),
		).
		Part(PartHour,
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
			widgetstyle.CenterContent(),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.Pad(widgetstyle.Space2),
		).
		Part(PartLabel,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Grow(),
		).
		Part(PartBadge,
			widgetstyle.As(widgetstyle.Inset), // data is neutral, never the brand colour (ui-consistency)
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.ChipBox(),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
			widgetstyle.OnEdge(widgetstyle.EdgeBottom, widgetstyle.SideEnd, widgetstyle.SpaceNone, widgetstyle.Space3),
		).
		When(widget.Selected, PartRow,
			widgetstyle.As(widgetstyle.Accent),
		).
		When(widget.Locked, PartRow,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		When(widget.Busy, PartRow,
			widgetstyle.As(widgetstyle.Subtle),
		).
		Cue(widget.Hover, PartRow,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Cue(widget.Focus, PartRow,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Cue(widget.Press, PartRow,
			widgetstyle.As(widgetstyle.Accent),
		)
}
