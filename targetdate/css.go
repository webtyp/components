//go:build !wasm

package targetdate

import (
	"webtyp.com/components/listgap"
	"webtyp.com/components/listselect"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the targetdate visual contract using the style DSL.
func (t *TargetDate) RenderCSS() *css.Stylesheet {
	return t.sheet().Stylesheet()
}

// sheet builds the style Sheet.
func (t *TargetDate) sheet() *widgetstyle.Sheet {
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
		Part(PartContent,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Grow(),
			widgetstyle.Pad(widgetstyle.Space2),
		).
		Part(PartLead,
			widgetstyle.StartContent(),
			widgetstyle.MediaBox(widgetstyle.AspectSquare),
			widgetstyle.ControlBox(),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.KeepSize(),
		).
		Part(PartLeadStack,
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(), // weekday, day and month on one axis
		).
		Part(PartLeadTop,
			widgetstyle.FontSize(widgetstyle.TextXs),
		).
		Part(PartLeadMain,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(PartLeadBottom,
			widgetstyle.FontSize(widgetstyle.TextXs),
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
