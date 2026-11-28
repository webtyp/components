//go:build !wasm

package weekgrid

import (
	"webtyp.com/css"
	"webtyp.com/widget/style"
)

// RenderCSS defines the stylesheet for WeekGrid using only catalog tokens and recipes.
func (w *WeekGrid) RenderCSS() *css.Stylesheet {
	return style.For(w).
		Root(style.As(style.Field), style.Round(style.RadiusMd)).
		Part(PartCorner, style.As(style.Panel), style.Divider(style.SideEnd), style.DividerBelow()).
		Part(PartDays, style.As(style.Panel), style.DividerBelow()).
		Part(PartDayHead, style.Row(style.SpaceNone), style.CenterContent(), style.FontSize(style.TextXs), style.FontWeight(style.WeightBold)).
		Part(PartHours, style.As(style.Panel), style.Divider(style.SideEnd)).
		Part(PartHourLbl, style.FontSize(style.TextXs), style.Glyph(style.Subtle)).
		Part(PartCanvas, style.As(style.Field)).
		Part(PartCol, style.Divider(style.SideStart)).
		Part(PartClosed, style.As(style.Inset)).
		Part(PartBand, style.As(style.Highlight), style.Round(style.RadiusSm), style.FontSize(style.TextXs)).
		Part(PartBandBad, style.As(style.DangerWash), style.Round(style.RadiusSm), style.FontSize(style.TextXs)).
		Part(PartBandTime, style.FontSize(style.TextXs), style.FontWeight(style.WeightBold)).
		Part(PartBandName, style.FontSize(style.TextXs), style.FontWeight(style.WeightBold)).
		Part(PartHandle, style.Glyph(style.Subtle)).
		Part(PartRange, style.FontSize(style.TextXs), style.FontWeight(style.WeightBold), style.Glyph(style.Accent)).
		Stylesheet()
}
