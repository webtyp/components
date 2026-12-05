//go:build !wasm

package composebar

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the composebar visual contract using the style DSL.
func (c *ComposeBar) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(c).
		Root(
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.KeepSize(),
		).
		Part(PartInput,
			widgetstyle.Grow(),
			widgetstyle.ControlBox(),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(PartSend,
			widgetstyle.Button(widgetstyle.Primary),
		).
		Stylesheet()
}
