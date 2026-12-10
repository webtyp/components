//go:build !wasm

package searchbar

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the search bar's visual contract using the style DSL.
// The searchbar shares InputBox() with form fields and uses a subtle inline
// magnifier glyph in currentColor (no filled IconCap).
func (s *SearchBar) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(s).
		Root(
			widgetstyle.InputBox(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.HideOverflow(),
			widgetstyle.KeepSize(),
		).
		Part(PartIcon,
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.Glyph(widgetstyle.Subtle),
			widgetstyle.CenterContent(),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		Part(PartGlyph,
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		Part(PartInput,
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.Grow(),
		).
		Stylesheet()
}
