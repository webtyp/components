package buildassets

import (
	"webtyp.com/components/contentcard"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the visual sheet for contentcard.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&contentcard.ContentCard{}).
		Root(
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Raise(widgetstyle.Raised),
		).
		Part(contentcard.PartHeader,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Heading(),
		).
		Part(contentcard.PartBody,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Fill(),
		).
		Part(contentcard.PartFooter,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Inset),
		).
		Stylesheet()
}
