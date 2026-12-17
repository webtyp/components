package targetlist

import "webtyp.com/dom"

// scrollRowIntoView brings the row with id elID into view (dom honours prefers-reduced-motion).
func scrollRowIntoView(elID string) {
	if elID == "" {
		return
	}
	if ref, ok := dom.Get(elID); ok && ref != nil {
		ref.ScrollIntoView()
	}
}
