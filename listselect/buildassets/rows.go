package buildassets

import (
	"webtyp.com/components/listselect"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// ApplyRow adds the per-row selection-check skin to s (the host widget's
// sheet). The host calls this instead of hand-writing the block. row is the
// host's own row part (its class differs per widget), used only for the
// danger wash under a marked row.
//
// The check rides its row's top-end corner (OnEdge), out of the flow: the
// label never shifts when selection mode opens, and the box reads as a badge
// on the row rather than a column of its own.
//
// Three reveal facts, and each hangs off exactly the element that owns it:
//
//   - The BOX exists only inside the list root's Open state (selection mode).
//     In normal mode the root has no data-open, so there is no square at all —
//     not an empty one. Hide() is the sole display authority in the base rule;
//     the flex centring lives in the Open reveal, so nothing in the base
//     competes with it (a base rule mixing Hide() with CenterContent() emits
//     two `display` values and the revealed box comes back as a block, which
//     stacks its glyph off-centre — the exact defect this split fixes).
//
//   - WHICH GLYPH shows, and what colour the box wears, is the BOX's own
//     Selected/Invalid state — written by the row ONLY in selection mode (see
//     RowOf). Never the ROW's Selected/Invalid: those also mean "this is the
//     loaded record" in normal mode, and a glyph must never appear then.
//     Invalid → trash on a solid Danger box (white glyph via --color-on-danger);
//     Selected → pencil on a solid AccentInverse box (white via
//     --color-on-primary). A plain Accent/Inset box would tint the glyph
//     near-black through currentColor.
//
//   - The ROW carries the danger wash under the whole row while it is marked
//     for delete (the row binds Invalid too, alongside the box).
func ApplyRow(s *widgetstyle.Sheet, row widget.Part) *widgetstyle.Sheet {
	return applyRow(s, row, widgetstyle.OnEdge(widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.SpaceNone, widgetstyle.SpaceNone))
}

// ApplyRowInFlow is ApplyRow for a row that carries a ⋮ (components/rowmenu): the check is an ordinary child at the
// row's end, centred on the row's height, and takes the ⋮'s place while selection mode hides the menu. The host
// appends Check as the row's last child. One spot for "what can I do with this row", in both modes.
//
// It also pins the host row to OneLine() (flex-wrap: nowrap) so the trailing ⋮ / check stays anchored at the trailing
// edge while long row text wraps inside its Grow() box instead of pushing ⋮ onto a second line.
func ApplyRowInFlow(s *widgetstyle.Sheet, row widget.Part) *widgetstyle.Sheet {
	return applyRow(s.Part(row, widgetstyle.OneLine()), row)
}

func applyRow(s *widgetstyle.Sheet, row widget.Part, place ...widgetstyle.Option) *widgetstyle.Sheet {
	box := append([]widgetstyle.Option{widgetstyle.Hide()}, place...)
	box = append(box,
		widgetstyle.IconBox(widgetstyle.IconMd),
		widgetstyle.KeepSize(),
		widgetstyle.Round(widgetstyle.RadiusSm),
		// The resting square in selection mode: marked nothing yet. A
		// checked box overrides this from its own state rule below
		// (higher specificity: .check[data-x] beats .check).
		widgetstyle.As(widgetstyle.Inset),
		widgetstyle.Animate(widgetstyle.MotionFast),
	)
	return s.
		Part(listselect.PartSelCheck, box...).
		Part(listselect.PartSelCheckTrash,
			widgetstyle.Hide(),
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		Part(listselect.PartSelCheckPencil,
			widgetstyle.Hide(),
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		// Reveal the square only inside selection mode, as a centred flex box
		// so its single visible glyph sits dead centre. Row(SpaceNone) gives
		// Show() a flex display to restore; CenterContent aligns both axes.
		WhenWithin(widget.Open, "", listselect.PartSelCheck,
			widgetstyle.Show(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
		).
		// Glyph reveal + box colour: the box's OWN state, set only in
		// selection mode.
		WhenWithin(widget.Invalid, listselect.PartSelCheck, listselect.PartSelCheckTrash,
			widgetstyle.Show(),
		).
		WhenWithin(widget.Selected, listselect.PartSelCheck, listselect.PartSelCheckPencil,
			widgetstyle.Show(),
		).
		When(widget.Invalid, listselect.PartSelCheck,
			widgetstyle.As(widgetstyle.Danger),
		).
		When(widget.Selected, listselect.PartSelCheck,
			widgetstyle.As(widgetstyle.AccentInverse),
		).
		// The whole row, washed red while marked for delete.
		When(widget.Invalid, row,
			widgetstyle.As(widgetstyle.DangerWash),
		)
}

// ApplyEdgeTag styles part as the data tag of a list row (the doctor who attended, a code): neutral and outlined, on
// the row's bottom-right edge out of the flow, so the label keeps the whole width (skill ui-consistency). It straddles
// two surfaces — the row (white, or amber when selected) and the list under it (grey) — so it carries its own outline
// on the brightest background (Field): a tonal grey vanished into the grey list. One recipe for every list
// (targetdate, targethour, targetlist): their tags drifted apart when each had its own.
func ApplyEdgeTag(s *widgetstyle.Sheet, part widget.Part) *widgetstyle.Sheet {
	return s.Part(part,
		widgetstyle.As(widgetstyle.Field),
		widgetstyle.Round(widgetstyle.RadiusSm),
		widgetstyle.FontSize(widgetstyle.TextXs),
		widgetstyle.ChipBox(),
		widgetstyle.CenterContent(),
		widgetstyle.KeepSize(),
		widgetstyle.OnEdge(widgetstyle.EdgeBottom, widgetstyle.SideEnd, widgetstyle.SpaceNone, widgetstyle.Space3),
	)
}

// ApplyHeader adds the in-flow selection-header skin to s. The strip is the
// host root's first child, ALWAYS in flow: it never carries Hide(), so the
// list never shifts when selection mode opens or closes. Its reserved
// height is NOT a bespoke min-height and not the app's full control-row
// height (that reserves far more than an icon needs): listselect.PartSelSpacer is a
// child that stays visible in every mode, sized like the select-all box
// (IconBox(IconMd)), so the strip's natural flex height IS that icon's
// footprint — nothing bigger, nothing declared twice.
//
// The count is ALSO always visible — "k / N" is useful outside selection
// mode too (N alone answers "how many records are there"), so it is never
// gated on Open. Only the select-all BOX is: it is an action control that
// means nothing without selection mode, so it alone stays hidden until
// then. The always-visible spacer mirrors the box's exact footprint on the
// leading edge, which is what keeps the count truly centred in BOTH modes
// instead of recentring itself the moment the box appears — Header() builds
// the markup in that [spacer][count][box] order; PushEnd sends the box past
// the count to the strip's trailing edge without needing a fixed-width
// count.
//
// Unlike the per-row check (ApplyRow), nothing here is OnEdge: the strip is
// in flow, a normal row above the <ul>, so nothing can overlap the first row.
func ApplyHeader(s *widgetstyle.Sheet) *widgetstyle.Sheet {
	return s.
		Part(listselect.PartSelHeader,
			widgetstyle.Row(widgetstyle.Space2),
		).
		Part(listselect.PartSelSpacer,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.KeepSize(),
		).
		Part(listselect.PartSelAll,
			widgetstyle.Hide(),
			widgetstyle.PushEnd(),
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.KeepSize(),
			widgetstyle.Round(widgetstyle.RadiusSm),
			// The resting square: nothing marked yet, or not in selection
			// mode at all. A checked box overrides this from its own state
			// rule below (higher specificity: .sel-all[data-x] beats
			// .sel-all).
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Animate(widgetstyle.MotionFast),
		).
		// No Hide() here: it's the box's only child and rides whatever
		// visibility the box itself has — unlike the row's check glyphs
		// (ApplyRow), there is no second glyph to swap between.
		Part(listselect.PartSelAllIcon,
			widgetstyle.IconBox(widgetstyle.IconSm),
		).
		// Always visible — see the doc comment above — so Row+CenterContent
		// live directly in the base rule. That's safe ONLY because this
		// part carries no Hide(): mixing Hide() with CenterContent() in one
		// rule is what emits two conflicting `display` values elsewhere in
		// this file (see ApplyRow's doc comment) — there is no such
		// conflict here since display:flex is the only display this rule
		// ever states.
		Part(listselect.PartSelCount,
			widgetstyle.Grow(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		// Reveal the box only inside selection mode (see the doc comment
		// above for why the count needs no such reveal).
		WhenWithin(widget.Open, "", listselect.PartSelAll,
			widgetstyle.Show(),
			widgetstyle.Row(widgetstyle.SpaceNone),
			widgetstyle.CenterContent(),
		).
		// The box's OWN state (set by Header from the Mode) still tones the
		// background — Danger red while marked for delete, Accent amber
		// while marked for a bulk edit — only the glyph on top stopped
		// swapping. Solid fills — white glyph, opaque box.
		When(widget.Invalid, listselect.PartSelAll, widgetstyle.As(widgetstyle.Danger)).
		When(widget.Selected, listselect.PartSelAll, widgetstyle.As(widgetstyle.Accent))
}
