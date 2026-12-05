//go:build !wasm

package weekgrid

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the stylesheet for WeekGrid using only catalog tokens and recipes.
func (w *WeekGrid) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(w).
		Root(widgetstyle.As(widgetstyle.Field), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(PartCorner, widgetstyle.Divider(widgetstyle.SideEnd), widgetstyle.DividerBelow()).
		Part(PartDays, widgetstyle.DividerBelow()).
		Part(PartDayHead, widgetstyle.Row(widgetstyle.SpaceNone), widgetstyle.CenterContent(), widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(PartHours, widgetstyle.Divider(widgetstyle.SideEnd)).
		Part(PartHourLbl, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(PartCol, widgetstyle.Divider(widgetstyle.SideStart)).
		Part(PartGuide, widgetstyle.DividerBelow()).
		Part(PartClosed, widgetstyle.As(widgetstyle.Inset)).
		Part(PartBandWrap, widgetstyle.As(widgetstyle.Page), widgetstyle.Round(widgetstyle.RadiusSm)).
		Part(PartBand, widgetstyle.As(widgetstyle.Highlight), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.FontSize(widgetstyle.TextXs)).
		When(widget.Selected, PartBand, widgetstyle.As(widgetstyle.AccentOutline)).
		Part(PartBandBad, widgetstyle.As(widgetstyle.DangerWash), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.FontSize(widgetstyle.TextXs)).
		When(widget.Selected, PartBandBad, widgetstyle.As(widgetstyle.AccentOutline)).
		Part(PartBandName, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(PartHandle, widgetstyle.As(widgetstyle.AccentInverse), widgetstyle.Round(widgetstyle.RadiusFull)).
		Part(PartRepeatPanel,
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Raise(widgetstyle.Floating),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.KeepSize(),
		).
		Part(PartRepeatDay,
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
		Part(PartRepeatDayOn,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		Part(PartRepeatApply,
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
