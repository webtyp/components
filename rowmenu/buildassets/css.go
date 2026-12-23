package buildassets

import (
	"webtyp.com/components/rowmenu"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the rowmenu visual contract. The panel is a native popover (top layer, positioned by the
// browser from the ⋮ button), so the sheet carries only its look, never its place.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&rowmenu.RowMenu{}).
		Root(widgetstyle.KeepSize()).
		Part(rowmenu.PartTrigger,
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Interactive(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
		).
		Part(rowmenu.PartPanel,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Raise(widgetstyle.Popover),
		).
		Part(rowmenu.PartHeading,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		Part(rowmenu.PartChoices, widgetstyle.Row(widgetstyle.Space1)).
		Part(rowmenu.PartChoice,
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Interactive(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		When(widget.Current, rowmenu.PartChoice, widgetstyle.As(widgetstyle.Accent)).
		Part(rowmenu.PartItem,
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Interactive(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.StartContent(),
		).
		Part(rowmenu.PartItemDanger,
			widgetstyle.As(widgetstyle.DangerWash),
			widgetstyle.Interactive(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.StartContent(),
		).
		Stylesheet()
}
