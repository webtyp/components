//go:build !wasm

package statgrid

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the stylesheet for statgrid.
func (s *StatGrid) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(s).
		Root(
			widgetstyle.Grid(4, widgetstyle.ColumnMedium, widgetstyle.Space4),
		).
		Part(PartItem,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.CenterContent(),
		).
		Part(PartValue,
			widgetstyle.FontSize(widgetstyle.Text2xl),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(PartLabel,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Stylesheet()
}
