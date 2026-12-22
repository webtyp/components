package main

import (
	"strconv"

	"webtyp.com/components/peripheralcheck"
	"webtyp.com/components/photocapture"
	. "webtyp.com/dom"
	"webtyp.com/js"
	"webtyp.com/media"
)

// What the machine has is what the test page says it has, so a story does not depend on the host's webcam or pad:
//
//	mockGamepads("none")  the browser lists no joystick
//	mockGamepads("1")     one joystick whose button 1 is down (a pad is listed once a button is pressed)
//	mockNoCamera()        the browser lists no camera and refuses to open one
//	simulateCamera()      the framework's simulated camera (1280 × 720)
func init() {
	g := js.Global()
	g.Set("mockGamepads", js.FuncOf(func(this js.Value, args []js.Value) any {
		spec := args[0].String()
		g.Get("navigator").Set("getGamepads", js.FuncOf(func(js.Value, []js.Value) any {
			if spec == "none" {
				return g.Get("Array").New()
			}
			down, _ := strconv.Atoi(spec)
			buttons := g.Get("Array").New()
			for i := 0; i <= down; i++ {
				b := g.Get("Object").New()
				b.Set("pressed", i == down)
				buttons.Call("push", b)
			}
			pad := g.Get("Object").New()
			pad.Set("buttons", buttons)
			return g.Get("Array").New(pad)
		}))
		return nil
	}))
	g.Set("mockNoCamera", js.FuncOf(func(this js.Value, args []js.Value) any {
		md := g.Get("navigator").Get("mediaDevices")
		if !md.Truthy() {
			return nil
		}
		md.Set("enumerateDevices", js.FuncOf(func(js.Value, []js.Value) any { return g.Get("Promise").Call("resolve", g.Get("Array").New()) }))
		md.Set("getUserMedia", js.FuncOf(func(js.Value, []js.Value) any {
			return g.Get("Promise").Call("reject", g.Get("Error").New("NotFoundError"))
		}))
		return nil
	}))
	g.Set("simulateCamera", js.FuncOf(func(this js.Value, args []js.Value) any {
		md := g.Get("navigator").Get("mediaDevices")
		md.Set("enumerateDevices", js.FuncOf(func(js.Value, []js.Value) any { return g.Get("Promise").Call("resolve", g.Get("Array").New()) }))
		media.SimulateCamera()
		return nil
	}))

	// photocapture tells its caller: "taken", "closed", "joy:<button>", "cam:<live>,<w>,<h>", "pad:<connected>".
	capture := func(withClose bool) func(func(string)) Component {
		return func(log func(string)) Component {
			c := &photocapture.PhotoCapture{
				PhotoTaken:      func([]byte) { log("taken") },
				JoystickPressed: func(b int) { log("joy:" + strconv.Itoa(b)) },
				CameraChanged: func(live bool, w, h int) {
					log("cam:" + strconv.FormatBool(live) + "," + strconv.Itoa(w) + "," + strconv.Itoa(h))
				},
				JoystickChanged: func(ok bool) { log("pad:" + strconv.FormatBool(ok)) },
			}
			if withClose {
				c.Close = func() { log("closed") }
			}
			g.Set("takePhoto", js.FuncOf(func(this js.Value, args []js.Value) any { c.TakePhoto(); return nil }))
			return c
		}
	}
	fixtures["photocapture"] = capture(false)
	fixtures["photocapture-close"] = capture(true)
	fixtures["peripheralcheck"] = func(func(string)) Component { return &peripheralcheck.PeripheralCheck{} }
	// videoMoving() says whether the camera's picture is moving: the shutter works only then (as when a person shoots).
	g.Set("videoMoving", js.FuncOf(func(this js.Value, args []js.Value) any {
		v := g.Get("document").Call("querySelector", ".photocapture__video")
		if v.Truthy() && v.Get("currentTime").Float() >= 0.5 {
			return "yes"
		}
		return "no"
	}))
	// lastMatchesFirstThumb() says whether the large photo under the cards is the newest, first in the strip.
	g.Set("lastMatchesFirstThumb", js.FuncOf(func(this js.Value, args []js.Value) any {
		doc := g.Get("document")
		large := doc.Call("querySelector", ".peripheralcheck__last")
		tile := doc.Call("querySelector", ".thumbstrip__image")
		if large.Truthy() && tile.Truthy() && large.Call("getAttribute", "src").String() != "" &&
			large.Call("getAttribute", "src").String() == tile.Call("getAttribute", "src").String() {
			return "yes"
		}
		return "no"
	}))
}
