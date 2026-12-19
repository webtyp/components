package buildassets

import (
	check "webtyp.com/icons/check/buildassets"
	pencil "webtyp.com/icons/pencil/buildassets"
	plus "webtyp.com/icons/plus/buildassets"
	trash "webtyp.com/icons/trash/buildassets"
	undo "webtyp.com/icons/undo/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg ships the five glyphs the footer draws: plus/undo for the toggle, trash/pencil for the bulk buttons and check
// for save. The same trash/pencil the list rows draw (listselect), so assetmin collapses each to one symbol.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(plus.Def(), undo.Def(), trash.Def(), pencil.Def(), check.Def())
}
