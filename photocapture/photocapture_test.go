//go:build wasm

package photocapture_test

import (
	"os"
	"testing"
	"time"
	"webtyp.com/js"

	"webtyp.com/components/photocapture"
	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/media"
	"webtyp.com/widget"
)

// sel is the CSS selector of a part of the component.
func sel(p widget.Part) string {
	return "." + photocapture.NamePhotoCapture.Class(p).String()
}

// The test page has no camera, so the camera never becomes ready: this is the state the doctor
// sees while the browser asks for permission, or when the capture card is unplugged.
func TestPhotoCapture_ShutterWaitsForTheCamera(t *testing.T) {
	domtest.Mount(t, "app")
	taken := 0
	c := &photocapture.PhotoCapture{PhotoTaken: func([]byte) { taken++ }}
	if err := dom.Render("app", c); err != nil {
		t.Fatalf("Render: %v", err)
	}
	shoot, ok := domtest.Query(sel(photocapture.PartShoot))
	if !ok {
		t.Fatal("no «Take photo» button")
	}
	if got := shoot.GetAttr("aria-disabled"); got != "true" {
		t.Fatalf("«Take photo» aria-disabled = %q before the camera is ready, want \"true\"", got)
	}
	domtest.Fire(sel(photocapture.PartShoot), "click")
	c.TakePhoto() // the joystick path
	if taken != 0 {
		t.Fatalf("PhotoTaken called %d times without a camera, want 0", taken)
	}
}

// The ✕ over the picture's corner closes the camera: the caller takes it off the screen.
func TestPhotoCapture_CloseInTheCornerCallsClose(t *testing.T) {
	domtest.Mount(t, "app")
	closed := 0
	c := &photocapture.PhotoCapture{Close: func() { closed++ }}
	if err := dom.Render("app", c); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if _, ok := domtest.Query(sel(photocapture.PartStage) + " " + sel(photocapture.PartClose)); !ok {
		t.Fatal("the ✕ must sit on the picture (inside the stage), so it reads as the camera's")
	}
	domtest.Fire(sel(photocapture.PartClose), "click")
	if closed != 1 {
		t.Fatalf("Close called %d times, want 1", closed)
	}
}

func TestPhotoCapture_StatusIsAnnounced(t *testing.T) {
	domtest.Mount(t, "app")
	c := &photocapture.PhotoCapture{}
	if err := dom.Render("app", c); err != nil {
		t.Fatalf("Render: %v", err)
	}
	status, ok := domtest.Query(sel(photocapture.PartStatus))
	if !ok {
		t.Fatal("no status line")
	}
	if got := status.GetAttr("role"); got != "status" {
		t.Fatalf("status role = %q, want \"status\"", got)
	}
}

// A caller that closes the camera by itself passes no Close: no ✕.
func TestPhotoCapture_NoCloseWithoutClose(t *testing.T) {
	domtest.Mount(t, "app")
	if err := dom.Render("app", &photocapture.PhotoCapture{}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if _, ok := domtest.Query(sel(photocapture.PartClose)); ok {
		t.Fatal("✕ drawn without Close, want none")
	}
}

// With no joystick the glyph is grey and tapping it says how to turn one on; a second tap hides the text.
func TestPhotoCapture_JoystickGlyphExplainsItselfWhenTapped(t *testing.T) {
	domtest.Mount(t, "app")
	if err := dom.Render("app", &photocapture.PhotoCapture{}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	glyph, ok := domtest.Query(sel(photocapture.PartJoystick))
	if !ok {
		t.Fatal("no joystick glyph")
	}
	if got := glyph.GetAttr("data-receded"); got != "true" {
		t.Fatalf("joystick data-receded = %q with no joystick, want \"true\"", got)
	}
	if _, ok := domtest.Query(sel(photocapture.PartHelp)); ok {
		t.Fatal("joystick help shown before the tap")
	}
	domtest.Fire(sel(photocapture.PartJoystick), "click")
	if got, want := domtest.Text(sel(photocapture.PartHelp)), "Using a joystick? Press one of its buttons to turn it on"; got != want {
		t.Fatalf("help = %q, want %q", got, want)
	}
	if got := glyph.GetAttr("aria-expanded"); got != "true" {
		t.Fatalf("aria-expanded = %q after the tap, want \"true\"", got)
	}
	domtest.Fire(sel(photocapture.PartJoystick), "click")
	if _, ok := domtest.Query(sel(photocapture.PartHelp)); ok {
		t.Fatal("joystick help still shown after the second tap")
	}
}

// The browser shows a joystick only after one of its buttons is pressed: from then on the glyph is green.
func TestPhotoCapture_PressedJoystickTurnsTheGlyphOn(t *testing.T) {
	nav := js.Global().Get("navigator")
	old := nav.Get("getGamepads")
	pads := js.FuncOf(func(js.Value, []js.Value) any {
		btn := js.Global().Get("Object").New()
		btn.Set("pressed", true)
		pad := js.Global().Get("Object").New()
		pad.Set("buttons", js.Global().Get("Array").New(btn))
		return js.Global().Get("Array").New(pad)
	})
	nav.Set("getGamepads", pads)
	defer func() { nav.Set("getGamepads", old); pads.Release() }()

	domtest.Mount(t, "app")
	if err := dom.Render("app", &photocapture.PhotoCapture{}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	glyph, _ := domtest.Query(sel(photocapture.PartJoystick))
	for wait := 0; wait < 100 && glyph.GetAttr("data-receded") == "true"; wait++ {
		time.Sleep(20 * time.Millisecond) // the watcher reads the pads once per animation frame
	}
	if got := glyph.GetAttr("data-receded"); got == "true" {
		t.Fatal("joystick glyph still receded after a button press, want it on")
	}
	domtest.Fire(sel(photocapture.PartJoystick), "click")
	if got, want := domtest.Text(sel(photocapture.PartHelp)), "Joystick ready: any of its buttons takes the photo"; got != want {
		t.Fatalf("help = %q, want %q", got, want)
	}
}

// Each joystick press tells JoystickPressed which button it was: a check screen shows it to the person.
func TestPhotoCapture_JoystickPressedNamesTheButton(t *testing.T) {
	nav := js.Global().Get("navigator")
	old := nav.Get("getGamepads")
	pads := js.FuncOf(func(js.Value, []js.Value) any {
		up, down := js.Global().Get("Object").New(), js.Global().Get("Object").New()
		up.Set("pressed", false)
		down.Set("pressed", true)
		pad := js.Global().Get("Object").New()
		pad.Set("buttons", js.Global().Get("Array").New(up, down))
		return js.Global().Get("Array").New(pad)
	})
	nav.Set("getGamepads", pads)
	defer func() { nav.Set("getGamepads", old); pads.Release() }()

	domtest.Mount(t, "app")
	pressed := -1
	if err := dom.Render("app", &photocapture.PhotoCapture{JoystickPressed: func(button int) { pressed = button }}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	for wait := 0; wait < 100 && pressed < 0; wait++ {
		time.Sleep(20 * time.Millisecond) // the watcher reads the pads once per animation frame
	}
	if pressed != 1 {
		t.Fatalf("JoystickPressed got button %d, want 1 (the second button is the one down)", pressed)
	}
}

// CameraChanged says whether the camera works and how big its picture is: a check screen shows it to the person.
func TestPhotoCapture_CameraChangedTellsWhetherItWorks(t *testing.T) {
	type report struct {
		live          bool
		width, height int
	}
	render := func() (report, bool) {
		domtest.Mount(t, "app")
		got := make(chan report, 1)
		c := &photocapture.PhotoCapture{CameraChanged: func(live bool, width, height int) { got <- report{live, width, height} }}
		if err := dom.Render("app", c); err != nil {
			t.Fatalf("Render: %v", err)
		}
		select {
		case r := <-got:
			return r, true
		case <-time.After(5 * time.Second):
			return report{}, false
		}
	}
	mediaDevs := js.Global().Get("navigator").Get("mediaDevices")
	oldAsk, oldList := mediaDevs.Get("getUserMedia"), mediaDevs.Get("enumerateDevices")
	noDevices := js.FuncOf(func(js.Value, []js.Value) any {
		return js.Global().Get("Promise").Call("resolve", js.Global().Get("Array").New())
	})
	noAsk := js.FuncOf(func(js.Value, []js.Value) any {
		return js.Global().Get("Promise").Call("reject", js.Global().Get("Error").New("NotFoundError"))
	})
	defer func() {
		mediaDevs.Set("getUserMedia", oldAsk)
		mediaDevs.Set("enumerateDevices", oldList)
		noDevices.Release()
		noAsk.Release()
	}()
	mediaDevs.Set("enumerateDevices", noDevices)
	mediaDevs.Set("getUserMedia", noAsk)
	if r, ok := render(); !ok || r != (report{}) {
		t.Fatalf("without a camera CameraChanged got %+v (called %v), want not live, 0×0", r, ok)
	}

	mediaDevs.Set("getUserMedia", oldAsk)
	mediaDevs.Set("enumerateDevices", noDevices) // the test browser lists a camera it cannot open: here it has none
	media.SimulateCamera()
	if r, ok := render(); !ok || r != (report{true, 1280, 720}) {
		t.Fatalf("with the simulated camera CameraChanged got %+v (called %v), want live, 1280×720", r, ok)
	}
}

// JoystickChanged says whether a joystick is ready: not at first, yes once the browser shows one.
func TestPhotoCapture_JoystickChangedTellsWhenOneIsReady(t *testing.T) {
	nav := js.Global().Get("navigator")
	old := nav.Get("getGamepads")
	defer nav.Set("getGamepads", old)
	nav.Set("getGamepads", js.FuncOf(func(js.Value, []js.Value) any { return js.Global().Get("Array").New() }))

	domtest.Mount(t, "app")
	var reports []bool
	if err := dom.Render("app", &photocapture.PhotoCapture{JoystickChanged: func(connected bool) { reports = append(reports, connected) }}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if len(reports) != 1 || reports[0] {
		t.Fatalf("JoystickChanged at start = %v, want [false]", reports)
	}
	nav.Set("getGamepads", js.FuncOf(func(js.Value, []js.Value) any {
		btn := js.Global().Get("Object").New()
		btn.Set("pressed", true)
		pad := js.Global().Get("Object").New()
		pad.Set("buttons", js.Global().Get("Array").New(btn))
		return js.Global().Get("Array").New(pad)
	}))
	for wait := 0; wait < 100 && len(reports) < 2; wait++ {
		time.Sleep(20 * time.Millisecond) // the watcher reads the pads once per animation frame
	}
	if len(reports) != 2 || !reports[1] {
		t.Fatalf("JoystickChanged after a press = %v, want [false true]", reports)
	}
}

func TestMain(m *testing.M) {
	code := m.Run()
	dom.Render("app", dom.NewElement("div"))
	time.Sleep(30 * time.Millisecond)
	os.Exit(code)
}
