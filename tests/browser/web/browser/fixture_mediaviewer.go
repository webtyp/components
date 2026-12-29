package main

import (
	"strconv"

	"webtyp.com/components/mediaviewer"
	. "webtyp.com/dom"
	"webtyp.com/js"
	"webtyp.com/widget"
)

func sel(p string) string { return "." + mediaviewer.NameMediaViewer.Class(widget.Part(p)).String() }

func init() {
	g := js.Global()
	doc := g.Get("document")
	query := func(part string) js.Value { return doc.Call("querySelector", sel(part)) }
	asked, printed := 0, 0
	var viewer *mediaviewer.MediaViewer

	// What the browser does that a story cannot make it do, the page does in its place:
	//
	//	mvTrap()         the viewer's root counts the full screen it is asked for, the frame counts what it prints
	//	mvAsked()        how many times the browser was asked to fill the screen
	//	mvFullscreen("on" | "off")  the browser enters / leaves full screen (Esc) and tells the viewer
	//	mvFrameLoads()   the HTML frame finishes loading with its own <style>; answers how many sheets were adopted
	//	mvPrint()        «Print»; answers the error text or "" ; mvPrinted() how many times the frame printed
	g.Set("mvTrap", js.FuncOf(func(this js.Value, args []js.Value) any {
		root := doc.Call("querySelector", "."+mediaviewer.NameMediaViewer.Root().String())
		root.Set("requestFullscreen", js.FuncOf(func(js.Value, []js.Value) any { asked++; return nil }))
		if frame := query("frame"); frame.Truthy() {
			frame.Get("contentWindow").Set("print", js.FuncOf(func(js.Value, []js.Value) any { printed++; return nil }))
		}
		return nil
	}))
	g.Set("mvAsked", js.FuncOf(func(this js.Value, args []js.Value) any { return strconv.Itoa(asked) }))
	g.Set("mvFullscreen", js.FuncOf(func(this js.Value, args []js.Value) any {
		root := doc.Call("querySelector", "."+mediaviewer.NameMediaViewer.Root().String())
		var el js.Value = js.Null()
		if args[0].String() == "on" {
			el = root
		}
		g.Get("Object").Call("defineProperty", doc, "fullscreenElement",
			map[string]any{"configurable": true, "get": js.FuncOf(func(js.Value, []js.Value) any { return el })})
		root.Call("dispatchEvent", g.Get("Event").New("fullscreenchange"))
		return nil
	}))
	g.Set("mvFrameLoads", js.FuncOf(func(this js.Value, args []js.Value) any {
		return g.Get("Promise").New(js.FuncOf(func(_ js.Value, settle []js.Value) any {
			whenFrameParsed(g, query, func(frame, inner js.Value) {
				style := inner.Call("createElement", "style")
				style.Set("textContent", "p{margin:0}")
				inner.Get("head").Call("appendChild", style)
				frame.Call("dispatchEvent", g.Get("Event").New("load"))
				settle[0].Invoke(strconv.Itoa(inner.Get("adoptedStyleSheets").Length()))
			})
			return nil
		}))
	}))
	g.Set("mvPrint", js.FuncOf(func(this js.Value, args []js.Value) any {
		if err := viewer.Print(); err != nil {
			return err.Error()
		}
		return ""
	}))
	g.Set("mvPrinted", js.FuncOf(func(this js.Value, args []js.Value) any { return strconv.Itoa(printed) }))

	fixtures["mediaviewer-image"] = func(func(string)) Component {
		viewer = mediaviewer.New()
		viewer.Show(mediaviewer.Image("Panendoscopía", "data:image/gif;base64,R0lGODlhAQABAAAAACw="))
		return viewer
	}
	fixtures["mediaviewer-html"] = func(func(string)) Component {
		viewer = mediaviewer.New()
		viewer.Show(mediaviewer.HTML("", []byte("<!doctype html><html><head><style>p{margin:0}</style></head><body><p>ok</p></body></html>")))
		return viewer
	}
}

// whenFrameParsed calls then once the viewer's frame holds its document. The frame is in the page before the browser has
// read its blob: document, and for that moment the document has no <head>.
func whenFrameParsed(g js.Value, query func(string) js.Value, then func(frame, inner js.Value)) {
	frame := query("frame")
	if frame.Truthy() {
		if inner := frame.Get("contentDocument"); inner.Truthy() && inner.Get("head").Truthy() && inner.Get("readyState").String() == "complete" {
			then(frame, inner)
			return
		}
	}
	g.Call("setTimeout", js.FuncOf(func(js.Value, []js.Value) any { whenFrameParsed(g, query, then); return nil }), 20)
}
