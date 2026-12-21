//go:build wasm

package peripheralcheck_test

import (
	"os"
	"testing"
	"time"
	"webtyp.com/js"

	"webtyp.com/components/peripheralcheck"
	"webtyp.com/components/photocapture"
	"webtyp.com/components/thumbstrip"
	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/media"
	"webtyp.com/widget"
)

// card is the selector of a part inside the card of the device named name ("Camera", "Joystick").
func card(name string, p widget.Part) string {
	return "." + peripheralcheck.NamePeripheralCheck.Class(peripheralcheck.PartDevice).String() +
		`[aria-label="` + name + `"] .` + peripheralcheck.NamePeripheralCheck.Class(p).String()
}

func cardRoot(name string) string {
	return "." + peripheralcheck.NamePeripheralCheck.Class(peripheralcheck.PartDevice).String() + `[aria-label="` + name + `"]`
}

// waitText waits until the text at selector is want, for what the browser answers later (the camera, a pad read).
func waitText(t *testing.T, selector, want string) {
	t.Helper()
	got := ""
	for wait := 0; wait < 250; wait++ {
		if got = domtest.Text(selector); got == want {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s = %q, want %q", selector, got, want)
}

// gamepads makes the browser list one pad whose button `down` is pressed (-1: no pad at all) until the test ends.
func gamepads(t *testing.T, down int) {
	nav := js.Global().Get("navigator")
	old := nav.Get("getGamepads")
	fn := js.FuncOf(func(js.Value, []js.Value) any {
		if down < 0 {
			return js.Global().Get("Array").New()
		}
		buttons := js.Global().Get("Array").New()
		for i := 0; i <= down; i++ {
			b := js.Global().Get("Object").New()
			b.Set("pressed", i == down)
			buttons.Call("push", b)
		}
		pad := js.Global().Get("Object").New()
		pad.Set("buttons", buttons)
		return js.Global().Get("Array").New(pad)
	})
	nav.Set("getGamepads", fn)
	t.Cleanup(func() { nav.Set("getGamepads", old); fn.Release() })
}

// noCamera makes navigator.mediaDevices report no cameras until the test ends, so the test does not depend on
// whether the host machine has a physical webcam.
func noCamera(t *testing.T) {
	media := js.Global().Get("navigator").Get("mediaDevices")
	if !media.Truthy() {
		return
	}
	oldList, oldAsk := media.Get("enumerateDevices"), media.Get("getUserMedia")
	emptyList := js.FuncOf(func(js.Value, []js.Value) any {
		return js.Global().Get("Promise").Call("resolve", js.Global().Get("Array").New())
	})
	denyAsk := js.FuncOf(func(js.Value, []js.Value) any {
		return js.Global().Get("Promise").Call("reject", js.Global().Get("Error").New("NotFoundError"))
	})
	media.Set("enumerateDevices", emptyList)
	media.Set("getUserMedia", denyAsk)
	t.Cleanup(func() {
		media.Set("enumerateDevices", oldList)
		media.Set("getUserMedia", oldAsk)
		emptyList.Release()
		denyAsk.Release()
	})
}

// Without a camera and before any joystick press, each card says so for its own device and shows no count: the
// person sees which one is missing, and can still test the other.
func TestPeripheralCheck_EachDeviceSaysWhetherItIsThere(t *testing.T) {
	noCamera(t)
	gamepads(t, -1)
	domtest.Mount(t, "app")
	if err := dom.Render("app", &peripheralcheck.PeripheralCheck{}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	waitText(t, card("Camera", peripheralcheck.PartState), "Not found")
	waitText(t, card("Camera", peripheralcheck.PartDetail), "The other devices are tested anyway")
	waitText(t, card("Joystick", peripheralcheck.PartState), "Not detected")
	waitText(t, card("Joystick", peripheralcheck.PartCount), "—")
	for _, name := range []string{"Camera", "Joystick"} {
		el, _ := domtest.Query(cardRoot(name))
		if el.GetAttr("data-receded") != "true" {
			t.Errorf("the %s card must recede while the device is not there", name)
		}
	}
}

// Each joystick press counts on the joystick card, in large figures that light up, and names the button.
func TestPeripheralCheck_JoystickPressesCountOnItsCard(t *testing.T) {
	gamepads(t, 2)
	domtest.Mount(t, "app")
	if err := dom.Render("app", &peripheralcheck.PeripheralCheck{}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	waitText(t, card("Joystick", peripheralcheck.PartCount), "1")
	waitText(t, card("Joystick", peripheralcheck.PartState), "Ready")
	waitText(t, card("Joystick", peripheralcheck.PartDetail), "Last button 3")
	count, _ := domtest.Query(card("Joystick", peripheralcheck.PartCount))
	if count.GetAttr("data-recently-changed") != "true" {
		t.Error("the count must light up right after it grows, to be seen from the machine")
	}
	if el, _ := domtest.Query(cardRoot("Joystick")); el.GetAttr("data-receded") == "true" {
		t.Error("the joystick card must not recede once the joystick answers")
	}
}

// With a camera, each shot counts on the camera card, joins the strip newest first and shows large; the card names the
// picture's size.
func TestPeripheralCheck_PhotosCountAndShowTheLastLarge(t *testing.T) {
	gamepads(t, -1)
	md := js.Global().Get("navigator").Get("mediaDevices")
	oldAsk, oldList := md.Get("getUserMedia"), md.Get("enumerateDevices")
	noDevices := js.FuncOf(func(js.Value, []js.Value) any {
		return js.Global().Get("Promise").Call("resolve", js.Global().Get("Array").New())
	})
	t.Cleanup(func() { md.Set("getUserMedia", oldAsk); md.Set("enumerateDevices", oldList); noDevices.Release() })
	md.Set("enumerateDevices", noDevices) // the test browser lists a camera it cannot open: here it has none
	media.SimulateCamera()

	domtest.Mount(t, "app")
	if err := dom.Render("app", &peripheralcheck.PeripheralCheck{}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	waitText(t, card("Camera", peripheralcheck.PartState), "Live · 1280 × 720")
	video := js.Global().Get("document").Call("querySelector", "."+photocapture.NamePhotoCapture.Class(photocapture.PartVideo).String())
	for wait := 0; wait < 250 && video.Get("currentTime").Float() < 0.5; wait++ {
		time.Sleep(20 * time.Millisecond) // the picture is moving, as when the person shoots
	}
	shoot := "." + photocapture.NamePhotoCapture.Class(photocapture.PartShoot).String()
	domtest.Fire(shoot, "click")
	for wait := 0; wait < 100 && domtest.Text(card("Camera", peripheralcheck.PartCount)) != "1"; wait++ {
		time.Sleep(20 * time.Millisecond)
	}
	if got := domtest.Text(card("Camera", peripheralcheck.PartCount)); got != "1" {
		t.Fatalf("count after one shot = %q; the camera says %q", got, domtest.Text("."+photocapture.NamePhotoCapture.Class(photocapture.PartError).String()))
	}
	domtest.Fire(shoot, "click")
	waitText(t, card("Camera", peripheralcheck.PartCount), "2")

	first := "." + thumbstrip.NameThumbStrip.Class(thumbstrip.PartImage).String()
	tile, ok := domtest.Query(first)
	if !ok {
		t.Fatal("the photos must show in the strip")
	}
	last, ok := domtest.Query("." + peripheralcheck.NamePeripheralCheck.Class(peripheralcheck.PartLast).String())
	if !ok {
		t.Fatal("the last photo must show large under the cards")
	}
	if src := last.GetAttr("src"); src == "" || src != tile.GetAttr("src") {
		t.Errorf("large photo = %q, want the newest, first in the strip (%q)", src, tile.GetAttr("src"))
	}
}

func TestMain(m *testing.M) {
	code := m.Run()
	dom.Render("app", dom.NewElement("div"))
	time.Sleep(30 * time.Millisecond)
	os.Exit(code)
}
