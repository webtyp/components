package buildassets

import (
	"webtyp.com/components/languagepicker"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS: the closed picker is the same quiet pill as themetoggle (Inset,
// full radius) so the two preferences read as one family. The list unfolds
// INSIDE the pill, in the flow, pushing what follows down instead of floating
// over it; a long list (a demo with every language) scrolls inside it.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&languagepicker.LanguagePicker{}).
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
		Part(languagepicker.PartTrigger,
			widgetstyle.Button(widgetstyle.Subtle),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.StartContent(),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.Width(widgetstyle.Full),
		).
		Part(languagepicker.PartGlobe, widgetstyle.IconBox(widgetstyle.IconSm)).
		Part(languagepicker.PartChevron,
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.PushEnd(),
			widgetstyle.Animate(widgetstyle.MotionFast),
		).
		When(widget.Open, languagepicker.PartChevron, widgetstyle.Rotate(widgetstyle.TurnHalf)).
		Part(languagepicker.PartList,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.Capped(widgetstyle.ExtentHalf),
			widgetstyle.Scroll(),
		).
		Part(languagepicker.PartOption,
			widgetstyle.Button(widgetstyle.Subtle),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.StartContent(),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.Width(widgetstyle.Full),
		).
		// PushEnd: the check sits at the row's end, the names stay at its start.
		Part(languagepicker.PartCheck, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.PushEnd()).
		// The choice in effect is a raised row, as in themetoggle.
		When(widget.Current, languagepicker.PartOption, widgetstyle.As(widgetstyle.Panel)).
		Stylesheet()
}
