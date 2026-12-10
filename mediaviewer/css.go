//go:build !wasm

package mediaviewer

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS styles the viewer: a thin header with the name and the tools as bare glyphs over a flexible stage that
// fills the available area (the whole screen in full screen).
func (v *MediaViewer) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(v).
		// The viewer is one surface, header and stage alike: in full screen nothing of the page or the browser's black
		// shows behind its tools.
		Root(
			widgetstyle.Anchor(),
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.Fill(),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		// One thin row over the picture, with no box of its own: the name, then the tools as bare glyphs.
		Part(PartHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.OneLine(),
			widgetstyle.PadInline(widgetstyle.Space1),
			widgetstyle.KeepSize(),
		).
		Part(PartTitle,
			widgetstyle.Grow(),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(PartTools,
			widgetstyle.Row(widgetstyle.Space3),
			widgetstyle.KeepSize(),
		).
		Part(PartZoomBtn,
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.HitArea(),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(PartPrint,
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.HitArea(),
		).
		Part(PartFull,
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.HitArea(),
		).
		Part(PartClose,
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.HitArea(),
		).
		Part(PartIcon,
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		Part(PartStage,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.Scroll(),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(PartFrame,
			widgetstyle.FillAndGrow(),
		).
		Part(PartImage,
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.KeepSize(),
		).
		Part(PartWhole,
			widgetstyle.FitInside(),
			widgetstyle.Grow(),
		).
		Part(PartVideo,
			widgetstyle.MediaBox(widgetstyle.Aspect4x3),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(PartFallback,
			widgetstyle.Stack(widgetstyle.Space3),
			widgetstyle.CenterContent(),
			widgetstyle.Pad(widgetstyle.Space6),
		).
		Part(PartOpenLink,
			widgetstyle.Button(widgetstyle.Primary),
		).
		Part(PartEmpty,
			widgetstyle.Glyph(widgetstyle.Subtle),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.CenterContent(),
			widgetstyle.Pad(widgetstyle.Space6),
		).
		Stylesheet()
}
