//go:build !wasm

package floatbar

import (
	"webtyp.com/css"
	"webtyp.com/widget/style"
)

// RenderCSS defines the FloatBar visual contract using only catalog tokens and recipes.
func (f *FloatBar) RenderCSS() *css.Stylesheet {
	return style.For(f).
		Root(
			style.Row(style.Space1),
			style.OneLine(),
			style.Width(style.Content),
			style.CenterContent(),
			style.As(style.Panel),
			style.Round(style.RadiusMd),
			style.Raise(style.Floating),
			style.Pad(style.Space1),
			style.KeepSize(),
		).
		Part(PartAction,
			style.Row(style.Space1),
			style.CenterContent(),
			style.As(style.Subtle),
			style.Interactive(style.Subtle),
			style.Round(style.RadiusSm),
			style.Pad(style.Space1),
			style.FontSize(style.TextXs),
			style.FontWeight(style.WeightBold),
			style.KeepSize(),
		).
		Part(PartActionActive,
			style.As(style.AccentInverse),
		).
		Part(PartIcon,
			style.IconBox(style.IconSm),
			style.KeepSize(),
		).
		Part(PartInfo,
			style.FontSize(style.TextXs),
			style.FontWeight(style.WeightBold),
			style.Glyph(style.Subtle),
			style.PadInline(style.Space2),
			style.Divider(style.SideEnd),
			style.OneLine(),
			style.KeepSize(),
		).
		Part(PartStatus,
			style.FontSize(style.TextXs),
			style.FontWeight(style.WeightBold),
			style.Glyph(style.Accent),
			style.PadInline(style.Space2),
			style.OneLine(),
		).
		Stylesheet()
}
