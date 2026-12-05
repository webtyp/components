//go:build !wasm

package mediaviewer

import "webtyp.com/js"

// RenderJS declares that MediaViewer frames and displays in-memory blob: PDFs
// and media so sitec enables frame-src/img-src/media-src blob: in csp.json.
func (v *MediaViewer) RenderJS() []*js.Script {
	return []*js.Script{{BlobMedia: true}}
}
