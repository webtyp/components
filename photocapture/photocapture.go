// Package frontend is the browser side of webtyp.com/components/photocapture: a live camera with a round shutter
// over the picture and, when the caller passes Close, a ✕ in the picture's top-end corner. Each photo reaches the caller as JPEG bytes.
// A joystick takes the photo too: any button of any device the browser sees as a gamepad (a foot switch, the
// endoscope's own button) does what the shutter does, and the glyph in the corner turns green once one is ready.
//
//	capture := &frontend.PhotoCapture{
//		PhotoTaken: func(photo []byte) { attachments.Add(photo) },
//	}
package photocapture

import (
	. "webtyp.com/dom"
	"webtyp.com/gamepad"
	"webtyp.com/icons/joystick"
	"webtyp.com/icons/shutter"
	"webtyp.com/lang"
	"webtyp.com/media"
	"webtyp.com/widget"
)

var (
	clsRoot     = NamePhotoCapture.Root()
	clsStage    = NamePhotoCapture.Class(PartStage)
	clsVideo    = NamePhotoCapture.Class(PartVideo)
	clsControls = NamePhotoCapture.Class(PartControls)
	clsShoot    = NamePhotoCapture.Class(PartShoot)
	clsShutter  = NamePhotoCapture.Class(PartShutter)
	clsGlyph    = NamePhotoCapture.Class(PartGlyph)
	clsJoystick = NamePhotoCapture.Class(PartJoystick)
	clsHelp     = NamePhotoCapture.Class(PartHelp)
	clsError    = NamePhotoCapture.Class(PartError)
	clsClose    = NamePhotoCapture.Class(PartClose)
	clsStatus   = NamePhotoCapture.Class(PartStatus)
)

const (
	textTakePhoto         lang.Text = "Take photo"
	textCloseCamera       lang.Text = "Close camera"
	textCameraStarting    lang.Text = "Starting the camera"
	textCameraReady       lang.Text = "Camera ready"
	textPhotoTaken        lang.Text = "Photo taken"
	textCameraUnavailable lang.Text = "Camera unavailable. You can drop the photos on the attachments field."
	textPhotoFailed       lang.Text = "Could not take the photo"
	textJoystickReady     lang.Text = "Joystick ready: any of its buttons takes the photo"
	textJoystickNone      lang.Text = "Using a joystick? Press one of its buttons to turn it on"
)

// Video element attributes: play inline without sound, start by itself.
const (
	attrAutoplay    = "autoplay"
	attrMuted       = "muted"
	attrPlaysInline = "playsinline"
	attrOn          = ""
	attrTrue        = "true"
	attrFalse       = "false"
)

// PhotoCapture is the live camera. PhotoTaken receives each photo. Close is optional: when set, a ✕ over the
// picture's top-end corner turns the camera off and calls it (the caller takes the component off the screen); when
// nil there is no ✕. PhotoSize is how big each photo is: media.SmallerPhoto (the zero value) or media.FullQualityPhoto
// for pictures examined closely. The camera opens when the component is drawn and closes when it leaves.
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

type PhotoCapture struct {
	Element // value embed — NEVER pointer (TinyGo heap constraint)

	PhotoTaken func(photo []byte)
	Close      func()
	PhotoSize  media.PhotoSize
	// JoystickPressed is optional: it runs with the button's index (0 is the first) on each joystick press, besides
	// the photo the press takes; a check screen uses it to say which button the person pressed.
	JoystickPressed func(button int)
	// CameraChanged is optional: it runs when the camera turns on (live, with the size of its picture) and when it
	// cannot open (not live, 0, 0); a check screen uses it to show whether the camera works.
	CameraChanged func(live bool, width, height int)
	// JoystickChanged is optional: it runs with whether a joystick is ready, when the component starts and each time
	// one is connected or disconnected.
	JoystickChanged func(connected bool)

	stream   *media.Stream
	opening  int // counts the camera requests: a request answered after a newer one is dropped
	pads     *gamepad.Watcher
	videoID  string
	ready    *SignalBool
	joystick *SignalBool // a joystick is ready
	helpOpen *SignalBool // the joystick help is shown
	status   *SignalString
	problem  *SignalString // the visible error, empty while there is none
}

// Init asks for the camera (the browser shows its permission prompt the first time) and starts listening to the
// joysticks. Calling it again (the screen came back) does both again: they stopped when the component left.
func (c *PhotoCapture) Init(ctx Ctx) {
	if c.status == nil {
		c.ready = NewBool(false)
		c.joystick = NewBool(false)
		c.helpOpen = NewBool(false)
		c.status = NewString("")
		c.problem = NewString("")
		c.videoID = NewElement("video").GetID()
	}
	c.close() // drawn again without leaving first: the previous camera and joystick watch stop here
	c.problem.Set("")
	c.status.Set(lang.Translate(textCameraStarting).String())
	c.pads = gamepad.Watch(gamepad.Handlers{
		ButtonPressed:     c.joystickPressed,
		ConnectionChanged: c.joystickChanged,
	})
	c.joystickChanged(c.pads.Connected())
	if ctx != nil {
		ctx.OnCleanup(c.close)
	}
	go c.open(c.opening) // close counted it: a request still pending from before is now stale
}

// Render draws the picture with the shutter, the joystick glyph and (when Close is set) the ✕ over it, the joystick
// help, the error line and the status line for screen readers.
func (c *PhotoCapture) Render() *Element {
	stage := NewElement("div").Set(clsStage.AsAttr())
	root := NewElement("section").Set(clsRoot.AsAttr()).
		Child(
			stage.Child(
				NewElement("video").ID(c.videoID).Set(clsVideo.AsAttr()).
					Attr(attrAutoplay, attrOn).Attr(attrMuted, attrOn).Attr(attrPlaysInline, attrOn),
				NewElement("button").Set(clsJoystick.AsAttr()).
					Attr("type", "button").
					BindAttrFunc("aria-label", c.joystickText).
					BindAttrFunc("aria-expanded", c.helpShown).
					BindStateFunc(widget.Receded, c.noJoystick).
					Child(joystick.Ref.Render(string(clsGlyph))).
					OnClick(func(Event) { c.helpOpen.Toggle() }),
				NewElement("div").Set(clsControls.AsAttr()).Child(
					NewElement("button").Set(clsShoot.AsAttr()).
						Attr("type", "button").
						Attr("aria-label", lang.Translate(textTakePhoto).String()).
						BindAttrFunc("aria-disabled", c.disabled).
						Child(shutter.Ref.Render(string(clsShutter))).
						OnClick(func(Event) { c.TakePhoto() }),
				),
			),
			Show(c.helpOpen, func() *Element {
				return NewElement("p").Set(clsHelp.AsAttr()).BindTextFunc(c.joystickText)
			}),
			Show(DeriveBool(func() bool { return c.problem.Get() != "" }), func() *Element {
				return NewElement("p").Set(clsError.AsAttr()).Attr("role", "alert").BindText(c.problem)
			}),
		)
	if c.Close != nil {
		closeLabel := lang.Translate(textCloseCamera).String()
		stage.Child(NewElement("button").Set(clsClose.AsAttr()).
			Attr("type", "button").
			Attr("title", closeLabel).
			Attr("aria-label", closeLabel).
			Text("✕").
			OnClick(func(Event) { c.finish() }))
	}
	return root.Child(NewElement("p").Set(clsStatus.AsAttr()).
		Attr("role", "status").
		BindText(c.status))
}

// TakePhoto takes one photo of what the video shows now and hands it to PhotoTaken. It does nothing while the
// camera is not ready, so a press before the camera opens is not an error. A joystick button calls it too.
func (c *PhotoCapture) TakePhoto() {
	ReportUserActivity()
	if c.ready == nil || !c.ready.Get() {
		return
	}
	go c.shoot()
}

// joystickPressed takes the photo a joystick press asks for and tells JoystickPressed which button it was.
func (c *PhotoCapture) joystickPressed(button int) {
	c.TakePhoto()
	if c.JoystickPressed != nil {
		c.JoystickPressed(button)
	}
}

func (c *PhotoCapture) open(request int) {
	stream, err := media.Request(media.Camera())
	if request != c.opening {
		if err == nil {
			stream.Stop() // a newer request owns the camera now
		}
		return
	}
	if err != nil {
		c.cameraFailed()
		return
	}
	if err := stream.AttachTo(*NewElement("video").ID(c.videoID)); err != nil {
		stream.Stop()
		c.cameraFailed()
		return
	}
	c.stream = stream
	c.ready.Set(true)
	c.status.Set(lang.Translate(textCameraReady).String())
	if c.CameraChanged != nil {
		width, height := stream.VideoSize()
		c.CameraChanged(true, width, height)
	}
}

// cameraFailed shows that the camera cannot open and tells CameraChanged.
func (c *PhotoCapture) cameraFailed() {
	c.fail(textCameraUnavailable)
	if c.CameraChanged != nil {
		c.CameraChanged(false, 0, 0)
	}
}

// joystickChanged shows whether a joystick is ready and tells JoystickChanged.
func (c *PhotoCapture) joystickChanged(connected bool) {
	c.joystick.Set(connected)
	if c.JoystickChanged != nil {
		c.JoystickChanged(connected)
	}
}

func (c *PhotoCapture) shoot() {
	photo, err := c.stream.TakePhoto(c.PhotoSize)
	if err != nil {
		c.fail(textPhotoFailed)
		return
	}
	c.problem.Set("")
	c.status.Set(lang.Translate(textPhotoTaken).String())
	if c.PhotoTaken != nil {
		c.PhotoTaken(photo)
	}
}

// fail shows the problem under the picture and announces it.
func (c *PhotoCapture) fail(problem lang.Text) {
	text := lang.Translate(problem).String()
	c.problem.Set(text)
	c.status.Set(text)
}

func (c *PhotoCapture) finish() {
	c.close()
	c.Close()
}

// close stops the camera (the light on the device turns off) and stops listening to the joysticks. A camera request
// still waiting for the browser is made stale, so it cannot turn the camera on after the component left.
func (c *PhotoCapture) close() {
	c.opening++
	if c.stream != nil {
		c.stream.Stop()
		c.stream = nil
	}
	if c.pads != nil {
		c.pads.Stop()
		c.pads = nil
	}
	if c.ready != nil {
		c.ready.Set(false)
	}
}

func (c *PhotoCapture) disabled() string {
	if c.ready.Get() {
		return attrFalse
	}
	return attrTrue
}

func (c *PhotoCapture) helpShown() string {
	if c.helpOpen.Get() {
		return attrTrue
	}
	return attrFalse
}

func (c *PhotoCapture) noJoystick() bool { return !c.joystick.Get() }

func (c *PhotoCapture) joystickText() string {
	if c.joystick.Get() {
		return lang.Translate(textJoystickReady).String()
	}
	return lang.Translate(textJoystickNone).String()
}

func (c *PhotoCapture) WidgetName() widget.Name { return NamePhotoCapture }
func (c *PhotoCapture) WidgetKind() widget.Kind { return widget.Region }
