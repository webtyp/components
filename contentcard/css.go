//go:build !wasm

package contentcard

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the visual sheet for contentcard.
func (c *ContentCard) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(c).
		Root(
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Raise(widgetstyle.Raised),
		).
		Part(PartHeader,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Heading(),
		).
		Part(PartBody,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Fill(),
		).
		Part(PartFooter,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Inset),
		).
		Stylesheet()
}
