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
	if !strings.Contains(out, " hidden") {
		t.Errorf("empty viewer must hide print button:\n%s", out)
	}
	if !strings.Contains(out, "No document selected") {
		t.Errorf("empty viewer missing placeholder:\n%s", out)
	}

	// PDF on desktop: inline <iframe>, print button visible (no data-hidden).
	v.Show(PDF("Endoscopy report", []byte("%PDF-1.4\n%%EOF\n")))
	out = v.Render().String()
	if !strings.Contains(out, "<iframe") || !strings.Contains(out, "src='blob:pdf'") {
		t.Errorf("desktop PDF must render inline iframe:\n%s", out)
	}
	if strings.Contains(out, " hidden") {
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

	// Image: <img>, print button visible.
	v.Show(Image("Photo 1", "/files/1.jpg"))
	out = v.Render().String()
	if !strings.Contains(out, "<img") || !strings.Contains(out, "src='/files/1.jpg'") {
		t.Errorf("Image must render <img>:\n%s", out)
	}
	if strings.Contains(out, " hidden") {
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
	if !strings.Contains(out, " hidden") {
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
