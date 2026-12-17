package buildassets

import (
	"webtyp.com/components/listgap"
	listselectbuildassets "webtyp.com/components/listselect/buildassets"
	"webtyp.com/components/targetdate"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the targetdate visual contract using the style DSL.
func RenderCSS() *css.Stylesheet {
	return sheet().Stylesheet()
}

// sheet builds the style Sheet.
func sheet() *widgetstyle.Sheet {
	s := widgetstyle.For(&targetdate.TargetDate{}).Root(
		widgetstyle.Fill(),
		widgetstyle.Stack(widgetstyle.SpaceNone),
	)
	listgap.Apply(s, targetdate.PartList)
	s.On(css.Mobile, targetdate.PartList, listgap.MobileOpts()...)
	listselectbuildassets.ApplyRow(s, targetdate.PartRow)
	listselectbuildassets.ApplyEdgeTag(s, targetdate.PartBadge)
	listselectbuildassets.ApplyHeader(s)

	return s.
		Part(targetdate.PartRow,
			widgetstyle.Anchor(),
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
			widgetstyle.ControlBox(),
			widgetstyle.As(widgetstyle.Page),
			widgetstyle.Interactive(widgetstyle.Page),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(targetdate.PartContent,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.Grow(),
			widgetstyle.Pad(widgetstyle.Space2),
		).
		Part(targetdate.PartLead,
			widgetstyle.StartContent(),
			widgetstyle.MediaBox(widgetstyle.AspectSquare),
			widgetstyle.ControlBox(),
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Divider(widgetstyle.SideEnd),
			widgetstyle.KeepSize(),
		).
		Part(targetdate.PartLeadStack,
			widgetstyle.Stack(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(), // weekday, day and month on one axis
		).
		Part(targetdate.PartLeadTop,
			widgetstyle.FontSize(widgetstyle.TextXs),
		).
		Part(targetdate.PartLeadMain,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(targetdate.PartLeadBottom,
			widgetstyle.FontSize(widgetstyle.TextXs),
		).
		Part(targetdate.PartLabel,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.Grow(),
		).
		// How many files the record holds: neutral data at the end of the label's line (skill ui-consistency).
		Part(targetdate.PartFiles,
			widgetstyle.Row(widgetstyle.Space1),
			widgetstyle.CenterContent(),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.KeepSize(),
		).
		Part(targetdate.PartFilesIcon,
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		When(widget.Selected, targetdate.PartRow,
			widgetstyle.As(widgetstyle.Accent),
		).
		Cue(widget.Hover, targetdate.PartRow,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Cue(widget.Focus, targetdate.PartRow,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Cue(widget.Press, targetdate.PartRow,
			widgetstyle.As(widgetstyle.Accent),
		)
}
