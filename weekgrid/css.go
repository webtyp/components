//go:build !wasm

package weekgrid

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widget/style"
)

// RenderCSS defines the stylesheet for WeekGrid using only catalog tokens and recipes.
func (w *WeekGrid) RenderCSS() *css.Stylesheet {
	return style.For(w).
		Root(style.As(style.Field), style.Round(style.RadiusMd)).
		Part(PartCorner, style.Divider(style.SideEnd), style.DividerBelow()).
		Part(PartDays, style.DividerBelow()).
		Part(PartDayHead, style.Row(style.SpaceNone), style.CenterContent(), style.FontSize(style.TextXs), style.FontWeight(style.WeightBold), style.Glyph(style.Subtle)).
		Part(PartHours, style.Divider(style.SideEnd)).
		Part(PartHourLbl, style.FontSize(style.TextXs), style.Glyph(style.Subtle)).
		Part(PartCol, style.Divider(style.SideStart)).
		Part(PartGuide, style.DividerBelow()).
		Part(PartClosed, style.As(style.Inset)).
		Part(PartBandWrap, style.As(style.Page), style.Round(style.RadiusSm)).
		Part(PartBand, style.As(style.Highlight), style.Round(style.RadiusSm), style.FontSize(style.TextXs)).
		When(widget.Selected, PartBand, style.As(style.AccentOutline)).
		Part(PartBandBad, style.As(style.DangerWash), style.Round(style.RadiusSm), style.FontSize(style.TextXs)).
		When(widget.Selected, PartBandBad, style.As(style.AccentOutline)).
		Part(PartBandName, style.FontSize(style.TextXs), style.FontWeight(style.WeightBold)).
		Part(PartHandle, style.As(style.AccentInverse), style.Round(style.RadiusFull)).
		Part(PartRepeatPanel,
			style.Row(style.Space1),
			style.CenterContent(),
			style.As(style.Panel),
			style.Round(style.RadiusMd),
			style.Raise(style.Floating),
			style.Pad(style.Space1),
			style.KeepSize(),
		).
		Part(PartRepeatDay,
			style.As(style.Secondary),
			style.Interactive(style.Secondary),
			style.Round(style.RadiusSm),
			style.PadInline(style.Space2),
			style.PadEdge(style.EdgeTop, style.Space1),
			style.PadEdge(style.EdgeBottom, style.Space1),
			style.FontSize(style.TextXs),
			style.FontWeight(style.WeightBold),
			style.KeepSize(),
		).
		Part(PartRepeatDayOn,
			style.As(style.AccentInverse),
		).
		Part(PartRepeatApply,
			style.As(style.Primary),
			style.Interactive(style.Primary),
			style.Round(style.RadiusSm),
			style.PadInline(style.Space2),
			style.PadEdge(style.EdgeTop, style.Space1),
			style.PadEdge(style.EdgeBottom, style.Space1),
			style.FontSize(style.TextXs),
			style.FontWeight(style.WeightBold),
			style.KeepSize(),
		).
		Stylesheet()
}
