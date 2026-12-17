package buildassets

import (
	"webtyp.com/components/cellgrid"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&cellgrid.CellGrid{}).
		Root(
			widgetstyle.Fill(),
			widgetstyle.FixedGrid(1, widgetstyle.SpaceNone),
		).
		Part(cellgrid.PartCell,
			widgetstyle.Button(widgetstyle.Bare),
			widgetstyle.CenterContent(),
		).
		When(widget.Selected, cellgrid.PartCell,
			widgetstyle.As(widgetstyle.Accent),
		).
		Stylesheet()
}
