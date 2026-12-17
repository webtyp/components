package buildassets

import (
	"webtyp.com/components/datatable"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the datatable visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&datatable.DataTable{}).
		Root(
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusNone),
		).
		Part(datatable.PartHeader,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusNone),
		).
		Part(datatable.PartRow,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Interactive(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusNone),
		).
		Stylesheet()
}
