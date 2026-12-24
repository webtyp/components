package buildassets

import (
	"webtyp.com/components/sitenav"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS defines the visual stylesheet for sitenav.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&sitenav.SiteNav{}).
		// StickyGlass: the bar stays at the top of the page while it scrolls,
		// over a translucent blurred surface, so the menu is always one tap
		// away without hiding the content behind an opaque slab. It owns the
		// background, so As() is gone. The bar is pinned only when it is a
		// direct child of the tall page column (landing renders it unwrapped).
		Root(
			widgetstyle.Row(widgetstyle.Space4),
			widgetstyle.StickyGlass(),
			widgetstyle.Pad(widgetstyle.Space3),
			widgetstyle.PadInline(widgetstyle.Space8),
			widgetstyle.CenterContent(),
		).
		On(css.Mobile, "", widgetstyle.PadInline(widgetstyle.Space4)).
		// The brand: the logo, and beside it the name with, under it, the second name the place is known by in the
		// subdued voice.
		Part(sitenav.PartBrand,
			widgetstyle.Row(widgetstyle.Space3),
			widgetstyle.KeepSize(),
		).
		Part(sitenav.PartBrandText,
			widgetstyle.Stack(widgetstyle.SpaceNone),
		).
		Part(sitenav.PartBrandName,
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(sitenav.PartBrandTagline,
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.Glyph(widgetstyle.Subtle),
		).
		// On a phone the menu — the part that normally absorbs the free space —
		// is collapsed, so the brand and the toggle were left floating in the
		// middle of the bar together. Growing the brand puts them back on
		// opposite edges, which is where a header reads from. GiveWay, not
		// Grow: a long name wraps inside the brand instead of pushing the
		// button onto a second row of a bar that stays pinned on screen.
		On(css.Mobile, sitenav.PartBrand, widgetstyle.GiveWay()).
		On(css.Mobile, sitenav.PartBrandName, widgetstyle.FontSize(widgetstyle.TextBase)).
		// The logo ships as whatever the site declares (WideLogoSrc/
		// CompactLogoSrc) — often an SVG whose viewBox has nothing to do with
		// a nav bar. KeepSize() alone only stops flex from stretching or
		// shrinking it; it does not cap its size, so a bare <img> renders at
		// its own intrinsic dimensions — a full-page illustration traced at
		// 918x478 becomes the entire header. LogoBox() is exactly this: cap
		// height to the row's control-height, width auto to keep the aspect
		// ratio (IconBox forces width=height, wrong for a non-square mark).
		Part(sitenav.PartLogo,
			widgetstyle.LogoBox(),
		).
		Part(sitenav.PartToggle,
			widgetstyle.IconBox(widgetstyle.IconMd),
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.KeepSize(),
			widgetstyle.CenterContent(),
		).
		// The two glyphs the button swaps between. Without a box of their own
		// each <svg> fell back to the replaced-element default of 300x150 and
		// spilled out of a 16px button, dragging the close cross halfway down
		// the hero. And with no rule choosing between them, both were painted
		// at once — the control showed a hamburger and a cross stacked.
		Part(sitenav.PartIconOpen, widgetstyle.IconBox(widgetstyle.IconSm)).
		Part(sitenav.PartIconClose, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Hide()).
		// WhenWithin, not When: the open state is written on the button (and on
		// the menu it controls), never on the glyphs themselves, so a rule that
		// selected the glyph's own attribute would match nothing.
		WhenWithin(widget.Open, sitenav.PartToggle, sitenav.PartIconOpen, widgetstyle.Hide()).
		WhenWithin(widget.Open, sitenav.PartToggle, sitenav.PartIconClose, widgetstyle.Show()).
		// The hamburger only exists where the links do not fit. Leaving it on
		// every viewport put a stray button next to a nav bar that was already
		// showing all six links.
		On(css.Tablet, sitenav.PartToggle, widgetstyle.Hide()).
		On(css.Desktop, sitenav.PartToggle, widgetstyle.Hide()).
		// The mirror image, and the reason RevealedBy sits inside On(): on a
		// phone the links collapse behind the toggle and come back with the
		// Open state the button writes; on anything wider they simply stay in
		// the row. Declared at the top level it would hide them on every
		// viewport. Before this, nothing was hidden at all — the six labels
		// stayed in the row and overflowed a narrow screen horizontally, and
		// the toggle was rendered, wired and useless.
		// Stack, not Row: revealed on a phone the links have the full width of
		// the bar and one line each. Kept as a row they ran off the side of
		// the screen — the same overflow the collapse exists to prevent, only
		// now behind a tap.
		// SpanFull: revealed, the links take a line of their own under the brand and the button.
		On(css.Mobile, sitenav.PartMenu, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.SpanFull(), widgetstyle.RevealedBy(widget.Open)).
		On(css.Mobile, sitenav.PartNav, widgetstyle.Stack(widgetstyle.Space2)).
		// Brand at the start, menu at the end: the reading order of every
		// professional site header. PushEnd, not Grow: the menu keeps its own
		// width and the free space goes in front of it.
		Part(sitenav.PartMenu,
			widgetstyle.Row(widgetstyle.Space4),
			widgetstyle.PushEnd(),
			widgetstyle.CenterContent(),
		).
		Part(sitenav.PartNav,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Part(sitenav.PartLink,
			widgetstyle.Pad(widgetstyle.Space2),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.FontSize(widgetstyle.TextSm),
			widgetstyle.FontWeight(widgetstyle.WeightMedium),
		).
		Cue(widget.Hover, sitenav.PartLink,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Cue(widget.Focus, sitenav.PartLink,
			widgetstyle.As(widgetstyle.AccentWash),
		).
		Part(sitenav.PartActions,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.KeepSize(),
		).
		Stylesheet()
}
