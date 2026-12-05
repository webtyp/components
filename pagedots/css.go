//go:build !wasm

package pagedots

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func (p *PageDots) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(p).
		Root(
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
			widgetstyle.Pad(widgetstyle.Space1),
		).
		Part(PartDot,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Interactive(widgetstyle.Inset),
		).
		When(widget.Selected, PartDot,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		Stylesheet()
}
