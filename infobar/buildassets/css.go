package buildassets

import (
	"webtyp.com/components/infobar"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the stylesheet for infobar.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&infobar.InfoBar{}).
		Root(
			widgetstyle.Row(widgetstyle.Space4),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.HideOverflow(),
		).
		Part(infobar.PartItem,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
		).
		Part(infobar.PartIcon,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.KeepSize(),
		).
		Part(infobar.PartText,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Stylesheet()
}
