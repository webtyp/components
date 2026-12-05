//go:build !wasm

package presencelist

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the presencelist visual contract using the style DSL.
func (l *PresenceList) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(l).
		Root(
			widgetstyle.Fill(),
			widgetstyle.Stack(widgetstyle.SpaceNone),
		).
		Part(PartList,
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(PartRow,
			widgetstyle.Button(widgetstyle.Panel),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.CenterContent(),
		).
		Part(PartDotOnline,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Accent),
		).
		Part(PartDotOffline,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(PartLabel,
			widgetstyle.Grow(),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(PartStatus,
			widgetstyle.VisuallyHidden(),
		).
		Part(PartEmpty,
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}
