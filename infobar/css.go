//go:build !wasm

package infobar

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the stylesheet for infobar.
func (ib *InfoBar) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(ib).
		Root(
			widgetstyle.Row(widgetstyle.Space4),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.HideOverflow(),
		).
		Part(PartItem,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
		).
		Part(PartIcon,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.KeepSize(),
		).
		Part(PartText,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Stylesheet()
}
