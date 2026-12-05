//go:build !wasm

package stepaccordion

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS lays the steps out as a column of panels. The header reads left to
// right — number in a round badge, title, and the summary pushed to the end —
// like stepindicator's badge. What each step shows
// hangs off its phase: the body only while open, summary and Edit only once
// finished (widget.Locked). A locked step (widget.Disabled) shows its number
// and title, dimmed.
func (a *StepAccordion) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(a).
		Root(widgetstyle.Stack(widgetstyle.Space3)).
		Part(PartStep,
			widgetstyle.Stack(widgetstyle.Space3),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space4),
		).
		// ControlBox: every header is one control tall, so a finished step
		// (whose Edit button is a full-height control) lines up with the rest.
		Part(PartHeader,
			widgetstyle.Row(widgetstyle.Space3),
			widgetstyle.ControlBox(),
		).
		Part(PartBadge,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.CenterContent(),
			widgetstyle.As(widgetstyle.AccentWash),
			widgetstyle.Round(widgetstyle.RadiusFull),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(PartTitle,
			widgetstyle.Heading(),
		).
		Part(PartSummary,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.PushEnd(),
			widgetstyle.Hide(),
		).
		Part(PartEdit,
			widgetstyle.Button(widgetstyle.Bare),
			widgetstyle.Hide(),
		).
		Part(PartBody, widgetstyle.Hide()).
		WhenWithin(widget.Open, PartStep, PartBody, widgetstyle.Show()).
		WhenWithin(widget.Open, PartStep, PartBadge, widgetstyle.As(widgetstyle.Primary), widgetstyle.Round(widgetstyle.RadiusFull)).
		WhenWithin(widget.Locked, PartStep, PartSummary, widgetstyle.Show()).
		WhenWithin(widget.Locked, PartStep, PartEdit, widgetstyle.Show()).
		When(widget.Disabled, PartStep, widgetstyle.As(widgetstyle.Inactive)).
		Stylesheet()
}
