package buildassets

import (
	"webtyp.com/components/herobanner"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the visual stylesheet for herobanner following public-site-design:
// full-bleed photographic takeover under a bottom-weighted HorizonVeil scrim, oversized
// TextHero display headline directly over the clearing, and calibrated motion.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&herobanner.HeroBanner{}).
		Root(
			widgetstyle.Backdrop(widgetstyle.Parent),
			widgetstyle.HideOverflow(),
		).
		Part(herobanner.PartMedia,
			widgetstyle.Backdrop(widgetstyle.Parent),
			widgetstyle.Fill(),
			widgetstyle.AutoRotate(),
			// The photo drifts behind as the hero leaves the top of the page.
			widgetstyle.ParallaxOnScroll(),
		).
		Part(herobanner.PartScrim,
			widgetstyle.Backdrop(widgetstyle.Parent),
			widgetstyle.HorizonVeil(),
			widgetstyle.Pad(widgetstyle.Space8),
			widgetstyle.CenterContent(),
		).
		On(css.Mobile, herobanner.PartScrim,
			widgetstyle.Pad(widgetstyle.Space4),
		).
		Part(herobanner.PartContent,
			widgetstyle.Stack(widgetstyle.Space4),
			widgetstyle.Width(widgetstyle.Readable),
			widgetstyle.CenterSelf(),
			widgetstyle.CenterContent(),
			widgetstyle.TextCenter(),
			widgetstyle.Foreground(),
		).
		Part(herobanner.PartTitle,
			widgetstyle.FontSize(widgetstyle.TextHero),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(herobanner.PartSubtitle,
			widgetstyle.FontSize(widgetstyle.TextLg),
		).
		Part(herobanner.PartActions,
			widgetstyle.Row(widgetstyle.Space3),
			widgetstyle.CenterContent(),
		).
		Part(herobanner.PartActionPrimary,
			widgetstyle.Button(widgetstyle.Primary),
			widgetstyle.CenterContent(),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.SurfaceMotion(),
		).
		Cue(widget.Hover, herobanner.PartActionPrimary,
			widgetstyle.Lift(),
		).
		Cue(widget.Focus, herobanner.PartActionPrimary,
			widgetstyle.Lift(),
		).
		Part(herobanner.PartActionSecondary,
			widgetstyle.Button(widgetstyle.Secondary),
			widgetstyle.CenterContent(),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.SurfaceMotion(),
		).
		Cue(widget.Hover, herobanner.PartActionSecondary,
			widgetstyle.Lift(),
		).
		Cue(widget.Focus, herobanner.PartActionSecondary,
			widgetstyle.Lift(),
		).
		Stylesheet()
}
