package buildassets

import (
	"webtyp.com/components/floatbar"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the FloatBar visual contract using only catalog tokens and recipes.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&floatbar.FloatBar{}).
		Root(
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.OneLine(),
			widgetstyle.Width(widgetstyle.Content),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Raise(widgetstyle.Floating),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.KeepSize(),
		).
		Part(floatbar.PartAction,
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.Interactive(widgetstyle.Subtle),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		Part(floatbar.PartActionActive,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		Part(floatbar.PartIcon,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.KeepSize(),
		).
		Part(floatbar.PartInfo,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Glyph(widgetstyle.Subtle),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.OneLine(),
			widgetstyle.KeepSize(),
		).
		Part(floatbar.PartStatus,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Glyph(widgetstyle.Accent),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.OneLine(),
		).
		Stylesheet()
}
