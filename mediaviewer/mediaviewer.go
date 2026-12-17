// Package mediaviewer is the framework's single document and media viewer:
// one region that displays a PDF (native browser viewer on desktop, OS native
// viewer via «Open PDF» on mobile browsers without inline PDF support), an
// image, or a video, with a shared header carrying the document title and the
// print button whenever the shown item is printable (PDF, HTML or image).
//
//	viewer := mediaviewer.New()
//	viewer.Show(mediaviewer.PDF("Endoscopy report", reportBytes))
//	viewer.Show(mediaviewer.Image("Photo 1", photoURL))
//	viewer.Show(mediaviewer.Video("Clip", clipURL))
package mediaviewer

import (
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/icons/compress"
	"webtyp.com/icons/expand"
	"webtyp.com/icons/printer"
	"webtyp.com/lang"
	"webtyp.com/print"
	"webtyp.com/widget"
)

// NameMediaViewer is the widget name for mediaviewer.
const NameMediaViewer = widget.Name("mediaviewer")

const (
	PartHeader   = widget.Part("header")   // top bar: the document name, then the tools at its end
	PartTitle    = widget.Part("title")    // document name
	PartTools    = widget.Part("tools")    // the tools at the end of the header: −, +, print, full screen, ✕
	PartZoomBtn  = widget.Part("zoom-btn") // zoom - / + button inside PartTools
	PartPrint    = widget.Part("print")    // print button (PDF and image only)
	PartClose    = widget.Part("close")    // ✕ at the end of PartTools, only when Close is set
	PartFull     = widget.Part("full")     // full screen on / off, inside PartTools
	PartIcon     = widget.Part("icon")     // printer glyph inside the button
	PartStage    = widget.Part("stage")    // area showing the document or media
	PartFrame    = widget.Part("frame")    // inline PDF <iframe> (desktop)
	PartImage    = widget.Part("image")    // <img>, at the zoom's width
	PartWhole    = widget.Part("whole")    // <img> in full screen: the whole picture, as large as the screen allows
	PartVideo    = widget.Part("video")    // <video>
	PartFallback = widget.Part("fallback") // mobile card when inline PDF is unavailable
	PartOpenLink = widget.Part("openlink") // «Open PDF» link inside the mobile card
	PartEmpty    = widget.Part("empty")    // placeholder when nothing is selected
)

const (
	pdfMagic = "%PDF-"
	pdfMIME  = "application/pdf"
	htmlMIME = "text/html;charset=utf-8"
)

// isPDF reports whether data starts with the PDF header: anything else is never framed.
func isPDF(data []byte) bool {
	return len(data) >= len(pdfMagic) && string(data[:len(pdfMagic)]) == pdfMagic
}

var (
	clsRoot     = NameMediaViewer.Root()
	clsHeader   = NameMediaViewer.Class(PartHeader)
	clsTitle    = NameMediaViewer.Class(PartTitle)
	clsTools    = NameMediaViewer.Class(PartTools)
	clsZoomBtn  = NameMediaViewer.Class(PartZoomBtn)
	clsPrint    = NameMediaViewer.Class(PartPrint)
	clsClose    = NameMediaViewer.Class(PartClose)
	clsFull     = NameMediaViewer.Class(PartFull)
	clsWhole    = NameMediaViewer.Class(PartWhole)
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
	textClose   lang.Text = "Close"
	textFull    lang.Text = "Full screen"
	textNotFull lang.Text = "Exit full screen"
	textZoomOut lang.Text = "Zoom out"
	textZoomIn  lang.Text = "Zoom in"
	textOpenPDF lang.Text = "Open PDF"
	textEmpty   lang.Text = "No document selected"
)

var zoomWidthsPx = []int{240, 320, 400, 480, 560}

type itemKind uint8

const (
	kindNone itemKind = iota
	kindPDF
	kindHTML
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
	html  []byte
}

// PDF creates a printable PDF item from raw PDF bytes.
func PDF(label lang.Text, data []byte) Item {
	return Item{kind: kindPDF, label: label, pdf: data}
}

// HTML creates a printable HTML document item from UTF-8 HTML bytes.
func HTML(label lang.Text, data []byte) Item {
	return Item{kind: kindHTML, label: label, html: data}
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
	return it.kind == kindPDF || it.kind == kindHTML || it.kind == kindImage
}

// MediaViewer displays one document or media item at a time.
type MediaViewer struct {
	Element

	// Close, when set, draws a ✕ at the end of the viewer's own toolbar, in its top-right corner, so what closes the
	// viewer is seen as part of it; it runs when the ✕ is pressed. nil: no ✕.
	Close func()

	current   Item
	blobURL   string
	htmlFrame *Element // the iframe showing the current HTML document; nil when none is on screen
	htmlCSS   string   // the CSS lifted out of the current HTML document (liftStyles), applied by FitFrame

	inlinePDF func() bool // nil => SupportsInlinePDF() (dom)

	body      *SignalNodes
	title     *SignalString
	printable *SignalBool
	zoomable  *SignalBool
	full      *SignalBool // the viewer fills the screen
	zoomIdx   int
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
	v.zoomable = NewBool(false)
	v.full = NewBool(false)
	v.zoomIdx = 1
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
	v.htmlFrame = nil
	v.current = item
	switch item.kind {
	case kindPDF:
		if isPDF(item.pdf) {
			v.blobURL = FileURL(item.pdf, pdfMIME)
		}
	case kindHTML:
		var page []byte
		page, v.htmlCSS = liftStyles(item.html)
		if len(page) > 0 {
			v.blobURL = FileURL(page, htmlMIME)
		}
	}
	if item.label != "" {
		v.title.Set(lang.Translate(item.label).String())
	} else {
		v.title.Set("")
	}
	v.printable.Set(item.Printable())
	v.zoomable.Set(item.kind == kindImage)
	v.body.Set([]*Element{v.renderBody()})
}

// Clear removes the current item and revokes any active PDF blob: URL.
func (v *MediaViewer) Clear() {
	v.Show(Item{})
}

// errHTMLNotShown: Print was asked for an HTML document whose frame is not on the page.
var errHTMLNotShown = fmt.Err("document", "not", "shown")

// Print sends the shown PDF or image to webtyp.com/print, and prints the shown HTML document from its own frame.
func (v *MediaViewer) Print() error {
	switch v.current.kind {
	case kindPDF:
		return print.PDF(v.current.pdf)
	case kindHTML:
		if v.htmlFrame == nil {
			return errHTMLNotShown
		}
		ref, ok := v.htmlFrame.Ref()
		if !ok {
			return errHTMLNotShown
		}
		ref.PrintFrame()
		return nil
	case kindImage:
		return print.Image(v.current.url)
	default:
		return nil
	}
}

func (v *MediaViewer) revokeBlob() {
	if v.blobURL != "" {
		ReleaseFileURL(v.blobURL)
		v.blobURL = ""
	}
}

func (v *MediaViewer) canInlinePDF() bool {
	if v.inlinePDF != nil {
		return v.inlinePDF()
	}
	return SupportsInlinePDF()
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

	zoomOutLabel := lang.Translate(textZoomOut).String()
	zoomOutBtn := Button().
		Set(clsZoomBtn.AsAttr()).
		Attr("type", "button").
		Attr("title", zoomOutLabel).
		Attr("aria-label", zoomOutLabel).
		Text("−").
		OnClick(func(Event) {
			if v.zoomIdx > 0 {
				v.zoomIdx--
				v.body.Set([]*Element{v.renderBody()})
			}
		})

	zoomInLabel := lang.Translate(textZoomIn).String()
	zoomInBtn := Button().
		Set(clsZoomBtn.AsAttr()).
		Attr("type", "button").
		Attr("title", zoomInLabel).
		Attr("aria-label", zoomInLabel).
		Text("+").
		OnClick(func(Event) {
			if v.zoomIdx < len(zoomWidthsPx)-1 {
				v.zoomIdx++
				v.body.Set([]*Element{v.renderBody()})
			}
		})

	fullLabel := func() string {
		if v.full.Get() {
			return lang.Translate(textNotFull).String()
		}
		return lang.Translate(textFull).String()
	}
	root := NewElement("section").Set(clsRoot.AsAttr())
	root.GetID()
	fullBtn := Button().
		Set(clsFull.AsAttr()).
		Attr("type", "button").
		BindAttrFunc("title", fullLabel).
		BindAttrFunc("aria-label", fullLabel).
		Child(Span().BindAttrBoolFunc("hidden", v.full.Get).Child(expand.Ref.Render(string(clsIcon)))).
		Child(Span().BindAttrBoolFunc("hidden", func() bool { return !v.full.Get() }).Child(compress.Ref.Render(string(clsIcon)))).
		OnClick(func(Event) {
			if ref, ok := root.Ref(); ok {
				ref.Fullscreen(!v.full.Get())
			}
		})

	zoomShown := func() bool { return v.zoomable.Get() && !v.full.Get() }
	tools := Div().
		Set(clsTools.AsAttr()).
		Child(
			// Zoom is for the picture in the record; in full screen it is already as large as it can be.
			Show(DeriveBool(zoomShown), func() *Element { return zoomOutBtn }),
			Show(DeriveBool(zoomShown), func() *Element { return zoomInBtn }),
			printBtn,
			fullBtn,
		)
	if v.Close != nil {
		closeLabel := lang.Translate(textClose).String()
		tools.Child(Button().
			Set(clsClose.AsAttr()).
			Attr("type", "button").
			Attr("title", closeLabel).
			Attr("aria-label", closeLabel).
			Text("✕").
			OnClick(func(Event) {
				if ref, ok := root.Ref(); ok {
					ref.Fullscreen(false)
				}
				v.Close()
			}))
	}

	// One thin row over the stage: the name, then the tools; nothing floats over the picture.
	header := Header().
		Set(clsHeader.AsAttr()).
		Child(Span().Set(clsTitle.AsAttr()).BindText(v.title), tools)

	v.body.Set([]*Element{v.renderBody()})
	stage := Div().
		Set(clsStage.AsAttr()).
		BindChildren(v.body)

	// In full screen a picture shows whole, as large as the screen allows; back, at its zoom again. The browser also
	// leaves full screen by itself (Esc): this hears both.
	return root.
		OnFullscreen(func(on bool) {
			v.full.Set(on)
			v.body.Set([]*Element{v.renderBody()})
		}).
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
	case kindHTML:
		frame := NewElement("iframe").
			Set(clsFrame.AsAttr()).
			Attr("title", v.title.Get()).
			Attr("src", v.blobURL)
		// The document arrives in a blob: frame that inherits the app's style-src 'self', without its
		// <style> (Show lifted it out): its CSS applies through CSSOM, each time it loads.
		css := v.htmlCSS
		frame.OnLoad(func(Event) {
			if ref, ok := frame.Ref(); ok {
				ref.FitFrame(css)
			}
		})
		v.htmlFrame = frame
		return frame
	case kindImage:
		idx := v.zoomIdx
		if idx < 0 || idx >= len(zoomWidthsPx) {
			idx = 1
		}
		if v.full.Get() {
			return NewElement("img").
				Set(clsWhole.AsAttr()).
				Attr("src", v.current.url).
				Attr("alt", v.title.Get())
		}
		return NewElement("img").
			Set(clsImage.AsAttr()).
			Attr("src", v.current.url).
			Attr("width", fmt.Convert(zoomWidthsPx[idx]).String()).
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
