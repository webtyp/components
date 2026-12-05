// Package frontend is the browser side of webtyp.com/components/photocapture: a live camera with its shutter, the
// video, a «Take photo» button and «Done». Each photo reaches the caller as JPEG bytes. Any other trigger (a USB foot
// switch, the endoscope's own button through webtyp.com/gamepad/frontend) calls TakePhoto, the same thing the button does.
//
//	capture := &frontend.PhotoCapture{
//		PhotoTaken: func(photo []byte) { attachments.Add(photo) },
//		Done:       func() { tabs.Show(viewerTab) },
//	}
//	gamepadfrontend.Watch(gamepad.Handlers{ButtonPressed: capture.TakePhoto})
package frontend

import (
	"webtyp.com/components/photocapture"
	. "webtyp.com/dom"
	"webtyp.com/icons/camera"
	"webtyp.com/lang"
	"webtyp.com/media"
	mediafrontend "webtyp.com/media/frontend"
)

var (
	clsRoot   = photocapture.NamePhotoCapture.Root()
	clsVideo  = photocapture.NamePhotoCapture.Class(photocapture.PartVideo)
	clsBar    = photocapture.NamePhotoCapture.Class(photocapture.PartBar)
	clsShoot  = photocapture.NamePhotoCapture.Class(photocapture.PartShoot)
	clsIcon   = photocapture.NamePhotoCapture.Class(photocapture.PartIcon)
	clsDone   = photocapture.NamePhotoCapture.Class(photocapture.PartDone)
	clsStatus = photocapture.NamePhotoCapture.Class(photocapture.PartStatus)
)

const (
	textTakePhoto         lang.Text = "Take photo"
	textDone              lang.Text = "Done"
	textCameraStarting    lang.Text = "Starting the camera"
	textCameraReady       lang.Text = "Camera ready"
	textPhotoTaken        lang.Text = "Photo taken"
	textCameraUnavailable lang.Text = "Camera unavailable. You can drop the photos on the attachments field."
	textPhotoFailed       lang.Text = "Could not take the photo"
)

// Video element attributes: play inline without sound, start by itself.
const (
	attrAutoplay    = "autoplay"
	attrMuted       = "muted"
	attrPlaysInline = "playsinline"
	attrOn          = ""
)

// PhotoCapture is the live camera. PhotoTaken receives each photo; Done runs when the person presses «Done».
// The camera opens when the component is drawn and closes when it leaves the screen.
type PhotoCapture struct {
	Element // value embed — NEVER pointer (TinyGo heap constraint)
	photocapture.Identity

	PhotoTaken func(photo []byte)
	Done       func()

	stream  *mediafrontend.Stream
	videoID string
	ready   *SignalBool
	status  *SignalString
}

// Init asks for the camera; the browser shows its permission prompt the first time. Calling it again
// (the screen came back) asks again: the stream was stopped when the component left.
func (c *PhotoCapture) Init(ctx Ctx) {
	if c.status == nil {
		c.ready = NewBool(false)
		c.status = NewString("")
		c.videoID = NewElement("video").GetID()
	}
	c.ready.Set(false)
	c.status.Set(lang.Translate(textCameraStarting).String())
	if ctx != nil {
		ctx.OnCleanup(c.close)
	}
	go c.open()
}

// Render draws the video, the buttons and the status line.
func (c *PhotoCapture) Render() *Element {
	return NewElement("section").Set(clsRoot.AsAttr()).
		Child(
			NewElement("video").ID(c.videoID).Set(clsVideo.AsAttr()).
				Attr(attrAutoplay, attrOn).Attr(attrMuted, attrOn).Attr(attrPlaysInline, attrOn),
			NewElement("div").Set(clsBar.AsAttr()).Child(
				NewElement("button").Set(clsShoot.AsAttr()).
					Attr("type", "button").
					BindAttrFunc("aria-disabled", c.disabled).
					Child(camera.Ref.Render(string(clsIcon))).
					Text(lang.Translate(textTakePhoto).String()).
					OnClick(func(Event) { c.TakePhoto() }),
				NewElement("button").Set(clsDone.AsAttr()).
					Attr("type", "button").
					Text(lang.Translate(textDone).String()).
					OnClick(func(Event) { c.finish() }),
			),
			NewElement("p").Set(clsStatus.AsAttr()).
				Attr("role", "status").
				BindText(c.status),
		)
}

// TakePhoto takes one photo of what the video shows now and hands it to PhotoTaken. It does nothing
// while the camera is not ready, so a press before the camera opens is not an error.
func (c *PhotoCapture) TakePhoto() {
	if c.ready == nil || !c.ready.Get() {
		return
	}
	go c.shoot()
}

func (c *PhotoCapture) open() {
	stream, err := mediafrontend.Request(media.Camera())
	if err != nil {
		c.status.Set(lang.Translate(textCameraUnavailable).String())
		return
	}
	if err := stream.AttachTo(*NewElement("video").ID(c.videoID)); err != nil {
		stream.Stop()
		c.status.Set(lang.Translate(textCameraUnavailable).String())
		return
	}
	c.stream = stream
	c.ready.Set(true)
	c.status.Set(lang.Translate(textCameraReady).String())
}

func (c *PhotoCapture) shoot() {
	photo, err := c.stream.TakePhoto()
	if err != nil {
		c.status.Set(lang.Translate(textPhotoFailed).String())
		return
	}
	c.status.Set(lang.Translate(textPhotoTaken).String())
	if c.PhotoTaken != nil {
		c.PhotoTaken(photo)
	}
}

func (c *PhotoCapture) finish() {
	c.close()
	if c.Done != nil {
		c.Done()
	}
}

// close stops the camera; the light on the device turns off.
func (c *PhotoCapture) close() {
	if c.stream != nil {
		c.stream.Stop()
		c.stream = nil
	}
	if c.ready != nil {
		c.ready.Set(false)
	}
}

func (c *PhotoCapture) disabled() string {
	if c.ready.Get() {
		return "false"
	}
	return "true"
}
