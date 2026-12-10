//go:build wasm

package mediaviewer

import (
	"strings"
	"syscall/js"
)

const (
	pdfMagic = "%PDF-"
	pdfMIME  = "application/pdf"
	htmlMIME = "text/html;charset=utf-8"
)

func createPDFBlobURL(data []byte) string {
	if len(data) < len(pdfMagic) {
		return ""
	}
	for i := 0; i < len(pdfMagic); i++ {
		if data[i] != pdfMagic[i] {
			return ""
		}
	}
	arr := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(arr, data)
	parts := js.Global().Get("Array").New(1)
	parts.SetIndex(0, arr)
	opts := js.Global().Get("Object").New()
	opts.Set("type", pdfMIME)
	blob := js.Global().Get("Blob").New(parts, opts)
	return js.Global().Get("URL").Call("createObjectURL", blob).String()
}

func createHTMLBlobURL(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	arr := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(arr, data)
	parts := js.Global().Get("Array").New(1)
	parts.SetIndex(0, arr)
	opts := js.Global().Get("Object").New()
	opts.Set("type", htmlMIME)
	blob := js.Global().Get("Blob").New(parts, opts)
	return js.Global().Get("URL").Call("createObjectURL", blob).String()
}

func revokeBlobURL(u string) {
	if u == "" {
		return
	}
	js.Global().Get("URL").Call("revokeObjectURL", u)
}

// supportsInlinePDF reports whether the browser renders multi-page PDFs inline
// inside an <iframe>: false on Android Chrome (pdfViewerEnabled == false) and
// on iOS/iPadOS (WebKit freezes inline PDFs at page 1).
func supportsInlinePDF() bool {
	nav := js.Global().Get("navigator")
	if !nav.Truthy() {
		return false
	}
	if prop := nav.Get("pdfViewerEnabled"); prop.Type() == js.TypeBoolean && !prop.Bool() {
		return false
	}
	ua := nav.Get("userAgent").String()
	if strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad") || strings.Contains(ua, "iPod") {
		return false
	}
	// iPadOS Safari reports a Macintosh UA with multi-touch support.
	if strings.Contains(ua, "Macintosh") && nav.Get("maxTouchPoints").Int() > 1 {
		return false
	}
	return true
}
