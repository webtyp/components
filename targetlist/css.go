//go:build !wasm

package targetlist

import (
	"webtyp.com/components/listgap"
	"webtyp.com/components/listselect"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the targetlist visual contract using the style DSL.
func (t *TargetList) RenderCSS() *css.Stylesheet {
	return t.sheet().Stylesheet()
}

// sheet builds the style Sheet.
func (t *TargetList) sheet() *widgetstyle.Sheet {
	s := widgetstyle.For(t).Root(
		widgetstyle.Fill(),
		widgetstyle.Stack(widgetstyle.SpaceNone),
	)
	listgap.Apply(s, PartList)
	s.On(css.Mobile, PartList, listgap.MobileOpts()...)
	listselect.ApplyRow(s, PartRow)
	listselect.ApplyHeader(s)

	return s.
		Part(PartRow,
			widgetstyle.Anchor(),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.ControlBox(),
			widgetstyle.As(widgetstyle.Page),
			widgetstyle.Interactive(widgetstyle.Page),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(PartLabel,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Grow(),
		).
		// The badge is data (a code), not an action: neutral and outlined, never
		// the primary fill, which belongs to action buttons. It rides the row's
		// bottom-right edge, out of the flow (OnEdge), so the label always has
		// the row's whole width and the badge never moves — it does not wrap
		// under the label when the two do not fit side by side.
		Part(PartBadge,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.ChipBox(),
			widgetstyle.CenterContent(),
			widgetstyle.KeepSize(),
			widgetstyle.OnEdge(widgetstyle.EdgeBottom, widgetstyle.SideEnd, widgetstyle.SpaceNone, widgetstyle.Space3),
		).
		Part(PartAlertDot,
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.Space1),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.IconBox(widgetstyle.IconSm),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.As(widgetstyle.Danger),
			widgetstyle.RevealedBy(widget.Open),
		).
		When(widget.Selected, PartRow,
			widgetstyle.As(widgetstyle.Accent),
		).
		When(widget.RecentlyChanged, PartRow,
			widgetstyle.As(widgetstyle.AccentOutline),
		).
		// Outline for a passing state, fill for a confirmed one: hover and focus
		// outline the row in the accent and leave its content alone; pressed and
		// selected fill it.
		Cue(widget.Hover, PartRow,
			widgetstyle.As(widgetstyle.AccentOutline),
		).
		Cue(widget.Focus, PartRow,
			widgetstyle.As(widgetstyle.AccentOutline),
		).
		Cue(widget.Press, PartRow,
			widgetstyle.As(widgetstyle.Accent),
		)
}
