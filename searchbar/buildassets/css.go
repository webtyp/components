package buildassets

import (
	"webtyp.com/components/searchbar"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the search bar's visual contract using the style DSL.
// The searchbar shares InputBox() with form fields and uses a subtle inline
// magnifier glyph in currentColor (no filled IconCap).
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&searchbar.SearchBar{}).
		Root(
			widgetstyle.InputBox(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.HideOverflow(),
			widgetstyle.KeepSize(),
		).
		Part(searchbar.PartIcon,
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Glyph(widgetstyle.Subtle),
			widgetstyle.CenterContent(),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		Part(searchbar.PartGlyph,
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		Part(searchbar.PartInput,
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.Grow(),
		).
		Stylesheet()
}
