//go:build !wasm

package cellgrid

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func (c *CellGrid) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(c).
		Root(
			widgetstyle.Fill(),
			widgetstyle.FixedGrid(1, widgetstyle.SpaceNone),
		).
		Part(PartCell,
			widgetstyle.Button(widgetstyle.Bare),
			widgetstyle.CenterContent(),
		).
		When(widget.Selected, PartCell,
			widgetstyle.As(widgetstyle.Accent),
		).
		Stylesheet()
}
