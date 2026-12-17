package buildassets

import (
	"webtyp.com/components/tapinfotip"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the tapinfotip visual contract. The button is a quiet glyph
// with a 24px touch target around it (a help affordance, not a call to action); the
// panel is small, muted text that appears only while open.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&tapinfotip.TapInfotip{}).
		Root(
			widgetstyle.Stack(widgetstyle.Space1),
		).
		// The (i) is as tall as the label text beside it (1em of the button's
		// own font size, the label's size), sits at the end of the line and is
		// coloured quietly (Subtle: the muted text colour, which adapts to light and dark).
		Part(tapinfotip.PartButton,
			widgetstyle.Interactive(widgetstyle.Bare),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.PushEnd(),
			// 24px pressable area (WCAG 2.5.8) around the 1em glyph, drawn size unchanged.
			widgetstyle.HitArea(),
		).
		// A bare glyph is not a box: hover and press recolour the glyph itself
		// (muted → accent) and draw no ring or fill; keyboard focus keeps the
		// accent ring so it stays visible (ui-consistency, «Icon buttons»).
		Cue(widget.Hover, tapinfotip.PartButton, widgetstyle.Glyph(widgetstyle.Accent)).
		Cue(widget.Press, tapinfotip.PartButton, widgetstyle.Glyph(widgetstyle.Accent)).
		Cue(widget.Focus, tapinfotip.PartButton, widgetstyle.As(widgetstyle.AccentOutline)).
		Part(tapinfotip.PartIcon,
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		Part(tapinfotip.PartPanel,
			widgetstyle.Glyph(widgetstyle.Inactive),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.RevealedBy(widget.Open),
		).
		Stylesheet()
}
