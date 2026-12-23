package buildassets

import (
	check "webtyp.com/icons/check/buildassets"
	plus "webtyp.com/icons/plus/buildassets"
	trash "webtyp.com/icons/trash/buildassets"
	undo "webtyp.com/icons/undo/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg ships the four glyphs the footer draws: plus/undo for the toggle, trash for delete and check for save and
// for applying a bulk edit. The same trash the list rows draw (listselect), so assetmin collapses it to one symbol.
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(plus.Def(), undo.Def(), trash.Def(), check.Def())
}
