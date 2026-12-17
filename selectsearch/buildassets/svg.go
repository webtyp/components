package buildassets

import "webtyp.com/svg/sprite"
import "webtyp.com/components/selectsearch"

func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		sprite.Define(selectsearch.IconArrowDown, "0 0 16 16",
			sprite.Path("M1.5 4.5l6.5 7 6.5-7H1.5z"),
		),
	)
}
