//go:build !wasm

package modaldialog

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the modaldialog visual contract using the style DSL.
func (m *ModalDialog) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(m).
		// Backdrop(Viewport), not Fill(): in the flow the dialog was a flex item
		// of whatever mounted it and got dealt a column of that layout — a
		// sliver between the form and the list. A modal answers to the screen,
		// not to the box it happens to be mounted in.
		//
		// The wash (Veil) is this element's own background and the panel is its
		// in-flow child: a child always paints above its parent's background,
		// so the panel sits above the wash by construction — no sibling to
		// outrank, no stacking level to declare. Clicking the wash closes the
		// dialog (the panel stops the click from reaching the root; see
		// Render()). There is no click-catcher part anymore: a positioned
		// sibling is the one element the DSL cannot place under an in-flow
		// peer, which is why the catcher had to paint above the panel.
		Root(
			widgetstyle.Backdrop(widgetstyle.Viewport),
			widgetstyle.Veil(),
			widgetstyle.CenterContent(),
			widgetstyle.Pad(widgetstyle.Space4),
		).
		Part(PartPanel,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusLg),
			widgetstyle.Raise(widgetstyle.Popover),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.Width(widgetstyle.Content),
		).
		Part(PartHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.OneLine(),
			widgetstyle.CenterContent(),
		).
		Part(PartTitle,
			widgetstyle.Heading(),
			widgetstyle.Grow(),
		).
		Part(PartBody,
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(PartClose,
			widgetstyle.Button(widgetstyle.Subtle),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		Stylesheet()
}
