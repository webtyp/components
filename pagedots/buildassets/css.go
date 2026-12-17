package buildassets

import (
	"webtyp.com/components/pagedots"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&pagedots.PageDots{}).
		Root(
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
			widgetstyle.Pad(widgetstyle.Space1),
		).
		Part(pagedots.PartDot,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Interactive(widgetstyle.Inset),
		).
		When(widget.Selected, pagedots.PartDot,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		Stylesheet()
}
