package buildassets

import (
	"webtyp.com/components/modaldialog"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the modaldialog visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&modaldialog.ModalDialog{}).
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
		// Capped + the body's Scroll() are a PAIR (see Capped): without a ceiling the panel grew past the screen, the body
		// never overflowed, and the whole dialog scrolled with its header cut off. ExtentNear leaves a margin of screen.
		Part(modaldialog.PartPanel, append(panelLook(), widgetstyle.Width(widgetstyle.Content), widgetstyle.Capped(widgetstyle.ExtentNear))...).
		// FillsScreen: the same panel over most of the screen, never taller than it: the header with its × stays in
		// view and the body scrolls inside.
		Part(modaldialog.PartPanelFull, append(panelLook(), widgetstyle.Width(widgetstyle.Most), widgetstyle.Fill(), widgetstyle.Capped(widgetstyle.ExtentNear))...).
		Part(modaldialog.PartHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.OneLine(),
			widgetstyle.CenterContent(),
		).
		Part(modaldialog.PartTitle,
			widgetstyle.Heading(),
			widgetstyle.Grow(),
		).
		// The body scrolls inside the panel: a body taller than the screen never pushes the header (and its ×) away.
		Part(modaldialog.PartBody,
			widgetstyle.Stack(widgetstyle.Space1),
			widgetstyle.Scroll(),
		).
		Part(modaldialog.PartClose,
			widgetstyle.Button(widgetstyle.Subtle),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.PadInline(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		Stylesheet()
}

// panelLook is what both panels share: the surface, its corners, its lift and its spacing.
func panelLook() []widgetstyle.Option {
	return []widgetstyle.Option{
		widgetstyle.As(widgetstyle.Panel),
		widgetstyle.Round(widgetstyle.RadiusLg),
		widgetstyle.Raise(widgetstyle.Popover),
		widgetstyle.Pad(widgetstyle.Space3),
		widgetstyle.Stack(widgetstyle.Space2),
	}
}
