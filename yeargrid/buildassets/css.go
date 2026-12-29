package buildassets

import (
	"webtyp.com/components/yeargrid"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the YearGrid stylesheet using only catalog tokens and recipes.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&yeargrid.YearGrid{}).
		Root(
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space2),
		).
		Part(yeargrid.PartHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Part(yeargrid.PartNavBtn,
			widgetstyle.Button(widgetstyle.Secondary),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(yeargrid.PartYear,
			widgetstyle.FontSize(widgetstyle.TextBase),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(yeargrid.PartScroll,
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusSm),
		).
		Part(yeargrid.PartTable,
			widgetstyle.As(widgetstyle.Field),
		).
		Part(yeargrid.PartCorner,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.DividerBelow(),
		).
		Part(yeargrid.PartDayHead,
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.DividerBelow(),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		Part(yeargrid.PartMonth,
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.DividerBelow(),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(yeargrid.PartCell,
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.Interactive(widgetstyle.Subtle),
			widgetstyle.DividerBelow(),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
		).
		Part(yeargrid.PartCellInvalid,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.DividerBelow(),
			widgetstyle.Divider(widgetstyle.SideEnd),
		).
		Part(yeargrid.PartCellOff,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.DividerBelow(),
			widgetstyle.Divider(widgetstyle.SideEnd),
		).
		Part(yeargrid.PartCellHoliday,
			widgetstyle.As(widgetstyle.Danger),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(yeargrid.PartCellClosure,
			widgetstyle.As(widgetstyle.Highlight),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		When(widget.Current, yeargrid.PartDayHead,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		When(widget.Current, yeargrid.PartMonth,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		When(widget.Current, yeargrid.PartCell,
			widgetstyle.As(widgetstyle.AccentOutline),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		When(widget.Current, yeargrid.PartCellOff,
			widgetstyle.As(widgetstyle.AccentOutline),
		).
		Part(yeargrid.PartTodayDot,
			widgetstyle.FontSize(widgetstyle.TextXs),
		).
		// The tip floats over whatever is beside the day, so it is the page turned inside out: readable on any of it.
		Part(yeargrid.PartTip,
			widgetstyle.As(widgetstyle.Inverse),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Raise(widgetstyle.Popover),
		).
		On(css.Mobile, yeargrid.PartDayHead,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		On(css.Mobile, yeargrid.PartMonth,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		On(css.Mobile, yeargrid.PartCell,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Stylesheet()
}
