package buildassets

import (
	"webtyp.com/components/chipgrid"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS lays the chips in a row that wraps, packed to the start: each chip
// is as wide as its label ("09:30" or "Traumatología"), so a long label is
// never clipped and three chips do not spread across the whole width. The
// picked chip takes the primary surface, a disabled one the inactive look.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&chipgrid.ChipGrid{}).
		Root(widgetstyle.Row(widgetstyle.Space2)).
		Part(chipgrid.PartChip,
			widgetstyle.Button(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(chipgrid.PartEmpty,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		When(widget.Selected, chipgrid.PartChip, widgetstyle.As(widgetstyle.Accent)).
		When(widget.Disabled, chipgrid.PartChip, widgetstyle.As(widgetstyle.Inactive)).
		Stylesheet()
}
