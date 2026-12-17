package buildassets

import (
	"webtyp.com/components/presencelist"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the presencelist visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&presencelist.PresenceList{}).
		Root(
			widgetstyle.Fill(),
			widgetstyle.Stack(widgetstyle.SpaceNone),
		).
		Part(presencelist.PartList,
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(presencelist.PartRow,
			widgetstyle.Button(widgetstyle.Panel),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.CenterContent(),
		).
		Part(presencelist.PartDotOnline,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Accent),
		).
		Part(presencelist.PartDotOffline,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(presencelist.PartLabel,
			widgetstyle.Grow(),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(presencelist.PartStatus,
			widgetstyle.VisuallyHidden(),
		).
		Part(presencelist.PartEmpty,
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}
