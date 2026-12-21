//go:build wasm

package mediaviewer

import (
	"testing"
	"webtyp.com/js"

	"webtyp.com/dom"
)

// «Full screen» asks the browser to fill the screen with the viewer; once it does, the picture shows whole (no zoom
// width, no zoom buttons) and the button offers to exit; when the browser leaves full screen (Esc) the zoom is back.
func TestMediaViewerFullScreenShowsThePictureWhole(t *testing.T) {
	doc := js.Global().Get("document")
	mount := doc.Call("createElement", "div")
	mount.Set("id", "mv-full")
	doc.Get("body").Call("appendChild", mount)
	t.Cleanup(func() { mount.Call("remove") })

	v := New()
	v.Show(Image("Panendoscopía", "data:image/gif;base64,R0lGODlhAQABAAAAACw="))
	if err := dom.Render("mv-full", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	root := mount.Call("querySelector", "."+string(clsRoot))
	asked := 0
	root.Set("requestFullscreen", js.FuncOf(func(js.Value, []js.Value) any { asked++; return nil }))
	mount.Call("querySelector", "."+string(clsFull)).Call("click")
	if asked != 1 {
		t.Fatalf("«Full screen» asks the browser for the viewer, asked %d times", asked)
	}

	inFull := func(el js.Value) {
		js.Global().Get("Object").Call("defineProperty", doc, "fullscreenElement",
			map[string]any{"configurable": true, "get": js.FuncOf(func(js.Value, []js.Value) any { return el })})
		root.Call("dispatchEvent", js.Global().Get("Event").New("fullscreenchange"))
	}
	inFull(root)
	if mount.Call("querySelector", "."+string(clsWhole)).IsNull() {
		t.Fatal("in full screen the picture shows whole")
	}
	if !mount.Call("querySelector", "."+string(clsZoomBtn)).IsNull() {
		t.Error("in full screen there is no zoom: the picture is already as large as it can be")
	}

	inFull(js.Null())
	if mount.Call("querySelector", "."+string(clsImage)).IsNull() || mount.Call("querySelector", "."+string(clsZoomBtn)).IsNull() {
		t.Error("back from full screen the picture takes its zoom again")
	}
	js.Global().Get("Reflect").Call("deleteProperty", doc, "fullscreenElement")
}

// An HTML document's <style> is applied through CSSOM when its frame loads, so a strict CSP does
// not leave it unstyled.
func TestMediaViewerHTMLFrameAppliesItsStylesOnLoad(t *testing.T) {
	doc := js.Global().Get("document")
	mount := doc.Call("createElement", "div")
	mount.Set("id", "mv-html")
	doc.Get("body").Call("appendChild", mount)
	t.Cleanup(func() { mount.Call("remove") })

	v := New()
	v.Show(HTML("", []byte("<!doctype html><html><head><style>p{margin:0}</style></head><body><p>ok</p></body></html>")))
	if err := dom.Render("mv-html", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	frame := mount.Call("querySelector", "."+string(clsFrame))
	inner := frame.Get("contentDocument")
	style := inner.Call("createElement", "style")
	style.Set("textContent", "p{margin:0}")
	inner.Get("head").Call("appendChild", style)

	frame.Call("dispatchEvent", js.Global().Get("Event").New("load"))

	if inner.Get("adoptedStyleSheets").Length() != 1 {
		t.Fatal("the frame's <style> is adopted when it loads")
	}
}

// «Print» on an HTML document prints the frame that shows it, once.
func TestMediaViewerPrintsTheShownHTMLFrame(t *testing.T) {
	doc := js.Global().Get("document")
	mount := doc.Call("createElement", "div")
	mount.Set("id", "mv-html-print")
	doc.Get("body").Call("appendChild", mount)
	t.Cleanup(func() { mount.Call("remove") })

	v := New()
	v.Show(HTML("", []byte("<!doctype html><html><body>ok</body></html>")))
	if err := dom.Render("mv-html-print", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	frame := mount.Call("querySelector", "."+string(clsFrame))
	printed := 0
	frame.Get("contentWindow").Set("print", js.FuncOf(func(js.Value, []js.Value) any { printed++; return nil }))

	if err := v.Print(); err != nil {
		t.Fatalf("Print: %v", err)
	}
	if printed != 1 {
		t.Fatalf("print called %d times, want 1", printed)
	}
}
