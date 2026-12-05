//go:build !wasm

package searchbar

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the search bar's visual contract using the style DSL.
// The searchbar integrates subtle magnifier and bare input into one cohesive field.
func (s *SearchBar) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(s).
		Root(
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.HideOverflow(),
			widgetstyle.ControlBox(),
			widgetstyle.KeepSize(),
			widgetstyle.As(widgetstyle.Field),
		).
		On(css.Mobile, widget.Part(""),
			widgetstyle.ControlBoxCompact(),
		).
		Part(PartIcon,
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.IconCap(),
		).
		On(css.Mobile, PartIcon,
			widgetstyle.IconCapCompact(),
		).
		Part(PartInput,
			widgetstyle.As(widgetstyle.Bare),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.Grow(),
		).
		Stylesheet()
}
