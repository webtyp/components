package buildassets

import (
	"webtyp.com/components/inboxlist"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the inboxlist visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&inboxlist.InboxList{}).
		Root(
			widgetstyle.Fill(),
			widgetstyle.Stack(widgetstyle.SpaceNone),
		).
		Part(inboxlist.PartList,
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(inboxlist.PartRow,
			widgetstyle.Anchor(),
			widgetstyle.Button(widgetstyle.Panel),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(inboxlist.PartTitle,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
		).
		Part(inboxlist.PartTitleUnread,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(inboxlist.PartTime,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(inboxlist.PartPreview,
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(inboxlist.PartEmpty,
			widgetstyle.Pad(widgetstyle.Space4),
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.CenterContent(),
		).
		When(widget.Selected, inboxlist.PartRow,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Stylesheet()
}
