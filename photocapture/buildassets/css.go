package buildassets

import (
	"webtyp.com/components/photocapture"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS: the video fills the width at 4:3 (the shape of an endoscope's picture), the buttons sit under it,
// «Take photo» is the action (primary), «Done» is secondary, the status is small muted text.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(photocapture.Identity{}).
		Root(widgetstyle.Stack(widgetstyle.Space2)).
		Part(photocapture.PartVideo, widgetstyle.MediaBox(widgetstyle.Aspect4x3), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(photocapture.PartBar, widgetstyle.Row(widgetstyle.Space2)).
		Part(photocapture.PartShoot, widgetstyle.Button(widgetstyle.Primary)).
		Part(photocapture.PartIcon, widgetstyle.IconBox(widgetstyle.IconMd)).
		Part(photocapture.PartDone, widgetstyle.Button(widgetstyle.Secondary)).
		Part(photocapture.PartStatus, widgetstyle.Glyph(widgetstyle.Subtle), widgetstyle.FontSize(widgetstyle.TextSm)).
		Stylesheet()
}
