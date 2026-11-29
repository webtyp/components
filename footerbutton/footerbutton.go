package footerbutton

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/svg"
	"webtyp.com/widget"
)

const NameFooterButton = widget.Name("footerbutton")

const (
	PartRow  = widget.Part("row")
	PartBack = widget.Part("back")
	PartIcon = widget.Part("icon")
)

var (
	clsRoot = NameFooterButton.Root()
	clsRow  = NameFooterButton.Class(PartRow)
	clsBack = NameFooterButton.Class(PartBack)
	clsIcon = NameFooterButton.Class(PartIcon)
)

// Row wraps reactive footer buttons so they fill the desktop footer bar and
// stay shrink-to-fit 50px squares on mobile, matching crudview's footer.
func Row(nodes *SignalNodes) *Element {
	return Div().Set(clsRow.AsAttr()).BindChildren(nodes)
}

// Variant chooses the colour role of a card-footer button: Primary (default,
// main action) or Back (amber accent, cancels/returns to the other card).
type Variant int

const (
	Primary Variant = iota
	Back
)

// FooterButton is the standard icon button for a SecondaryCard.Footer: a
// full-width Grow bar on desktop and an exact 50px square on mobile, with its
// SVG glyph boxed to IconMd so no module can ever ship an unboxed 300×150 icon.
//
// Example:
//
//	&footerbutton.FooterButton{Icon: undo.Ref, Label: "Back", Variant: footerbutton.Back, OnClick: goBack}
type FooterButton struct {
	Element
	Icon    svg.Icon
	Name    string
	Label   string
	Variant Variant
	OnClick func()
}

func (b *FooterButton) WidgetName() widget.Name { return NameFooterButton }
func (b *FooterButton) WidgetKind() widget.Kind { return widget.Region }

func (b *FooterButton) Render() *Element {
	cls := clsRoot
	if b.Variant == Back {
		cls = clsBack
	}
	btn := Button().
		Set(cls.AsAttr()).
		Attr("type", "button").
		Attr("aria-label", b.Label).
		Attr("title", b.Label).
		Child(b.Icon.Render(clsIcon.String()))
	if b.Name != "" {
		btn.Attr("name", b.Name)
	}
	if b.OnClick != nil {
		btn.OnClick(func(Event) { b.OnClick() })
	}
	return btn
}
