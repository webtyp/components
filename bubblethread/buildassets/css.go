package buildassets

import (
	"webtyp.com/components/bubblethread"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the bubblethread visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&bubblethread.BubbleThread{}).
		Root(
			widgetstyle.Fill(),
			widgetstyle.Stack(widgetstyle.SpaceNone),
		).
		Part(bubblethread.PartThread,
			widgetstyle.Scroll(),
			widgetstyle.Fill(),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Stack(widgetstyle.Space3),
		).
		Part(bubblethread.PartMine,
			widgetstyle.PushEnd(),
			widgetstyle.As(widgetstyle.AccentWash),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(bubblethread.PartTheirs,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(bubblethread.PartAuthor,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(bubblethread.PartBody,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(bubblethread.PartTime,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(bubblethread.PartRead,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(bubblethread.PartEmpty,
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}
