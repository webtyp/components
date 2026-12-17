package buildassets

import (
	"webtyp.com/components/composebar"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the composebar visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&composebar.ComposeBar{}).
		Root(
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.KeepSize(),
		).
		Part(composebar.PartInput,
			widgetstyle.Grow(),
			widgetstyle.ControlBox(),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(composebar.PartSend,
			widgetstyle.Button(widgetstyle.Primary),
		).
		Stylesheet()
}
