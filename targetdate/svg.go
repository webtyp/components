//go:build !wasm

package targetdate

import (
	paperclip "webtyp.com/icons/paperclip/buildassets"
	pencil "webtyp.com/icons/pencil/buildassets"
	selectall "webtyp.com/icons/selectall/buildassets"
	trash "webtyp.com/icons/trash/buildassets"
	"webtyp.com/svg/sprite"
)

// IconSvg registers the shared trash/pencil action glyphs from webtyp/icons,
// the same two the rows render through currentColor inside the check box and
// the crud view's footer buttons ship from their own IconSvg(), plus
// selectall, the selection header's own select-all glyph (listselect.Header), and the paperclip of a record's file
// count (model.Item.Files).
func (t *TargetDate) IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		trash.Def(),
		paperclip.Def(),
		pencil.Def(),
		selectall.Def(),
	)
}
