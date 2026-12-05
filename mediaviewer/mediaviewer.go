// Package mediaviewer is the framework's single document and media viewer:
// one region that displays a PDF (native browser viewer on desktop, OS native
// viewer via «Open PDF» on mobile browsers without inline PDF support), an
// image, or a video, with a shared header carrying the document title and the
// print button whenever the shown item is printable (PDF or image).
//
//	viewer := mediaviewer.New()
//	viewer.Show(mediaviewer.PDF("Endoscopy report", reportBytes))
//	viewer.Show(mediaviewer.Image("Photo 1", photoURL))
//	viewer.Show(mediaviewer.Video("Clip", clipURL))
package mediaviewer

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/icons/printer"
	"webtyp.com/lang"
	"webtyp.com/print"
	"webtyp.com/widget"
)

// NameMediaViewer is the widget name for mediaviewer.
const NameMediaViewer = widget.Name("mediaviewer")

const (
	PartHeader   = widget.Part("header")   // top bar: document title + print action
	PartTitle    = widget.Part("title")    // document name
	PartPrint    = widget.Part("print")    // print button (PDF and image only)
	PartIcon     = widget.Part("icon")     // printer glyph inside the button
	PartStage    = widget.Part("stage")    // area showing the document or media
	PartFrame    = widget.Part("frame")    // inline PDF <iframe> (desktop)
	PartImage    = widget.Part("image")    // <img>
	PartVideo    = widget.Part("video")    // <video>
	PartFallback = widget.Part("fallback") // mobile card when inline PDF is unavailable
	PartOpenLink = widget.Part("openlink") // «Open PDF» link inside the mobile card
	PartEmpty    = widget.Part("empty")    // placeholder when nothing is selected
)

var (
	clsRoot     = NameMediaViewer.Root()
	clsHeader   = NameMediaViewer.Class(PartHeader)
	clsTitle    = NameMediaViewer.Class(PartTitle)
	clsPrint    = NameMediaViewer.Class(PartPrint)
	clsIcon     = NameMediaViewer.Class(PartIcon)
	clsStage    = NameMediaViewer.Class(PartStage)
	clsFrame    = NameMediaViewer.Class(PartFrame)
	clsImage    = NameMediaViewer.Class(PartImage)
	clsVideo    = NameMediaViewer.Class(PartVideo)
	clsFallback = NameMediaViewer.Class(PartFallback)
	clsOpenLink = NameMediaViewer.Class(PartOpenLink)
	clsEmpty    = NameMediaViewer.Class(PartEmpty)
)

const (
	textPrint   lang.Text = "Print"
	textOpenPDF lang.Text = "Open PDF"
	textEmpty   lang.Text = "No document selected"
)

type itemKind uint8

const (
	kindNone itemKind = iota
	kindPDF
	kindImage
	kindVideo
)

// Item is a document or media asset to display in a MediaViewer. Build one
// with PDF, Image, or Video; the zero value clears the viewer.
type Item struct {
	kind  itemKind
	label lang.Text
	url   string
	pdf   []byte
}

// PDF creates a printable PDF item from raw PDF bytes.
func PDF(label lang.Text, data []byte) Item {
	return Item{kind: kindPDF, label: label, pdf: data}
}

// Image creates a printable image item from a URL.
func Image(label lang.Text, url string) Item {
	return Item{kind: kindImage, label: label, url: url}
}

// Video creates a video item from a URL (not printable).
func Video(label lang.Text, url string) Item {
	return Item{kind: kindVideo, label: label, url: url}
}

// Printable reports whether the item can be sent to webtyp.com/print.
func (it Item) Printable() bool {
	return it.kind == kindPDF || it.kind == kindImage
}

// MediaViewer displays one document or media item at a time.
type MediaViewer struct {
	Element

	current Item
	blobURL string

	inlinePDF func() bool // nil => supportsInlinePDF()

	body      *SignalNodes
	title     *SignalString
	printable *SignalBool
}

// New creates a MediaViewer ready to receive items through Show.
func New() *MediaViewer {
	v := &MediaViewer{}
	v.ensureSignals()
	return v
}

func (v *MediaViewer) WidgetName() widget.Name { return NameMediaViewer }
func (v *MediaViewer) WidgetKind() widget.Kind { return widget.Region }

func (v *MediaViewer) ensureSignals() {
	if v.body != nil {
		return
	}
	v.body = NewNodes()
	v.title = NewString("")
	v.printable = NewBool(false)
}

// Init registers cleanup so any active PDF blob: URL is revoked when the
// component leaves the screen.
func (v *MediaViewer) Init(ctx Ctx) {
	v.ensureSignals()
	if ctx != nil {
		ctx.OnCleanup(v.revokeBlob)
	}
}

// Show replaces the displayed item, revoking any previous PDF blob: URL.
func (v *MediaViewer) Show(item Item) {
	v.ensureSignals()
	v.revokeBlob()
	v.current = item
	if item.kind == kindPDF {
		v.blobURL = createPDFBlobURL(item.pdf)
	}
	if item.label != "" {
		v.title.Set(lang.Translate(item.label).String())
	} else {
		v.title.Set("")
	}
	v.printable.Set(item.Printable())
	v.body.Set([]*Element{v.renderBody()})
}

// Clear removes the current item and revokes any active PDF blob: URL.
func (v *MediaViewer) Clear() {
	v.Show(Item{})
}

// Print sends the currently displayed PDF or image to webtyp.com/print.
func (v *MediaViewer) Print() error {
	switch v.current.kind {
	case kindPDF:
		return print.PDF(v.current.pdf)
	case kindImage:
		return print.Image(v.current.url)
	default:
		return nil
	}
}

func (v *MediaViewer) revokeBlob() {
	if v.blobURL != "" {
		revokeBlobURL(v.blobURL)
		v.blobURL = ""
	}
}

func (v *MediaViewer) canInlinePDF() bool {
	if v.inlinePDF != nil {
		return v.inlinePDF()
	}
	return supportsInlinePDF()
}

// Render draws the common header (document name + print button when printable)
// and the stage showing the current PDF, image, video, or empty placeholder.
func (v *MediaViewer) Render() *Element {
	v.ensureSignals()

	printLabel := lang.Translate(textPrint).String()
	printBtn := Button().
		Set(clsPrint.AsAttr()).
		Attr("type", "button").
		Attr("title", printLabel).
		Attr("aria-label", printLabel).
		BindAttrBoolFunc("hidden", func() bool { return !v.printable.Get() }).
		Child(printer.Ref.Render(string(clsIcon))).
		OnClick(func(Event) { _ = v.Print() })

	header := Header().
		Set(clsHeader.AsAttr()).
		Child(
			Span().Set(clsTitle.AsAttr()).BindText(v.title),
			printBtn,
		)

	v.body.Set([]*Element{v.renderBody()})
	stage := Div().
		Set(clsStage.AsAttr()).
		BindChildren(v.body)

	return NewElement("section").
		Set(clsRoot.AsAttr()).
		Child(header, stage)
}

func (v *MediaViewer) renderBody() *Element {
	switch v.current.kind {
	case kindPDF:
		if v.canInlinePDF() {
			return NewElement("iframe").
				Set(clsFrame.AsAttr()).
				Attr("title", v.title.Get()).
				Attr("src", v.blobURL)
		}
		return Div().
			Set(clsFallback.AsAttr()).
			Child(
				A(v.blobURL).
					Set(clsOpenLink.AsAttr()).
					Attr("target", "_blank").
					Attr("rel", "noopener").
					Text(lang.Translate(textOpenPDF).String()),
			)
	case kindImage:
		return NewElement("img").
			Set(clsImage.AsAttr()).
			Attr("src", v.current.url).
			Attr("alt", v.title.Get())
	case kindVideo:
		return NewElement("video").
			Set(clsVideo.AsAttr()).
			Attr("src", v.current.url).
			Attr("controls", "").
			Attr("playsinline", "")
	default:
		return P().
			Set(clsEmpty.AsAttr()).
			Text(lang.Translate(textEmpty).String())
	}
}
