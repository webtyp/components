package buildassets

import (
	"strings"
	"testing"
)

func TestAssets_PrinterIconAndBlobMedia(t *testing.T) {
	if !strings.Contains(IconSvg().String(), `id="printer"`) {
		t.Error("IconSvg() must include printer symbol")
	}
	scripts := RenderJS()
	if len(scripts) != 1 || !scripts[0].BlobMedia {
		t.Errorf("RenderJS() = %+v, want BlobMedia=true", scripts)
	}
}
