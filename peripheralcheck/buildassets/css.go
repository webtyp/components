package buildassets

import (
	"webtyp.com/components/peripheralcheck"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS: the camera beside the cards, one column on a phone. The cards sit side by side, each a panel whose count is
// the display size (read from where the machine stands, about 3 m); the count lights in the accent colour right after
// it grows, and a device that is not there recedes, so a glance tells which one answers. The last capture goes under
// the cards, at most half the screen tall, so the counts stay in view.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&peripheralcheck.PeripheralCheck{}).
		Root(widgetstyle.Grid(2, widgetstyle.ColumnMedium, widgetstyle.Space4)).
		Part(peripheralcheck.PartNote, widgetstyle.SpanFull(), widgetstyle.Glyph(widgetstyle.Subtle), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(peripheralcheck.PartCamera, widgetstyle.Stack(widgetstyle.Space3)).
		Part(peripheralcheck.PartDevices, widgetstyle.Grid(2, widgetstyle.ColumnNarrow, widgetstyle.Space3)).
		Part(peripheralcheck.PartDevice, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.Pad(widgetstyle.Space4)).
		When(widget.Receded, peripheralcheck.PartDevice, widgetstyle.Recede(widgetstyle.Dim)).
		Part(peripheralcheck.PartName, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(peripheralcheck.PartState, widgetstyle.FontSize(widgetstyle.TextLg)).
		Part(peripheralcheck.PartDetail, widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(peripheralcheck.PartCount, widgetstyle.FontSize(widgetstyle.TextDisplay), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		When(widget.RecentlyChanged, peripheralcheck.PartCount, widgetstyle.Glyph(widgetstyle.Accent)).
		Part(peripheralcheck.PartLast, widgetstyle.SpanFull(), widgetstyle.Width(widgetstyle.Full),
			widgetstyle.MediaBox(widgetstyle.Aspect4x3), widgetstyle.Capped(widgetstyle.ExtentHalf), widgetstyle.Round(widgetstyle.RadiusMd)).
		Stylesheet()
}
