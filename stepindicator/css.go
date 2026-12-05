//go:build !wasm

package stepindicator

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS returns the stylesheet for the stepindicator.
func (c *StepIndicator) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(c).
		Root(
			widgetstyle.Row(widgetstyle.Space4),
			widgetstyle.CenterContent(),
		).
		Part(PartStep,
			widgetstyle.Button(widgetstyle.Bare),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
		).
		Part(PartBadge,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.CenterContent(),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(PartLabel,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(PartLine,
			widgetstyle.Grow(),
			widgetstyle.DividerBelow(),
		).
		When(widget.Current, PartStep,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		WhenWithin(widget.Current, PartStep, PartBadge,
			widgetstyle.As(widgetstyle.Primary),
		).
		WhenWithin(widget.Selected, PartStep, PartBadge,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		// En móvil: siempre una sola fila compacta con ScrollRow (edge fade automático de D26 si hay 3+ pasos)
		// y botones compactos, sin envolver a dos filas ni robar altura al contenido del módulo.
		On(css.Mobile, "", widgetstyle.ScrollRow(widgetstyle.Space2), widgetstyle.Width(widgetstyle.Full)).
		On(css.Mobile, PartStep, widgetstyle.ControlBoxCompact(), widgetstyle.Pad(widgetstyle.Space1)).
		Stylesheet()
}
