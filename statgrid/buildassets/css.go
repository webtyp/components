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
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.CenterContent(),
		).
		Part(statgrid.PartValue,
			widgetstyle.FontSize(widgetstyle.Text2xl),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(statgrid.PartLabel,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Stylesheet()
}
