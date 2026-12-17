package buildassets

import (
	"webtyp.com/components/footerbutton"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the single source of truth for card-footer buttons across
// modules: full-width Grow bars on desktop (50px tall via ControlBox) and exact
// 50px squares on mobile (FontSize TextLg + IconBox IconLg), matching crudview.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&footerbutton.FooterButton{}).
		Root(
			widgetstyle.Button(widgetstyle.Primary),
			widgetstyle.Grow(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
		).
		Part(footerbutton.PartRow,
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.Fill(),
			widgetstyle.Width(widgetstyle.Full),
		).
		Part(footerbutton.PartBack,
			widgetstyle.Button(widgetstyle.AccentInverse),
			widgetstyle.Grow(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
		).
		Part(footerbutton.PartIcon,
			widgetstyle.IconBox(widgetstyle.IconMd),
		).
		On(css.Mobile, "", widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.IconBox(widgetstyle.IconLg)).
		On(css.Mobile, footerbutton.PartBack, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.IconBox(widgetstyle.IconLg)).
		Stylesheet()
}
