// Package photocapture is a live camera with its shutter: the video, the shutter over it and, when the caller
// can close it, a ✕ in its corner. A joystick (or any device the browser sees as a gamepad: a foot switch, an
// endoscope's capture button) takes the photo too, and a small joystick glyph in the corner says whether one is
// ready. The component is photocapture/frontend.PhotoCapture (browser only); its stylesheet and glyphs are
// photocapture/buildassets.RenderCSS and IconSvg (build time only). This root holds what both read: the name, the
// parts and the Identity.
package photocapture

import "webtyp.com/widget"

// NamePhotoCapture is the widget name for photocapture.
const NamePhotoCapture = widget.Name("photocapture")

const (
	PartStage    = widget.Part("stage")    // the box that holds the video and the controls drawn over it
	PartVideo    = widget.Part("video")    // the live picture
	PartControls = widget.Part("controls") // the band along the picture's bottom edge that centres the shutter
	PartShoot    = widget.Part("shoot")    // «Take photo»: the shutter glyph, centred over the picture's bottom
	PartShutter  = widget.Part("shutter")  // the shutter drawing inside PartShoot
	PartJoystick = widget.Part("joystick") // the joystick glyph in the corner; Receded while none is ready
	PartGlyph    = widget.Part("glyph")    // the joystick drawing inside PartJoystick
	PartHelp     = widget.Part("help")     // what the joystick glyph means, shown after it is tapped
	PartError    = widget.Part("error")    // the camera could not open or a photo failed
	PartClose    = widget.Part("close")    // ✕ over the picture's top-end corner, drawn only when the caller passes Close
	PartStatus   = widget.Part("status")   // what happened last, for screen readers only
)

// Identity is the widget identity both sides read: frontend.PhotoCapture embeds it, buildassets styles it with
// style.For(photocapture.Identity{}).
type Identity struct{}

func (Identity) WidgetName() widget.Name { return NamePhotoCapture }
func (Identity) WidgetKind() widget.Kind { return widget.Region }
