package buildassets

import (
	"webtyp.com/components/weekgrid"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the stylesheet for WeekGrid using only catalog tokens and recipes.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&weekgrid.WeekGrid{}).
		Root(widgetstyle.As(widgetstyle.Field), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(weekgrid.PartCorner, widgetstyle.Divider(widgetstyle.SideEnd), widgetstyle.DividerBelow()).
		Part(weekgrid.PartDays, widgetstyle.DividerBelow()).
		Part(weekgrid.PartDayHead, widgetstyle.Row(widgetstyle.SpaceNone), widgetstyle.CenterContent(), widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(weekgrid.PartHours, widgetstyle.Divider(widgetstyle.SideEnd)).
		Part(weekgrid.PartHourLbl, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(weekgrid.PartCol, widgetstyle.Divider(widgetstyle.SideStart)).
		Part(weekgrid.PartGuide, widgetstyle.DividerBelow()).
		Part(weekgrid.PartClosed, widgetstyle.As(widgetstyle.Inset)).
		Part(weekgrid.PartBandWrap, widgetstyle.As(widgetstyle.Page), widgetstyle.Round(widgetstyle.RadiusSm)).
		Part(weekgrid.PartBand, widgetstyle.As(widgetstyle.Highlight), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.FontSize(widgetstyle.TextXs)).
		When(widget.Selected, weekgrid.PartBand, widgetstyle.As(widgetstyle.AccentOutline)).
		Part(weekgrid.PartBandBad, widgetstyle.As(widgetstyle.DangerWash), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.FontSize(widgetstyle.TextXs)).
		When(widget.Selected, weekgrid.PartBandBad, widgetstyle.As(widgetstyle.AccentOutline)).
		Part(weekgrid.PartBandName, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(weekgrid.PartHandle, widgetstyle.As(widgetstyle.AccentInverse), widgetstyle.Round(widgetstyle.RadiusFull)).
		Part(weekgrid.PartRepeatPanel,
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Raise(widgetstyle.Floating),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.KeepSize(),
		).
		Part(weekgrid.PartRepeatDay,
			widgetstyle.As(widgetstyle.Secondary),
			widgetstyle.Interactive(widgetstyle.Secondary),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space1),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		Part(weekgrid.PartRepeatDayOn,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		Part(weekgrid.PartRepeatApply,
			widgetstyle.As(widgetstyle.Primary),
			widgetstyle.Interactive(widgetstyle.Primary),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space1),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		Stylesheet()
}
