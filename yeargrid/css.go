//go:build !wasm

package yeargrid

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widget/style"
)

// RenderCSS defines the YearGrid stylesheet using only catalog tokens and recipes.
func (y *YearGrid) RenderCSS() *css.Stylesheet {
	return style.For(y).
		Root(
			style.Stack(style.Space2),
			style.As(style.Field),
			style.Round(style.RadiusMd),
			style.Pad(style.Space2),
		).
		Part(PartHeader,
			style.Row(style.Space2),
			style.CenterContent(),
		).
		Part(PartNavBtn,
			style.Button(style.Secondary),
			style.PadInline(style.Space2),
			style.FontWeight(style.WeightBold),
		).
		Part(PartYear,
			style.FontSize(style.TextBase),
			style.FontWeight(style.WeightBold),
		).
		Part(PartScroll,
			style.As(style.Field),
			style.Round(style.RadiusSm),
		).
		Part(PartTable,
			style.As(style.Field),
		).
		Part(PartCorner,
			style.As(style.Panel),
			style.Divider(style.SideEnd),
			style.DividerBelow(),
		).
		Part(PartDayHead,
			style.Row(style.SpaceNone),
			style.CenterContent(),
			style.As(style.Panel),
			style.DividerBelow(),
			style.Pad(style.Space1),
			style.FontSize(style.TextXs),
			style.FontWeight(style.WeightBold),
			style.Glyph(style.Subtle),
		).
		Part(PartMonth,
			style.Row(style.SpaceNone),
			style.CenterContent(),
			style.As(style.Panel),
			style.Divider(style.SideEnd),
			style.DividerBelow(),
			style.Pad(style.Space1),
			style.FontSize(style.TextXs),
			style.FontWeight(style.WeightBold),
		).
		Part(PartCell,
			style.Row(style.SpaceNone),
			style.CenterContent(),
			style.As(style.Subtle),
			style.Interactive(style.Subtle),
			style.DividerBelow(),
			style.Divider(style.SideEnd),
			style.Pad(style.Space1),
			style.FontSize(style.TextXs),
		).
		Part(PartCellInvalid,
			style.As(style.Inset),
			style.DividerBelow(),
			style.Divider(style.SideEnd),
		).
		Part(PartCellOff,
			style.As(style.Inset),
			style.DividerBelow(),
			style.Divider(style.SideEnd),
		).
		Part(PartCellHoliday,
			style.As(style.Danger),
			style.FontWeight(style.WeightBold),
		).
		Part(PartCellClosure,
			style.As(style.Highlight),
			style.FontWeight(style.WeightBold),
		).
		When(widget.Current, PartDayHead,
			style.As(style.AccentInverse),
		).
		When(widget.Current, PartMonth,
			style.As(style.AccentInverse),
		).
		When(widget.Current, PartCell,
			style.As(style.AccentOutline),
			style.FontWeight(style.WeightBold),
		).
		When(widget.Current, PartCellOff,
			style.As(style.AccentOutline),
		).
		Part(PartTodayDot,
			style.FontSize(style.TextXs),
		).
		On(css.Mobile, PartDayHead,
			style.Pad(style.Space2),
			style.FontSize(style.TextSm),
		).
		On(css.Mobile, PartMonth,
			style.Pad(style.Space2),
			style.FontSize(style.TextSm),
		).
		On(css.Mobile, PartCell,
			style.Pad(style.Space2),
			style.FontSize(style.TextSm),
		).
		Stylesheet()
}
