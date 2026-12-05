//go:build !wasm

package mediaviewer

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS styles the viewer: a single-line header with title and print icon
// over a flexible stage that fills the available area.
func (v *MediaViewer) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(v).
		Root(
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.FillAndGrow(),
		).
		Part(PartHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.OneLine(),
			widgetstyle.DividerBelow(),
			widgetstyle.Pad(widgetstyle.Space2),
		).
		Part(PartTitle,
			widgetstyle.Grow(),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(PartPrint,
			widgetstyle.Button(widgetstyle.Bare),
			widgetstyle.KeepSize(),
		).
		Part(PartIcon,
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		Part(PartStage,
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.FillAndGrow(),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.HideOverflow(),
		).
		Part(PartFrame,
			widgetstyle.FillAndGrow(),
		).
		Part(PartImage,
			widgetstyle.MediaBox(widgetstyle.Aspect4x3),
			widgetstyle.Round(widgetstyle.RadiusMd),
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
