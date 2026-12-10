// Package thumbstrip shows the files of a record as small tiles: a picture shows itself, any other file (a PDF) its
// name. Tapping a tile opens it (OnOpen) and marks it; its ✕ removes it (OnRemove).
//
//	s := &thumbstrip.ThumbStrip{OnOpen: show, OnRemove: remove}
//	s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}, {ID: "a2", Label: "informe.pdf"}})
//	s.SetImage("a1", url) // when the picture of a1 has arrived
//	done := s.Upload("scan.pdf", "") // a file on its way: done(err) when the server answers
package thumbstrip

import (
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// NameThumbStrip is the widget name of the strip.
const NameThumbStrip = widget.Name("thumbstrip")

const (
	PartFiles  = widget.Part("files")  // the list of the files, after TilesBefore in the same grid
	PartTile   = widget.Part("tile")   // one file: the open button and its ✕
	PartOpen   = widget.Part("open")   // the button that opens the file
	PartImage  = widget.Part("image")  // the picture of an image file
	PartName   = widget.Part("name")   // the name of a file that is not a picture
	PartRemove = widget.Part("remove") // the ✕ that removes the file
	PartUpload = widget.Part("upload") // a file on its way: busy until the server answers (Upload)
	PartStatus = widget.Part("status") // why an upload failed
	PartNumber = widget.Part("number") // the file's number in its record, on the tile's bottom-right corner
)

var (
	clsRoot   = NameThumbStrip.Root()
	clsFiles  = NameThumbStrip.Class(PartFiles)
	clsTile   = NameThumbStrip.Class(PartTile)
	clsOpen   = NameThumbStrip.Class(PartOpen)
	clsImage  = NameThumbStrip.Class(PartImage)
	clsName   = NameThumbStrip.Class(PartName)
	clsRemove = NameThumbStrip.Class(PartRemove)
	clsUpload = NameThumbStrip.Class(PartUpload)
	clsStatus = NameThumbStrip.Class(PartStatus)
	clsNumber = NameThumbStrip.Class(PartNumber)
)

// attrHidden is HTML's own boolean "hidden": the picture or the name, whichever the tile does not show.
const attrHidden = "hidden"

// textRemove is the spoken name of the ✕ ("Remove informe.pdf").
const textRemove lang.Text = "Remove"

// Thumb is one file of the strip. Its tile shows Label until SetImage gives it a picture.
type Thumb struct {
	ID    string
	Label string
	// Number names the file among its record's files («3»), on the tile's corner: short where the ID is a long
	// timestamp. "" draws none.
	Number string
}

// Name is how a person tells this file from the others: «PDF 3», or the Label alone without a Number. The ✕ speaks
// it, and so should whoever asks before removing the file.
func (t Thumb) Name() string {
	if t.Number == "" {
		return t.Label
	}
	return t.Label + " " + t.Number
}

// ThumbStrip is the strip of a record's files.
type ThumbStrip struct {
	Element

	Selected *SignalString   // the id of the open file; created if nil
	OnOpen   func(id string) // a tile was tapped
	OnRemove func(id string) // its ✕ was tapped; nil draws no ✕
	// TilesBefore are tiles that are not files, shown first in the same grid: the ways to add one («Camera»,
	// «File»), so adding and what was added read as one control.
	TilesBefore []*Element

	thumbs  []Thumb
	images  []*SignalString // images[i] is the picture URL of thumbs[i]; "" shows its Label
	nodes   []*Element      // nodes[i] is the tile of thumbs[i]
	uploads []*Element      // the files on their way, newest first, shown before the files
	sent    int             // uploads started, so each upload tile has its own key
	tiles   *SignalNodes
}

func (s *ThumbStrip) WidgetName() widget.Name { return NameThumbStrip }
func (s *ThumbStrip) WidgetKind() widget.Kind { return widget.Listbox }

func (s *ThumbStrip) ensure() {
	if s.tiles == nil {
		s.tiles = NewNodes()
	}
	if s.Selected == nil {
		s.Selected = NewString("")
	}
}

// SetThumbs replaces the files shown; a new one shows its Label until SetImage. A file already shown keeps its tile
// and its picture: the tiles are keyed by id, so the page keeps that node, and a new tile would never reach it.
func (s *ThumbStrip) SetThumbs(thumbs []Thumb) {
	s.ensure()
	images := make([]*SignalString, len(thumbs))
	nodes := make([]*Element, len(thumbs))
	for i, t := range thumbs {
		if at := s.indexOf(t.ID); at >= 0 && s.thumbs[at].Label == t.Label {
			images[i], nodes[i] = s.images[at], s.nodes[at]
			continue
		}
		images[i] = NewString("")
		nodes[i] = s.tile(t, images[i])
	}
	s.thumbs, s.images, s.nodes = thumbs, images, nodes
	s.show()
}

// show puts the files on their way first, then the files.
func (s *ThumbStrip) show() {
	all := make([]*Element, 0, len(s.uploads)+len(s.nodes))
	s.tiles.Set(append(append(all, s.uploads...), s.nodes...))
}

// Upload shows a file on its way as the first tile, busy until done is called with the server's answer: done(nil)
// takes the tile away (the file's own tile comes with SetThumbs), done(err) keeps it, says err and offers a ✕ that
// takes it away. picture is the URL of the file's picture, "" to show label; the tile stops using it once done is
// called, so the caller may free it then.
func (s *ThumbStrip) Upload(label, picture string) (done func(err error)) {
	s.ensure()
	s.sent++
	busy := NewBool(true)
	problem := NewString("")
	// The picture only while the file goes: the caller may free its URL once done is called.
	showPicture := func() bool { return picture != "" && busy.Get() }
	var tile *Element
	leave := func() {
		for i, u := range s.uploads {
			if u == tile {
				s.uploads = append(s.uploads[:i:i], s.uploads[i+1:]...)
				s.show()
				return
			}
		}
	}
	remove := Button().Set(clsRemove.AsAttr()).Attr("type", "button").
		Attr("aria-label", lang.Translate(textRemove).String()+" "+label).Text("✕").
		BindAttrBoolFunc(attrHidden, busy.Get)
	remove.OnClick(func(Event) { leave() })
	tile = Li().Set(clsTile.AsAttr()).Key("ts-upload-"+fmt.Convert(s.sent).String()).Attr("role", "option").
		Attr("aria-disabled", "true").
		BindAttrFunc("aria-busy", func() string {
			if busy.Get() {
				return "true"
			}
			return "false"
		}).
		Child(Div().Set(clsUpload.AsAttr()).Attr("title", label).BindState(widget.Busy, busy).
			Child(NewElement("img").Set(clsImage.AsAttr()).Attr("src", picture).Attr("alt", label).
				BindAttrBoolFunc(attrHidden, func() bool { return !showPicture() })).
			Child(Span().Set(clsName.AsAttr()).Text(label).
				BindAttrBoolFunc(attrHidden, showPicture)).
			Child(Span().Set(clsStatus.AsAttr()).Attr("role", "alert").BindText(problem))).
		Child(remove)
	s.uploads = append([]*Element{tile}, s.uploads...)
	s.show()
	return func(err error) {
		if err == nil {
			leave()
			return
		}
		problem.Set(err.Error())
		busy.Set(false)
	}
}

func (s *ThumbStrip) indexOf(id string) int {
	for i, t := range s.thumbs {
		if t.ID == id {
			return i
		}
	}
	return -1
}

// SetImage shows the picture at url in the tile of the file id, in place of its name; an id not shown is ignored
// (its picture arrived after the files changed).
func (s *ThumbStrip) SetImage(id, url string) {
	if at := s.indexOf(id); at >= 0 {
		s.images[at].Set(url)
	}
}

// Thumbs returns the files shown.
func (s *ThumbStrip) Thumbs() []Thumb { return s.thumbs }

func (s *ThumbStrip) tile(t Thumb, image *SignalString) *Element {
	id := t.ID
	// Picture and name are both direct children, one hidden: the open part's MediaBox crops its own <img>.
	// The selected mark rides the part the stylesheet paints (PartOpen), not the tile around it.
	open := Button().Set(clsOpen.AsAttr()).Attr("type", "button").Attr("title", t.Label).
		BindStateFunc(widget.Selected, func() bool { return s.Selected.Get() == id }).
		Child(NewElement("img").Set(clsImage.AsAttr()).BindAttr("src", image).Attr("alt", t.Label).
			BindAttrBoolFunc(attrHidden, func() bool { return image.Get() == "" })).
		Child(Span().Set(clsName.AsAttr()).Text(t.Label).
			BindAttrBoolFunc(attrHidden, func() bool { return image.Get() != "" }))
	open.OnClick(func(Event) {
		s.Selected.Set(id)
		if s.OnOpen != nil {
			s.OnOpen(id)
		}
	})
	tile := Li().Set(clsTile.AsAttr()).Key("ts-"+id).Attr("role", "option").
		BindAttrBoolFunc("aria-selected", func() bool { return s.Selected.Get() == id }).
		Child(open)
	if t.Number != "" {
		tile.Child(Span().Set(clsNumber.AsAttr()).Attr("aria-hidden", "true").Text(t.Number))
	}
	if s.OnRemove != nil {
		remove := Button().Set(clsRemove.AsAttr()).Attr("type", "button").
			Attr("aria-label", lang.Translate(textRemove).String()+" "+t.Name()).Text("✕")
		remove.OnClick(func(Event) { s.OnRemove(id) })
		tile.Child(remove)
	}
	return tile
}

// Render draws the tiles of TilesBefore, then the files: one grid, while the files keep their own list (listbox) for a
// screen reader.
func (s *ThumbStrip) Render() *Element {
	s.ensure()
	root := Div().Set(clsRoot.AsAttr())
	for _, t := range s.TilesBefore {
		root.Child(t)
	}
	return root.Child(Ul().Set(clsFiles.AsAttr()).Attr("role", "listbox").BindChildren(s.tiles))
}
