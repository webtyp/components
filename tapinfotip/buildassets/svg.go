package buildassets

import (
	circleinfo "webtyp.com/icons/circleinfo/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg hands the information glyph to the sprite. The geometry stays here,
// behind !wasm; the browser only receives the id the button references.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(circleinfo.Def())
}
