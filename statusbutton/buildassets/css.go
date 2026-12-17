package buildassets

import (
	"webtyp.com/components/statusbutton"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS: an integrated header pill with a leading severity dot and an inline
// conditional counter, hidden while there is nothing to say.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&statusbutton.StatusButton{}).
		Root(
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
			widgetstyle.PadInline(widgetstyle.Space3),
			widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space1),
			widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space1),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.PrimaryInset),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(statusbutton.PartInteractive,
			widgetstyle.Interactive(widgetstyle.PrimaryInset),
		).
		Part(statusbutton.PartError,
			widgetstyle.As(widgetstyle.Danger),
		).
		Part(statusbutton.PartDot,
			widgetstyle.Pad(widgetstyle.Space1),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.KeepSize(),
			widgetstyle.As(widgetstyle.Warning),
		).
		Part(statusbutton.PartDotError,
			widgetstyle.As(widgetstyle.Notice),
		).
		Part(statusbutton.PartLabel,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.OneLine(),
		).
		Part(statusbutton.PartCount,
			widgetstyle.As(widgetstyle.Warning),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.PadInline(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
			widgetstyle.RevealedBy(widget.Open),
		).
		Part(statusbutton.PartCountError,
			widgetstyle.As(widgetstyle.Notice),
		).
		Stylesheet()
}
