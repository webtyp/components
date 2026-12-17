package buildassets

import (
	"webtyp.com/components/stepindicator"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS returns the stylesheet for the stepindicator.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&stepindicator.StepIndicator{}).
		Root(
			widgetstyle.Row(widgetstyle.Space4),
			widgetstyle.CenterContent(),
		).
		Part(stepindicator.PartStep,
			widgetstyle.Button(widgetstyle.Bare),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
		).
		Part(stepindicator.PartBadge,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.CenterContent(),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(stepindicator.PartLabel,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(stepindicator.PartLine,
			widgetstyle.Grow(),
			widgetstyle.DividerBelow(),
		).
		When(widget.Current, stepindicator.PartStep,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		WhenWithin(widget.Current, stepindicator.PartStep, stepindicator.PartBadge,
			widgetstyle.As(widgetstyle.Primary),
		).
		WhenWithin(widget.Selected, stepindicator.PartStep, stepindicator.PartBadge,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		// En móvil: siempre una sola fila compacta con ScrollRow (edge fade automático de D26 si hay 3+ pasos)
		// y botones compactos, sin envolver a dos filas ni robar altura al contenido del módulo.
		On(css.Mobile, "", widgetstyle.ScrollRow(widgetstyle.Space2), widgetstyle.Width(widgetstyle.Full)).
		On(css.Mobile, stepindicator.PartStep, widgetstyle.ControlBoxCompact(), widgetstyle.Pad(widgetstyle.Space1)).
		Stylesheet()
}
