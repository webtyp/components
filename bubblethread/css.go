//go:build !wasm

package bubblethread

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the bubblethread visual contract using the style DSL.
func (t *BubbleThread) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(t).
		Root(
			widgetstyle.Fill(),
			widgetstyle.Stack(widgetstyle.SpaceNone),
		).
		Part(PartThread,
			widgetstyle.Scroll(),
			widgetstyle.Fill(),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Stack(widgetstyle.Space3),
		).
		Part(PartMine,
			widgetstyle.PushEnd(),
			widgetstyle.As(widgetstyle.AccentWash),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(PartTheirs,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(PartAuthor,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(PartBody,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(PartTime,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(PartRead,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(PartEmpty,
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}
