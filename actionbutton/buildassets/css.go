package buildassets

import (
	"webtyp.com/components/actionbutton"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the actionbutton visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&actionbutton.ActionButton{}).
		// The root is the pressed element itself — the markup is
		// class="actionbutton actionbutton__primary", both rules on one node —
		// so it may not be ruleless (TestPairMarkupAndStylesheet). What belongs
		// here is the one thing the variants cannot supply: with Href set this
		// renders an <a>, which unlike a native <button> does not centre its own
		// label inside the padding Button() adds.
		Root(
			widgetstyle.CenterContent(),
		).
		Part(actionbutton.PartPrimary,
			widgetstyle.Button(widgetstyle.Primary),
		).
		Part(actionbutton.PartSecondary,
			widgetstyle.Button(widgetstyle.Secondary),
		).
		Part(actionbutton.PartDanger,
			widgetstyle.Button(widgetstyle.Danger),
		).
		Stylesheet()
}
