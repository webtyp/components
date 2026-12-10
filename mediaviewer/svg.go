//go:build !wasm

package mediaviewer

import (
	compress "webtyp.com/icons/compress/buildassets"
	expand "webtyp.com/icons/expand/buildassets"
	printer "webtyp.com/icons/printer/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg hands the printer and full-screen glyphs to the sprite; the browser only receives the ids.
func (v *MediaViewer) IconSvg() *sprite.Sprite {
	return sprite.NewSprite(printer.Def(), expand.Def(), compress.Def())
}
