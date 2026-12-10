//go:build wasm

package mediaviewer

import (
	"syscall/js"
	"testing"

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
