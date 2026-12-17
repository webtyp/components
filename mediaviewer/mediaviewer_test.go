//go:build !wasm

package mediaviewer

import (
	"strings"
	"testing"
)

func TestMediaViewerShowsPDFImageVideoAndControlsPrintButton(t *testing.T) {
	v := New()

	// Empty state: print button hidden, empty placeholder shown.
	out := v.Render().String()
	if !printHidden(out) {
		t.Errorf("empty viewer must hide print button:\n%s", out)
	}
	if !strings.Contains(out, "No document selected") {
		t.Errorf("empty viewer missing placeholder:\n%s", out)
	}

	// PDF on desktop: inline <iframe>, print button visible (no data-hidden).
	v.Show(PDF("Endoscopy report", []byte("%PDF-1.4\n%%EOF\n")))
	out = v.Render().String()
	if !strings.Contains(out, "<iframe") {
		t.Errorf("desktop PDF must render inline iframe:\n%s", out)
	}
	if printHidden(out) {
		t.Errorf("PDF must show print button:\n%s", out)
	}
	if strings.Contains(out, "Open PDF") {
		t.Errorf("desktop PDF must not show mobile Open PDF fallback:\n%s", out)
	}
	if err := v.Print(); err != nil {
		t.Errorf("Print() on valid PDF failed: %v", err)
	}

	// PDF on mobile (inline PDF unsupported): Open PDF link, no iframe.
	v.inlinePDF = func() bool { return false }
	out = v.Render().String()
	if strings.Contains(out, "<iframe") {
		t.Errorf("mobile PDF must not render iframe:\n%s", out)
	}
	if !strings.Contains(out, "target='_blank'") || !strings.Contains(out, "Open PDF") {
		t.Errorf("mobile PDF must render Open PDF link:\n%s", out)
	}
	v.inlinePDF = nil

	// HTML: inline <iframe>, print button visible.
	v.Show(HTML("Voucher", []byte("<!doctype html><html><body>ok</body></html>")))
	out = v.Render().String()
	if !strings.Contains(out, "<iframe") {
		t.Errorf("HTML must render inline iframe:\n%s", out)
	}
	if printHidden(out) {
		t.Errorf("HTML must show print button:\n%s", out)
	}
	if err := v.Print(); err != errHTMLNotShown {
		t.Errorf("Print() of HTML whose frame is not on a page = %v, want errHTMLNotShown", err)
	}

	// Image: <img>, print button visible.
	v.Show(Image("Photo 1", "/files/1.jpg"))
	out = v.Render().String()
	if !strings.Contains(out, "<img") || !strings.Contains(out, "src='/files/1.jpg'") {
		t.Errorf("Image must render <img>:\n%s", out)
	}
	if printHidden(out) {
		t.Errorf("Image must show print button:\n%s", out)
	}
	if err := v.Print(); err != nil {
		t.Errorf("Print() on valid image failed: %v", err)
	}

	// Video: <video controls playsinline>, print button hidden.
	v.Show(Video("Clip", "/files/clip.mp4"))
	out = v.Render().String()
	if !strings.Contains(out, "<video") || !strings.Contains(out, "controls") {
		t.Errorf("Video must render <video controls>:\n%s", out)
	}
	if !printHidden(out) {
		t.Errorf("Video must hide print button:\n%s", out)
	}

	// Clear resets to empty.
	v.Clear()
	out = v.Render().String()
	if !strings.Contains(out, "No document selected") {
		t.Errorf("Clear() must restore empty state:\n%s", out)
	}
}

func TestMediaViewerRepeatableRenderAndCapabilities(t *testing.T) {
	v := New()
	v.Show(Image("Photo 1", "/files/1.jpg"))
	// Render twice (as dom.Show does on screen revisit) must not panic.
	_ = v.Render().String()
	_ = v.Render().String()

	if !strings.Contains(v.IconSvg().String(), `id="printer"`) {
		t.Error("IconSvg() must include printer symbol")
	}
	scripts := v.RenderJS()
	if len(scripts) != 1 || !scripts[0].BlobMedia {
		t.Errorf("RenderJS() = %+v, want BlobMedia=true", scripts)
	}
}

// A viewer that its screen can close shows the ✕ in its own top-right toolbar, so it reads as the viewer's; without
// Close there is none.
func TestMediaViewerDrawsItsCloseOnlyWhenTheScreenCanClose(t *testing.T) {
	v := New()
	if strings.Contains(v.Render().String(), NameMediaViewer.Class(PartClose).String()) {
		t.Fatal("a viewer without Close draws a ✕")
	}
	closed := 0
	v.Close = func() { closed++ }
	out := v.Render().String()
	tools := strings.Index(out, NameMediaViewer.Class(PartTools).String())
	cls := strings.Index(out, NameMediaViewer.Class(PartClose).String())
	if cls < 0 || tools < 0 || cls < tools {
		t.Fatalf("the ✕ must be inside the viewer's toolbar:\n%s", out)
	}
}

// printHidden reports whether the print button's own tag carries hidden.
func printHidden(out string) bool {
	at := strings.Index(out, string(clsPrint))
	if at < 0 {
		return false
	}
	end := strings.Index(out[at:], ">")
	return strings.Contains(out[at:at+end], " hidden")
}

// The viewer shows an HTML document without its <style> (the app's CSP would report each one) and applies the same
// CSS through CSSOM.
func TestLiftStyles_TakesEveryStyleOutAndKeepsTheRest(t *testing.T) {
	doc := []byte(`<html><head><style>.b{font-weight:700}</style></head><body><p class="b">Hi</p><style media="print">p{color:#000}</style></body></html>`)
	without, css := liftStyles(doc)
	if string(without) != `<html><head></head><body><p class="b">Hi</p></body></html>` {
		t.Fatalf("document without styles = %s", without)
	}
	if css != ".b{font-weight:700}p{color:#000}" {
		t.Fatalf("css = %q", css)
	}
	if same, css := liftStyles([]byte("<p>no style</p>")); string(same) != "<p>no style</p>" || css != "" {
		t.Fatalf("a document without <style> stays as it is, got %s %q", same, css)
	}
}
