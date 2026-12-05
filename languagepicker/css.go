//go:build !wasm

package languagepicker

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS: the closed picker is the same quiet pill as themetoggle (Inset,
// full radius) so the two preferences read as one family. The list unfolds
// INSIDE the pill, in the flow, pushing what follows down instead of floating
// over it; a long list (a demo with every language) scrolls inside it.
func (p *LanguagePicker) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(p).
		Root(
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.Width(widgetstyle.Full),
		).
		When(widget.Open, "", widgetstyle.Round(widgetstyle.RadiusLg)).
		// StartContent: the value and the names read from the leading edge, as
		// a list does; Button() alone would centre them.
		Part(PartTrigger,
			widgetstyle.Button(widgetstyle.Subtle),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.StartContent(),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.Width(widgetstyle.Full),
		).
		Part(PartGlobe, widgetstyle.IconBox(widgetstyle.IconSm)).
		Part(PartChevron,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.PushEnd(),
			widgetstyle.Animate(widgetstyle.MotionFast),
		).
		When(widget.Open, PartChevron, widgetstyle.Rotate(widgetstyle.TurnHalf)).
		Part(PartList,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.Capped(widgetstyle.ExtentHalf),
			widgetstyle.Scroll(),
		).
		Part(PartOption,
			widgetstyle.Button(widgetstyle.Subtle),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.StartContent(),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.Width(widgetstyle.Full),
		).
		// PushEnd: the check sits at the row's end, the names stay at its start.
		Part(PartCheck, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.PushEnd()).
		// The choice in effect is a raised row, as in themetoggle.
		When(widget.Current, PartOption, widgetstyle.As(widgetstyle.Panel)).
		Stylesheet()
}
