package buildassets

import (
	"webtyp.com/components/busybar"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&busybar.BusyBar{}).
		Root(
			widgetstyle.Docked(widgetstyle.Viewport, widgetstyle.EdgeTop, widgetstyle.SideStart, widgetstyle.SpaceNone),
			widgetstyle.Meter(widgetstyle.Space1),
			widgetstyle.HideOverflow(),
			widgetstyle.PassThrough(),
			widgetstyle.Hide(),
		).
		Part(busybar.PartStripe,
			widgetstyle.Slide(),
			widgetstyle.Fill(),
			widgetstyle.As(widgetstyle.Paper),
		).
		When(widget.Busy, "", widgetstyle.Show()).
		Stylesheet()
}
