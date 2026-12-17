package buildassets

import (
	"webtyp.com/components/themetoggle"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the themetoggle visual contract using style DSL. It has no
// position of its own: where it sits is the host's decision (platformd puts it
// in the user menu).
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&themetoggle.ThemeToggle{}).
		Root(
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.Pad(widgetstyle.Space1),
		).
		// Quiet segments: the control sits inside a menu panel and must not
		// outshine the content around it.
		// Grow: the segments share the width the host gives the control, so in
		// a column beside other preferences it reads as one even bar;
		// CenterContent keeps each glyph in the middle of its share.
		Part(themetoggle.PartOption,
			widgetstyle.Button(widgetstyle.Subtle),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.Grow(),
			widgetstyle.CenterContent(), // a grown segment keeps its glyph in the middle
		).
		Part(themetoggle.PartIcon, widgetstyle.IconBox(widgetstyle.IconSm)).
		// The choice in effect is a raised segment, never a hidden sibling.
		When(widget.Current, themetoggle.PartOption, widgetstyle.As(widgetstyle.Panel)).
		Stylesheet()
}
