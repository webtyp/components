//go:build !wasm

package inboxlist

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the inboxlist visual contract using the style DSL.
func (l *InboxList) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(l).
		Root(
			widgetstyle.Fill(),
			widgetstyle.Stack(widgetstyle.SpaceNone),
		).
		Part(PartList,
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(PartRow,
			widgetstyle.Anchor(),
			widgetstyle.Button(widgetstyle.Panel),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(PartTitle,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
		).
		Part(PartTitleUnread,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(PartTime,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(PartPreview,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(PartEmpty,
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.CenterContent(),
		).
		When(widget.Selected, PartRow,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Stylesheet()
}
