//go:build wasm

package thumbstrip_test

import (
	"syscall/js"
	"testing"

	"webtyp.com/components/thumbstrip"
	"webtyp.com/dom"
)

func mount(t *testing.T, s *thumbstrip.ThumbStrip) js.Value {
	t.Helper()
	doc := js.Global().Get("document")
	app := doc.Call("createElement", "div")
	app.Set("id", "ts-app")
	doc.Get("body").Call("appendChild", app)
	t.Cleanup(func() { app.Call("remove") })
	if err := dom.Render("ts-app", s); err != nil {
		t.Fatalf("Render: %v", err)
	}
	return app
}

// Tapping a tile marks it as the open file and tells OnOpen which; its ✕ tells OnRemove.
func TestThumbStrip_OpenMarksTheTileAndCrossRemovesIt(t *testing.T) {
	var opened, removed string
	s := &thumbstrip.ThumbStrip{OnOpen: func(id string) { opened = id }, OnRemove: func(id string) { removed = id }}
	s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}, {ID: "a2", Label: "informe.pdf"}})
	app := mount(t, s)

	tiles := app.Call("querySelectorAll", "[role='option']")
	tiles.Index(1).Call("querySelector", "button[title]").Call("click")
	if opened != "a2" || s.Selected.Get() != "a2" {
		t.Fatalf("tapping a2 must open and mark a2, got opened %q selected %q", opened, s.Selected.Get())
	}
	if tiles.Index(1).Get("ariaSelected").String() != "true" || tiles.Index(0).Get("ariaSelected").String() != "false" {
		t.Error("only the open tile is announced as selected")
	}

	tiles.Index(0).Call("querySelector", "button[aria-label]").Call("click")
	if removed != "a1" {
		t.Errorf("the ✕ of a1 must remove a1, got %q", removed)
	}
}

// A strip that cannot remove draws no ✕.
func TestThumbStrip_NoCrossWithoutOnRemove(t *testing.T) {
	s := &thumbstrip.ThumbStrip{}
	s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}})
	app := mount(t, s)
	if !app.Call("querySelector", "button[aria-label]").IsNull() {
		t.Error("without OnRemove there is no ✕")
	}
}

// A tile shows the file's name until its picture arrives, then the picture instead.
func TestThumbStrip_PictureReplacesTheName(t *testing.T) {
	s := &thumbstrip.ThumbStrip{}
	s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}})
	app := mount(t, s)
	img := app.Call("querySelector", "img")
	name := app.Call("querySelector", "span")
	if !img.Get("hidden").Bool() || name.Get("hidden").Bool() {
		t.Fatal("before SetImage the tile shows the name, not a picture")
	}
	s.SetImage("a1", "blob:x")
	if img.Get("hidden").Bool() || img.Call("getAttribute", "src").String() != "blob:x" {
		t.Fatal("SetImage must show the picture")
	}
	if !name.Get("hidden").Bool() {
		t.Error("the name gives way to the picture")
	}
	s.SetImage("zz", "blob:y") // a file no longer shown: ignored
}

// Setting the same files again keeps each tile and its picture: the page keeps a keyed node, so a new tile would
// never reach it and the picture would be lost.
func TestThumbStrip_SameFilesKeepTheirPicture(t *testing.T) {
	s := &thumbstrip.ThumbStrip{}
	s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}})
	app := mount(t, s)
	s.SetImage("a1", "blob:x")
	s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}, {ID: "a2", Label: "informe.pdf"}})
	s.SetImage("a1", "blob:z") // the owner frees the old URL and gives a new one
	img := app.Call("querySelector", "img")
	if img.Get("hidden").Bool() || img.Call("getAttribute", "src").String() != "blob:z" {
		t.Fatalf("a1 must keep showing its picture, got src %q", img.Call("getAttribute", "src").String())
	}
}
