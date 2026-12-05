//go:build !wasm

package yeargrid

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the YearGrid stylesheet using only catalog tokens and recipes.
func (y *YearGrid) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(y).
		Root(
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space2),
		).
		Part(PartHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Part(PartNavBtn,
			widgetstyle.Button(widgetstyle.Secondary),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(PartYear,
			widgetstyle.FontSize(widgetstyle.TextBase),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(PartScroll,
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusSm),
		).
		Part(PartTable,
			widgetstyle.As(widgetstyle.Field),
		).
		Part(PartCorner,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.DividerBelow(),
		).
		Part(PartDayHead,
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.DividerBelow(),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		Part(PartMonth,
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.DividerBelow(),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(PartCell,
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.Interactive(widgetstyle.Subtle),
			widgetstyle.DividerBelow(),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
		).
		Part(PartCellInvalid,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.DividerBelow(),
			widgetstyle.Divider(widgetstyle.SideEnd),
		).
		Part(PartCellOff,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.DividerBelow(),
			widgetstyle.Divider(widgetstyle.SideEnd),
		).
		Part(PartCellHoliday,
			widgetstyle.As(widgetstyle.Danger),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(PartCellClosure,
			widgetstyle.As(widgetstyle.Highlight),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		When(widget.Current, PartDayHead,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		When(widget.Current, PartMonth,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		When(widget.Current, PartCell,
			widgetstyle.As(widgetstyle.AccentOutline),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		When(widget.Current, PartCellOff,
			widgetstyle.As(widgetstyle.AccentOutline),
		).
		Part(PartTodayDot,
			widgetstyle.FontSize(widgetstyle.TextXs),
		).
		On(css.Mobile, PartDayHead,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		On(css.Mobile, PartMonth,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		On(css.Mobile, PartCell,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Stylesheet()
}
