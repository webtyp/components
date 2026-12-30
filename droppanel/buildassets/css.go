package buildassets

import (
	"webtyp.com/components/droppanel"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the droppanel visual contract. The browser places the panel from its control, so the sheet carries only
// its look, never its place.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&droppanel.DropPanel{}).
		Root(widgetstyle.KeepSize()).
		// Capped + the body's Scroll() are a PAIR (see Capped): a long list scrolls inside, the title stays.
		Part(droppanel.PartPanel,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Raise(widgetstyle.Popover),
			widgetstyle.Capped(widgetstyle.ExtentHalf),
		).
		Part(droppanel.PartTitle,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		Part(droppanel.PartBody, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.Scroll()).
		Stylesheet()
}
