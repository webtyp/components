package buildassets

import (
	joystick "webtyp.com/icons/joystick/buildassets"
	shutter "webtyp.com/icons/shutter/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg hands the shutter and joystick glyphs to the sprite; the browser only receives the ids the buttons
// reference.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(shutter.Def(), joystick.Def())
}
