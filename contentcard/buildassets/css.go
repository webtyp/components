package buildassets

import (
	"webtyp.com/components/contentcard"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the visual sheet for contentcard following public-site-design:
// edge-to-edge 16:9 media header with smooth lens zoom, brisk tactile card lift on hover/focus,
// and a scroll-driven arrival (AppearOnScroll).
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&contentcard.ContentCard{}).
		Root(
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Raise(widgetstyle.Raised),
			widgetstyle.HideOverflow(),
			widgetstyle.SurfaceMotion(),
			// Each card rises into place as it enters the screen, one after the
			// other as the reader scrolls down the grid.
			widgetstyle.AppearOnScroll(),
		).
		Cue(widget.Hover, "",
			widgetstyle.Lift(),
			widgetstyle.Raise(widgetstyle.Popover),
		).
		Cue(widget.Focus, "",
			widgetstyle.Lift(),
			widgetstyle.Raise(widgetstyle.Popover),
		).
		Part(contentcard.PartHeader,
			widgetstyle.MediaBox(widgetstyle.Aspect16x9),
			widgetstyle.KeepSize(),
			widgetstyle.HideOverflow(),
			widgetstyle.SurfaceMotion(),
		).
		CueWithin(widget.Hover, "", contentcard.PartHeader,
			widgetstyle.Zoom(),
		).
		CueWithin(widget.Focus, "", contentcard.PartHeader,
			widgetstyle.Zoom(),
		).
		Part(contentcard.PartBody,
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.FillAndGrow(),
		).
		Part(contentcard.PartFooter,
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.As(widgetstyle.Inset),
		).
		Stylesheet()
}
