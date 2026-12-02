//go:build !wasm

package languagepicker

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widget/style"
)

// RenderCSS: the closed picker is the same quiet pill as themetoggle (Inset,
// full radius) so the two preferences read as one family. The list unfolds
// INSIDE the pill, in the flow, pushing what follows down instead of floating
// over it; a long list (a demo with every language) scrolls inside it.
func (p *LanguagePicker) RenderCSS() *css.Stylesheet {
	return style.For(p).
		Root(
			style.Stack(style.Space1),
			style.As(style.Inset),
			style.Round(style.RadiusFull),
			style.Pad(style.Space1),
			style.Width(style.Full),
		).
		When(widget.Open, "", style.Round(style.RadiusLg)).
		// StartContent: the value and the names read from the leading edge, as
		// a list does; Button() alone would centre them.
		Part(PartTrigger,
			style.Button(style.Subtle),
			style.Row(style.Space2),
			style.StartContent(),
			style.Round(style.RadiusFull),
			style.Width(style.Full),
		).
		Part(PartGlobe, style.IconBox(style.IconSm)).
		Part(PartChevron,
			style.IconBox(style.IconSm),
			style.PushEnd(),
			style.Animate(style.MotionFast),
		).
		When(widget.Open, PartChevron, style.Rotate(style.TurnHalf)).
		Part(PartList,
			style.Stack(style.Space1),
			style.RevealedBy(widget.Open),
			style.Capped(style.ExtentHalf),
			style.Scroll(),
		).
		Part(PartOption,
			style.Button(style.Subtle),
			style.Row(style.Space2),
			style.StartContent(),
			style.Round(style.RadiusFull),
			style.Width(style.Full),
		).
		// PushEnd: the check sits at the row's end, the names stay at its start.
		Part(PartCheck, style.IconBox(style.IconSm), style.PushEnd()).
		// The choice in effect is a raised row, as in themetoggle.
		When(widget.Current, PartOption, style.As(style.Panel)).
		Stylesheet()
}
