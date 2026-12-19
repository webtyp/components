// Package frontend is the browser side of webtyp.com/components/peripheralcheck: the camera and the joystick tested
// side by side, each on its own card with a count read from a few metres away. The camera is the same
// photocapture.PhotoCapture the attachments of a record use, and its captures show in the same thumbstrip; they stay
// in memory and go when the check leaves the screen.
//
//	dialog := &modaldialog.ModalDialog{Title: "Peripherals", FillsScreen: true, Content: &frontend.PeripheralCheck{}}
package peripheralcheck

import (
	"webtyp.com/components/photocapture"
	"webtyp.com/components/thumbstrip"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/time"
	"webtyp.com/widget"
)

var (
	clsRoot    = NamePeripheralCheck.Root()
	clsNote    = NamePeripheralCheck.Class(PartNote)
	clsCamera  = NamePeripheralCheck.Class(PartCamera)
	clsDevices = NamePeripheralCheck.Class(PartDevices)
	clsDevice  = NamePeripheralCheck.Class(PartDevice)
	clsName    = NamePeripheralCheck.Class(PartName)
	clsState   = NamePeripheralCheck.Class(PartState)
	clsDetail  = NamePeripheralCheck.Class(PartDetail)
	clsCount   = NamePeripheralCheck.Class(PartCount)
	clsLast    = NamePeripheralCheck.Class(PartLast)
)

const (
	textNothingSaved      lang.Text = "Test: nothing is saved, it is cleared on close"
	textJoystick          lang.Text = "Joystick"
	textCamera            lang.Text = "Camera"
	textReady             lang.Text = "Ready"
	textNotDetected       lang.Text = "Not detected"
	textPressAnyButton    lang.Text = "Press any of its buttons: the browser sees it only after that"
	textLastButton        lang.Text = "Last button"
	textLive              lang.Text = "Live"
	textLookingForIt      lang.Text = "Looking for it"
	textNotFound          lang.Text = "Not found"
	textPhotosTaken       lang.Text = "Photos taken"
	textOthersStillTested lang.Text = "The other devices are tested anyway"
)

// noCount is what a card shows in place of its count while its device is not there.
const noCount = "—"

// flashMS is how long a count stays lit after it grows: long enough to see from the machine.
const flashMS = 800

// photoMIME is the type of the photos PhotoCapture gives.
const photoMIME = "image/jpeg"

// PeripheralCheck tests the camera and the joystick. It needs no settings: the camera opens when it is drawn and
// closes when it leaves, with the captures.
// NamePeripheralCheck is the widget name for peripheralcheck.
const NamePeripheralCheck = widget.Name("peripheralcheck")

const (
	PartNote    = widget.Part("note")    // «Test: nothing is saved»
	PartCamera  = widget.Part("camera")  // the live picture and, under it, the captures
	PartDevices = widget.Part("devices") // the cards, one per device
	PartDevice  = widget.Part("device")  // one device's card; Receded while the device is not there
	PartName    = widget.Part("name")    // the device's name
	PartState   = widget.Part("state")   // whether it is there («Ready», «Not found»)
	PartDetail  = widget.Part("detail")  // what the count is, or what to do to make it show
	PartCount   = widget.Part("count")   // the count, in figures read from a few metres; RecentlyChanged right after it grows
	PartLast    = widget.Part("last")    // the last capture, large
)

type PeripheralCheck struct {
	Element // value embed — NEVER pointer (TinyGo heap constraint)

	camera   *photocapture.PhotoCapture
	strip    *thumbstrip.ThumbStrip
	joystick *deviceCard
	lens     *deviceCard
	photos   []photo
	last     *SignalString // the URL of the capture shown large
	button   int           // the last joystick button pressed, counted from 1; 0 before the first press
}

// photo is one capture held in memory: its tile's id and the URL its picture shows from.
type photo struct {
	id, url string
}

// deviceCard is one device of the check: whether it is there, what it did last and how many times. A new device
// (the keyboard, the printer) is one more card.
type deviceCard struct {
	name   lang.Text
	there  *SignalBool
	state  *SignalString
	detail *SignalString
	count  int
	shown  *SignalString // the count as shown: noCount while the device is not there
	lit    *SignalBool   // the count just grew
	timer  time.Timer
}

func newDeviceCard(name lang.Text) *deviceCard {
	return &deviceCard{name: name, there: NewBool(false), state: NewString(""), detail: NewString(""),
		shown: NewString(noCount), lit: NewBool(false)}
}

// set says whether the device is there, how it is and what its count means.
func (d *deviceCard) set(there bool, state, detail string) {
	d.there.Set(there)
	d.state.Set(state)
	d.detail.Set(detail)
	if there {
		d.shown.Set(fmt.Convert(d.count).String())
	} else {
		d.shown.Set(noCount)
	}
}

// grow adds one to the count and lights it for a moment.
func (d *deviceCard) grow() {
	d.count++
	d.shown.Set(fmt.Convert(d.count).String())
	d.lit.Set(true)
	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer, _ = AfterFunc(flashMS, func() { d.lit.Set(false) })
}

func (d *deviceCard) render() *Element {
	return NewElement("section").Set(clsDevice.AsAttr()).
		Attr("aria-label", lang.Translate(d.name).String()).
		BindStateFunc(widget.Receded, func() bool { return !d.there.Get() }).
		Child(
			NewElement("h3").Set(clsName.AsAttr()).Text(lang.Translate(d.name).String()),
			NewElement("p").Set(clsState.AsAttr()).BindText(d.state),
			NewElement("p").Set(clsDetail.AsAttr()).BindText(d.detail),
			NewElement("p").Set(clsCount.AsAttr()).Attr("aria-live", "polite").
				BindState(widget.RecentlyChanged, d.lit).BindText(d.shown),
		)
}

// Init starts the check from zero: no captures, both counts at zero, the camera looking for itself. Drawn again (the
// dialog opened again), it starts over.
func (c *PeripheralCheck) Init(ctx Ctx) {
	c.joystick = newDeviceCard(textJoystick)
	c.lens = newDeviceCard(textCamera)
	c.last = NewString("")
	c.photos = nil
	c.button = 0
	c.strip = &thumbstrip.ThumbStrip{Selected: NewString(""), OnOpen: c.showPhoto}
	c.camera = &photocapture.PhotoCapture{
		PhotoTaken:      c.photoTaken,
		JoystickPressed: c.joystickPressed,
		CameraChanged:   c.cameraChanged,
		JoystickChanged: c.joystickChanged,
	}
	c.joystickChanged(false)
	c.lens.set(false, lang.Translate(textLookingForIt).String(), "")
	if ctx != nil {
		ctx.OnCleanup(c.forgetPhotos)
		ctx.OnCleanup(func() {
			if c.joystick.timer != nil {
				c.joystick.timer.Stop()
			}
			if c.lens.timer != nil {
				c.lens.timer.Stop()
			}
		})
	}
}

// Render draws the note, the camera with its captures, and the cards.
func (c *PeripheralCheck) Render() *Element {
	return NewElement("div").Set(clsRoot.AsAttr()).Child(
		NewElement("p").Set(clsNote.AsAttr()).Text(lang.Translate(textNothingSaved).String()),
		NewElement("div").Set(clsCamera.AsAttr()).Child(c.camera, c.strip),
		NewElement("div").Set(clsDevices.AsAttr()).Child(
			c.joystick.render(),
			c.lens.render(),
			Show(DeriveBool(func() bool { return c.last.Get() != "" }), func() *Element {
				return NewElement("img").Set(clsLast.AsAttr()).Attr("alt", "").BindAttr("src", c.last)
			}),
		),
	)
}

func (c *PeripheralCheck) joystickChanged(connected bool) {
	if connected {
		c.joystick.set(true, lang.Translate(textReady).String(), c.lastButton())
		return
	}
	c.joystick.set(false, lang.Translate(textNotDetected).String(), lang.Translate(textPressAnyButton).String())
}

// lastButton names the last button pressed, empty before the first press.
func (c *PeripheralCheck) lastButton() string {
	if c.button == 0 {
		return ""
	}
	return lang.Translate(textLastButton).String() + " " + fmt.Convert(c.button).String()
}

// joystickPressed counts the press and names its button, counted from 1 as people count.
func (c *PeripheralCheck) joystickPressed(button int) {
	c.button = button + 1
	c.joystick.detail.Set(c.lastButton())
	c.joystick.grow()
}

func (c *PeripheralCheck) cameraChanged(live bool, width, height int) {
	if !live {
		c.lens.set(false, lang.Translate(textNotFound).String(), lang.Translate(textOthersStillTested).String())
		return
	}
	state := lang.Translate(textLive).String()
	if width > 0 && height > 0 {
		state += " · " + fmt.Convert(width).String() + " × " + fmt.Convert(height).String()
	}
	c.lens.set(true, state, lang.Translate(textPhotosTaken).String())
}

// photoTaken keeps the photo in memory, newest first in the strip, and shows it large.
func (c *PeripheralCheck) photoTaken(jpeg []byte) {
	c.lens.grow()
	p := photo{id: "photo-" + fmt.Convert(c.lens.count).String(), url: FileURL(jpeg, photoMIME)}
	c.photos = append([]photo{p}, c.photos...)
	thumbs := make([]thumbstrip.Thumb, len(c.photos))
	for i, kept := range c.photos {
		thumbs[i] = thumbstrip.Thumb{ID: kept.id, Label: fmt.Convert(len(c.photos) - i).String()}
	}
	c.strip.SetThumbs(thumbs)
	c.strip.SetImage(p.id, p.url)
	c.showPhoto(p.id)
}

// showPhoto shows the capture id large and marks its tile.
func (c *PeripheralCheck) showPhoto(id string) {
	for _, p := range c.photos {
		if p.id == id {
			c.last.Set(p.url)
			c.strip.Selected.Set(id)
			return
		}
	}
}

// forgetPhotos frees the captures: nothing of the check stays once it leaves the screen.
func (c *PeripheralCheck) forgetPhotos() {
	for _, p := range c.photos {
		ReleaseFileURL(p.url)
	}
	c.photos = nil
	if c.joystick.timer != nil {
		c.joystick.timer.Stop()
	}
	if c.lens.timer != nil {
		c.lens.timer.Stop()
	}
}

func (c *PeripheralCheck) WidgetName() widget.Name { return NamePeripheralCheck }
func (c *PeripheralCheck) WidgetKind() widget.Kind { return widget.Region }
