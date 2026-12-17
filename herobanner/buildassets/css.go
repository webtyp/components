package buildassets

import (
	"webtyp.com/components/herobanner"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the visual stylesheet for herobanner.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&herobanner.HeroBanner{}).
		Root(
			widgetstyle.Backdrop(widgetstyle.Parent),
			widgetstyle.Veil(),
			widgetstyle.Pad(widgetstyle.Space8),
			widgetstyle.CenterContent(),
			widgetstyle.Animate(widgetstyle.MotionSlow),
			widgetstyle.HideOverflow(),
		).
		Part(herobanner.PartMedia,
			widgetstyle.Backdrop(widgetstyle.Parent),
			widgetstyle.Fill(),
			widgetstyle.AutoRotate(),
		).
		// Foreground(): PartMedia is a Backdrop(Parent), which pins it at the
		// local stacking level. The caption is in normal flow at z-index auto
		// and therefore paints UNDERNEATH it — invisible as soon as the
		// photograph actually fills the banner.
		Part(herobanner.PartContent,
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.Pad(widgetstyle.Space6),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.Page),
			widgetstyle.Foreground(),
		).
		Part(herobanner.PartTitle,
			widgetstyle.FontSize(widgetstyle.Text2xl),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(herobanner.PartSubtitle,
			widgetstyle.FontSize(widgetstyle.TextLg),
		).
		Part(herobanner.PartActions,
			widgetstyle.Row(widgetstyle.Space3),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}
