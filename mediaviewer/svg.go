//go:build !wasm

package mediaviewer

import (
	printer "webtyp.com/icons/printer/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg hands the printer glyph to the sprite; the browser only receives the id.
func (v *MediaViewer) IconSvg() *sprite.Sprite {
	return sprite.NewSprite(printer.Def())
}
