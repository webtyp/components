//go:build !wasm

package segmentedcontrol

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func (c *SegmentedControl) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(c).
		Root(
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space1),
		).
		Part(PartPill,
			widgetstyle.Button(widgetstyle.Bare),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		When(widget.Selected, PartPill,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Raise(widgetstyle.Raised),
		).
		Stylesheet()
}
