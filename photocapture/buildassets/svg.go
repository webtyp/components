package buildassets

import (
	camera "webtyp.com/icons/camera/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg hands the camera glyph to the sprite; the browser only receives the id the button references.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(camera.Def())
}
