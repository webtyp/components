//go:build !wasm

package datatable

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the datatable visual contract using the style DSL.
func (t *DataTable) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(t).
		Root(
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusNone),
		).
		Part(PartHeader,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusNone),
		).
		Part(PartRow,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Interactive(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusNone),
		).
		Stylesheet()
}
