package buildassets

import (
	"strings"
	"testing"
)

func TestSiteNav_RenderJSIdempotentAndSafe(t *testing.T) {
	scripts := RenderJS()

	if len(scripts) != 1 || scripts[0].Content == "" {
		t.Fatal("RenderJS returned no script content")
	}
	jsStr := scripts[0].Content

	if !strings.Contains(jsStr, "__sitenavInit") {
		t.Errorf("RenderJS does not include idempotency guard __sitenavInit")
	}

	if !strings.Contains(jsStr, "document.addEventListener") {
		t.Errorf("RenderJS does not use document event delegation")
	}
}
