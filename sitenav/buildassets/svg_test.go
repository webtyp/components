package buildassets

import "testing"

// TestSiteNav_IconIDsDoNotCollideWithElementIDs guards the namespace the
// sprite shares with the document. A <symbol id="x"> and an element id="x" are
// the same id as far as getElementById is concerned, and the sprite is
// injected first — so a collision silently hands every lookup to an invisible
// SVG node.
func TestSiteNav_IconIDsDoNotCollideWithElementIDs(t *testing.T) {
	const menuID = "sitenav-menu" // the id of sitenav's menu element (sitenav.go)
	for _, def := range IconSvg().Icons() {
		if def.Icon.ID() == menuID {
			t.Errorf("icon %q shares its id with the menu element; getElementById(%q) will return the sprite symbol instead of the menu", def.Icon.ID(), menuID)
		}
	}
}
