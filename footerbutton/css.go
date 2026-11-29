//go:build !wasm

package footerbutton

import (
	"webtyp.com/css"
	"webtyp.com/widget/style"
)

// RenderCSS defines the single source of truth for card-footer buttons across
// modules: full-width Grow bars on desktop (50px tall via ControlBox) and exact
// 50px squares on mobile (FontSize TextLg + IconBox IconLg), matching crudview.
func (b *FooterButton) RenderCSS() *css.Stylesheet {
	return style.For(b).
		Root(
			style.Button(style.Primary),
			style.Grow(),
			style.Row(style.SpaceNone),
			style.CenterContent(),
		).
		Part(PartRow,
			style.Row(style.Space1),
			style.Fill(),
			style.Width(style.Full),
		).
		Part(PartBack,
			style.Button(style.AccentInverse),
			style.Grow(),
			style.Row(style.SpaceNone),
			style.CenterContent(),
		).
		Part(PartIcon,
			style.IconBox(style.IconMd),
		).
		On(css.Mobile, "", style.FontSize(style.TextLg), style.IconBox(style.IconLg)).
		On(css.Mobile, PartBack, style.FontSize(style.TextLg), style.IconBox(style.IconLg)).
		Stylesheet()
}
