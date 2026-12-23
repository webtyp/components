package buildassets

import (
	"webtyp.com/components/statgrid"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the stylesheet for statgrid.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&statgrid.StatGrid{}).
		Root(
			widgetstyle.Grid(4, widgetstyle.ColumnMedium, widgetstyle.Space4),
		).
		Part(statgrid.PartItem,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Pad(widgetstyle.Space6),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Raise(widgetstyle.Raised),
			widgetstyle.CenterContent(),
		).
		Part(statgrid.PartValue,
			widgetstyle.FontSize(widgetstyle.Text2xl),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Glyph(widgetstyle.Primary),
		).
		Part(statgrid.PartLabel,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		Stylesheet()
}
