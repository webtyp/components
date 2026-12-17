package buildassets

import (
	"webtyp.com/components/segmentedcontrol"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&segmentedcontrol.SegmentedControl{}).
		Root(
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space1),
		).
		Part(segmentedcontrol.PartPill,
			widgetstyle.Button(widgetstyle.Bare),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		When(widget.Selected, segmentedcontrol.PartPill,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Raise(widgetstyle.Raised),
		).
		Stylesheet()
}
