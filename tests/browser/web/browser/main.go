// Command main is the test page of the components' browser suite: mount(name) puts one component on the page the way
// an app does, events() answers what the component told its caller since the last call, and the stories in
// tests/browser judge what a person sees and does (GOPUSH_GATES D1). A component's fixture lives in fixture_<name>.go.
package main

import (
	. "webtyp.com/dom"
	"webtyp.com/js"
)

// fixtures maps a component name to the function that builds it; log records what its callbacks receive.
var fixtures = map[string]func(log func(string)) Component{}

func main() {
	doc := js.Global().Get("document")
	app := doc.Call("createElement", "div")
	app.Set("id", "app")
	doc.Get("body").Call("appendChild", app)

	var events string
	log := func(e string) {
		if events != "" {
			events += "|"
		}
		events += e
	}
	js.Global().Set("mount", js.FuncOf(func(this js.Value, args []js.Value) any {
		build, ok := fixtures[args[0].String()]
		if !ok {
			return "no fixture " + args[0].String()
		}
		if err := Render("app", build(log)); err != nil {
			return err.Error()
		}
		return ""
	}))
	js.Global().Set("events", js.FuncOf(func(this js.Value, args []js.Value) any {
		out := events
		events = ""
		return out
	}))
	select {}
}
