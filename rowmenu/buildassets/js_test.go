package buildassets

import (
	"strings"
	"testing"
)

// The menu's popover fallback reaches the app, and steps aside where the browser has the API.
func TestRenderJS_PopoverFallbackOnlyWithoutTheAPI(t *testing.T) {
	scripts := RenderJS()
	if len(scripts) != 1 || scripts[0].Name != "" {
		t.Fatalf("want one script bundled into the app's own, got %+v", scripts)
	}
	if !strings.Contains(scripts[0].Content, "if ('popover' in HTMLElement.prototype") {
		t.Errorf("the fallback must do nothing in a browser with popover:\n%s", scripts[0].Content)
	}
}
