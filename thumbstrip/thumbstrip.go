// Package thumbstrip shows the files of a record as small tiles: a picture shows itself, any other file (a PDF) its
// name. Tapping a tile opens it (OnOpen) and marks it; its ✕ removes it (OnRemove).
//
//	s := &thumbstrip.ThumbStrip{OnOpen: show, OnRemove: remove}
//	s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}, {ID: "a2", Label: "informe.pdf"}})
//	s.SetImage("a1", url) // when the picture of a1 has arrived
package thumbstrip

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// NameThumbStrip is the widget name of the strip.
const NameThumbStrip = widget.Name("thumbstrip")

const (
	PartTile   = widget.Part("tile")   // one file: the open button and its ✕
	PartOpen   = widget.Part("open")   // the button that opens the file
	PartImage  = widget.Part("image")  // the picture of an image file
	PartName   = widget.Part("name")   // the name of a file that is not a picture
	PartRemove = widget.Part("remove") // the ✕ that removes the file
)

var (
	clsRoot   = NameThumbStrip.Root()
	clsTile   = NameThumbStrip.Class(PartTile)
	clsOpen   = NameThumbStrip.Class(PartOpen)
	clsImage  = NameThumbStrip.Class(PartImage)
	clsName   = NameThumbStrip.Class(PartName)
	clsRemove = NameThumbStrip.Class(PartRemove)
)

// aria-selected takes the words, never presence alone.
const (
	ariaTrue  = "true"
	ariaFalse = "false"
)

// textRemove is the spoken name of the ✕ ("Remove informe.pdf").
const textRemove lang.Text = "Remove"

// Thumb is one file of the strip. Its tile shows Label until SetImage gives it a picture.
type Thumb struct {
	ID    string
	Label string
}

// ThumbStrip is the strip of a record's files.
type ThumbStrip struct {
	Element

	Selected *SignalString   // the id of the open file; created if nil
	OnOpen   func(id string) // a tile was tapped
	OnRemove func(id string) // its ✕ was tapped; nil draws no ✕

	thumbs []Thumb
	images []*SignalString // images[i] is the picture URL of thumbs[i]; "" shows its Label
	tiles  *SignalNodes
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

// SetThumbs replaces the files shown; each shows its Label until SetImage.
func (s *ThumbStrip) SetThumbs(thumbs []Thumb) {
	s.ensure()
	s.thumbs = thumbs
	s.images = make([]*SignalString, len(thumbs))
	nodes := make([]*Element, 0, len(thumbs))
	for i, t := range thumbs {
		s.images[i] = NewString("")
		nodes = append(nodes, s.tile(t, s.images[i]))
	}
	s.tiles.Set(nodes)
}

// SetImage shows the picture at url in the tile of the file id, in place of its name; an id not shown is ignored
// (its picture arrived after the files changed).
func (s *ThumbStrip) SetImage(id, url string) {
	for i, t := range s.thumbs {
		if t.ID == id {
			s.images[i].Set(url)
			return
		}
	}
}

// Thumbs returns the files shown.
func (s *ThumbStrip) Thumbs() []Thumb { return s.thumbs }

func (s *ThumbStrip) tile(t Thumb, image *SignalString) *Element {
	id := t.ID
	hasImage := DeriveBool(func() bool { return image.Get() != "" })
	noImage := DeriveBool(func() bool { return image.Get() == "" })
	open := Button().Set(clsOpen.AsAttr()).Attr("type", "button").Attr("title", t.Label).
		Child(Show(hasImage, func() *Element {
			return NewElement("img").Set(clsImage.AsAttr()).BindAttr("src", image).Attr("alt", t.Label)
		})).
		Child(Show(noImage, func() *Element { return Span().Set(clsName.AsAttr()).Text(t.Label) }))
	open.OnClick(func(Event) {
		s.Selected.Set(id)
		if s.OnOpen != nil {
			s.OnOpen(id)
		}
	})
	tile := Li().Set(clsTile.AsAttr()).Key("ts-"+id).Attr("role", "option").
		BindStateFunc(widget.Selected, func() bool { return s.Selected.Get() == id }).
		BindAttrFunc("aria-selected", func() string {
			if s.Selected.Get() == id {
				return ariaTrue
			}
			return ariaFalse
		}).
		Child(open)
	if s.OnRemove != nil {
		remove := Button().Set(clsRemove.AsAttr()).Attr("type", "button").
			Attr("aria-label", lang.Translate(textRemove).String()+" "+t.Label).Text("✕")
		remove.OnClick(func(Event) { s.OnRemove(id) })
		tile.Child(remove)
	}
	return tile
}

func (s *ThumbStrip) Render() *Element {
	s.ensure()
	return Ul().Set(clsRoot.AsAttr()).Attr("role", "listbox").BindChildren(s.tiles)
}
