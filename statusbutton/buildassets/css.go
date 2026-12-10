package buildassets

import (
	"webtyp.com/components/statusbutton"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS: a quiet button (the state is not an action) that hosts the bubble on its corner, hidden while there is
// nothing to say.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&statusbutton.StatusButton{}).
		Root(widgetstyle.Button(widgetstyle.Secondary), widgetstyle.Anchor(), widgetstyle.RevealedBy(widget.Open)).
		Part(statusbutton.PartLabel, widgetstyle.FontSize(widgetstyle.TextSm)).
		Stylesheet()
}
