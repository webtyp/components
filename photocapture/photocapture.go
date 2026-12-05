// Package photocapture is a live camera with its shutter: the video, a «Take photo» button and «Done».
// The component is photocapture/frontend.PhotoCapture (browser only); its stylesheet and glyph are
// photocapture/buildassets.RenderCSS and IconSvg (build time only). This root holds what both read: the name, the
// parts and the Identity.
package photocapture

import "webtyp.com/widget"

// NamePhotoCapture is the widget name for photocapture.
const NamePhotoCapture = widget.Name("photocapture")

const (
	PartVideo  = widget.Part("video")  // the live picture
	PartBar    = widget.Part("bar")    // the row of buttons under it
	PartShoot  = widget.Part("shoot")  // «Take photo»
	PartIcon   = widget.Part("icon")   // the camera glyph inside «Take photo»
	PartDone   = widget.Part("done")   // «Done»
	PartStatus = widget.Part("status") // what happened last, read by screen readers
)

// Identity is the widget identity both sides read: frontend.PhotoCapture embeds it, buildassets styles it with
// style.For(photocapture.Identity{}).
type Identity struct{}

func (Identity) WidgetName() widget.Name { return NamePhotoCapture }
func (Identity) WidgetKind() widget.Kind { return widget.Region }
