package buildassets

import (
	"webtyp.com/components/photocapture"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS: the video fills the width at 4:3 (the shape of an endoscope's picture), at most half the screen so the
// attachments under it stay in view. The shutter is the glyph every phone camera shows (a white ring around a white disc),
// centred over the bottom of the picture; the ✕ that closes the camera sits in the picture's top-end corner, the same
// black ✕ the attachment tiles carry. The joystick is a bare glyph over the top-start corner: muted while no joystick is ready,
// in the selection colour once one is, with no box around it. Its help and the errors are small text under the
// picture; the status line is for screen readers only.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&photocapture.PhotoCapture{}).
		Root(widgetstyle.Stack(widgetstyle.Space2)).
		Part(photocapture.PartStage, widgetstyle.Anchor(), widgetstyle.MediaBox(widgetstyle.Aspect4x3),
			widgetstyle.Width(widgetstyle.Full), widgetstyle.Capped(widgetstyle.ExtentHalf), widgetstyle.CenterSelf()).
		Part(photocapture.PartVideo, widgetstyle.Backdrop(widgetstyle.Parent), widgetstyle.Width(widgetstyle.Full),
			widgetstyle.Fill(), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(photocapture.PartControls, widgetstyle.Row(widgetstyle.SpaceNone), widgetstyle.CenterContent(),
			widgetstyle.Width(widgetstyle.Full), widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeBottom, widgetstyle.SideStart, widgetstyle.SpaceNone)).
		Part(photocapture.PartShoot, widgetstyle.Interactive(widgetstyle.Bare), widgetstyle.Glyph(widgetstyle.AccentInverse),
			widgetstyle.FontSize(widgetstyle.Text2xl), widgetstyle.Round(widgetstyle.RadiusFull)).
		Part(photocapture.PartShutter, widgetstyle.IconBox(widgetstyle.IconLg)).
		Part(photocapture.PartClose, widgetstyle.Button(widgetstyle.Inverse), widgetstyle.IconCapCompact(),
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.Space2)).
		Part(photocapture.PartJoystick, widgetstyle.Interactive(widgetstyle.Bare), widgetstyle.Glyph(widgetstyle.Accent),
			widgetstyle.HitArea(),
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeTop, widgetstyle.SideStart, widgetstyle.Space3)).
		When(widget.Receded, photocapture.PartJoystick, widgetstyle.Glyph(widgetstyle.Inactive)).
		Cue(widget.Focus, photocapture.PartJoystick, widgetstyle.As(widgetstyle.AccentOutline)).
		Part(photocapture.PartGlyph, widgetstyle.IconBox(widgetstyle.IconLg)).
		Part(photocapture.PartHelp, widgetstyle.Glyph(widgetstyle.Subtle), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(photocapture.PartError, widgetstyle.Glyph(widgetstyle.Danger), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(photocapture.PartStatus, widgetstyle.VisuallyHidden()).
		Stylesheet()
}
