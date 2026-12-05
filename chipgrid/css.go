//go:build !wasm

package chipgrid

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS lays the chips in a row that wraps, packed to the start: each chip
// is as wide as its label ("09:30" or "Traumatología"), so a long label is
// never clipped and three chips do not spread across the whole width. The
// picked chip takes the primary surface, a disabled one the inactive look.
func (g *ChipGrid) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(g).
		Root(widgetstyle.Row(widgetstyle.Space2)).
		Part(PartChip,
			widgetstyle.Button(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(PartEmpty,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		When(widget.Selected, PartChip, widgetstyle.As(widgetstyle.Accent)).
		When(widget.Disabled, PartChip, widgetstyle.As(widgetstyle.Inactive)).
		Stylesheet()
}
