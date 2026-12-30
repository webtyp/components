package buildassets

import (
	"webtyp.com/components/mediaviewer"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS styles the viewer: a thin header with the name and the tools as bare glyphs, on the card's own colour,
// over a dim desk that fills the available area (the whole screen in full screen); a document lies on the desk as a
// white sheet with a shadow.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&mediaviewer.MediaViewer{}).
		// The viewer is one surface, header and stage alike: in full screen nothing of the page or the browser's black
		// shows behind its tools.
		Root(
			widgetstyle.Anchor(),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.Fill(),
			widgetstyle.As(widgetstyle.Secondary),
		).
		// Floating tools in the top-right corner inside the viewer, above the document, taking no vertical space.
		Part(mediaviewer.PartHeader,
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.Space2),
			widgetstyle.Glyph(widgetstyle.Inverse),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.OneLine(),
			widgetstyle.KeepSize(),
		).
		Part(mediaviewer.PartTitle,
			widgetstyle.Grow(),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(mediaviewer.PartTools,
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.KeepSize(),
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Raise(widgetstyle.Popover),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space1),
		).
		Part(mediaviewer.PartZoomBtn,
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.HitArea(),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(mediaviewer.PartPrint,
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.HitArea(),
		).
		Part(mediaviewer.PartFull,
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.HitArea(),
		).
		Part(mediaviewer.PartClose,
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.HitArea(),
		).
		Part(mediaviewer.PartIcon,
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		Part(mediaviewer.PartStage,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.Scroll(),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Desk),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		// The document is a sheet of paper on the desk: white, no frame line, lifted by its shadow, as tall as the
		// document (dom FitFrame): it never scrolls inside, the desk scrolls when it does not fit.
		Part(mediaviewer.PartFrame,
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.KeepSize(),
			widgetstyle.As(widgetstyle.Paper),
			widgetstyle.Raise(widgetstyle.Popover),
			widgetstyle.Round(widgetstyle.RadiusSm),
		).
		Part(mediaviewer.PartImage,
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.KeepSize(),
		).
		Part(mediaviewer.PartWhole,
			widgetstyle.FitInside(),
			widgetstyle.Grow(),
		).
		Part(mediaviewer.PartVideo,
			widgetstyle.MediaBox(widgetstyle.Aspect4x3),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(mediaviewer.PartFallback,
			widgetstyle.Stack(widgetstyle.Space3),
			widgetstyle.CenterContent(),
			widgetstyle.Pad(widgetstyle.Space6),
		).
		Part(mediaviewer.PartOpenLink,
			widgetstyle.Button(widgetstyle.Primary),
		).
		Part(mediaviewer.PartEmpty,
			widgetstyle.Glyph(widgetstyle.Inverse),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.CenterContent(),
			widgetstyle.Pad(widgetstyle.Space6),
		).
		Stylesheet()
}
