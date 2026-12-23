package buildassets

import (
	"webtyp.com/components/undobar"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS is the bar that takes the footer's place while a change can be taken back.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&undobar.UndoBar{}).
		Root(widgetstyle.Row(widgetstyle.Space2), widgetstyle.OneLine(), widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.KeepSize()).
		Part(undobar.PartText, widgetstyle.Grow(), widgetstyle.Truncate(), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(undobar.PartButton, widgetstyle.Button(widgetstyle.Primary), widgetstyle.KeepSize()).
		Stylesheet()
}
