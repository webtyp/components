//go:build wasm

package thumbstrip_test

import (
	"testing"
	"webtyp.com/js"

	"webtyp.com/components/thumbstrip"
	"webtyp.com/dom"
	"webtyp.com/widget"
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
	if tiles.Index(1).Call("querySelector", "button[title]").Call("getAttribute", widget.Selected.Key()).String() != widget.Selected.Value() {
		t.Error("the open tile's button carries the selected state its stylesheet marks")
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

// TilesBefore come first, outside the list of files: a screen reader still hears only the files as the list's
// options, and the ways to add one lead the strip.
func TestThumbStrip_TilesBeforeLeadOutsideTheFiles(t *testing.T) {
	s := &thumbstrip.ThumbStrip{TilesBefore: []*dom.Element{dom.NewElement("button").ID("ts-add")}}
	s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}})
	app := mount(t, s)

	root := app.Get("firstElementChild")
	if root.Get("firstElementChild").Get("id").String() != "ts-add" {
		t.Fatal("the tile of TilesBefore leads the strip")
	}
	list := app.Call("querySelector", `[role="listbox"]`)
	if !list.Call("querySelector", "#ts-add").IsNull() {
		t.Error("a tile that is not a file stays out of the list of files")
	}
	if list.Call("querySelectorAll", `[role="option"]`).Length() != 1 {
		t.Error("the list holds the files")
	}
}

// A file on its way is a tile first among the files, busy while it goes; once the server has it the tile leaves (the
// file's own tile arrives with SetThumbs). A failed upload keeps its tile, says why, and its ✕ takes it away.
func TestThumbStrip_UploadShowsABusyTileUntilTheServerAnswers(t *testing.T) {
	s := &thumbstrip.ThumbStrip{OnRemove: func(string) {}}
	s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}})
	app := mount(t, s)
	uploads := func() js.Value {
		return app.Call("querySelectorAll", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartUpload).String())
	}

	sent := s.Upload("informe.pdf", "")
	failed := s.Upload("scan.pdf", "")
	if n := uploads().Length(); n != 2 {
		t.Fatalf("two files on their way are two upload tiles, got %d", n)
	}
	first := app.Call("querySelector", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartTile).String())
	if first.Call("querySelector", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartUpload).String()).IsNull() {
		t.Error("the newest upload leads the files, where its own tile will appear")
	}
	if uploads().Index(0).Call("getAttribute", widget.Busy.Key()).String() != widget.Busy.Value() {
		t.Error("an upload tile is busy while the file goes")
	}

	sent(nil)
	if n := uploads().Length(); n != 1 {
		t.Fatalf("a file the server has leaves its upload tile, %d left", n)
	}

	failed(errUpload("the server refused it"))
	up := uploads().Index(0)
	if up.Call("getAttribute", widget.Busy.Key()).String() == widget.Busy.Value() {
		t.Error("a failed upload is no longer busy")
	}
	if got := up.Get("textContent").String(); !contains(got, "the server refused it") {
		t.Errorf("a failed upload says why, got %q", got)
	}
	cross := up.Call("closest", "li").Call("querySelector", "."+thumbstrip.NameThumbStrip.Class(thumbstrip.PartRemove).String())
	if cross.IsNull() || cross.Get("hidden").Bool() {
		t.Fatal("a failed upload offers its ✕")
	}
	cross.Call("click")
	if n := uploads().Length(); n != 0 {
		t.Errorf("the ✕ of a failed upload takes it away, %d left", n)
	}
}

type errUpload string

func (e errUpload) Error() string { return string(e) }

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// A numbered file carries its number on the tile, and its ✕ names it by label and number.
func TestThumbStrip_NumberTagsTheTileAndNamesTheCross(t *testing.T) {
	s := &thumbstrip.ThumbStrip{OnRemove: func(string) {}}
	s.SetThumbs([]thumbstrip.Thumb{{ID: "1765000000", Label: "PDF", Number: "3"}, {ID: "a2", Label: "foto.jpg"}})
	app := mount(t, s)
	tiles := app.Call("querySelectorAll", "[role='option']")
	if got := tiles.Index(0).Call("querySelector", "[aria-hidden]").Get("textContent").String(); got != "3" {
		t.Errorf("the tile shows its number, got %q", got)
	}
	if !tiles.Index(1).Call("querySelector", "[aria-hidden]").IsNull() {
		t.Error("a file without a number draws no tag")
	}
	label := tiles.Index(0).Call("querySelector", "button[aria-label]").Call("getAttribute", "aria-label").String()
	if label != "Remove PDF 3" {
		t.Errorf("the ✕ names the file by label and number, got %q", label)
	}
}
