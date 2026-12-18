// Package anchorpopover is a panel that opens from a control and says where it came from: under the control on a
// desktop, a bottom sheet on a phone. Use it for what is consulted from a control (a history, a detail, a list);
// a dialog that must be answered is modaldialog.
package anchorpopover

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// NameAnchorPopover is the widget identity.
const NameAnchorPopover = widget.Name("anchorpopover")

const (
	PartBackdrop = widget.Part("backdrop")
	// PartPanel hangs under the control; PartPanelOver covers it (OverTrigger).
	PartPanel     = widget.Part("panel")
	PartPanelOver = widget.Part("panel-over")
	PartHandle    = widget.Part("handle")
	PartHeader    = widget.Part("header")
	PartTitle     = widget.Part("title")
	PartClose     = widget.Part("close")
	PartBody      = widget.Part("body")
)

var (
	clsRoot      = NameAnchorPopover.Root()
	clsBackdrop  = NameAnchorPopover.Class(PartBackdrop)
	clsPanel     = NameAnchorPopover.Class(PartPanel)
	clsPanelOver = NameAnchorPopover.Class(PartPanelOver)
	clsHandle    = NameAnchorPopover.Class(PartHandle)
	clsHeader    = NameAnchorPopover.Class(PartHeader)
	clsTitle     = NameAnchorPopover.Class(PartTitle)
	clsClose     = NameAnchorPopover.Class(PartClose)
	clsBody      = NameAnchorPopover.Class(PartBody)
)

const closeLabel lang.Text = "Close"

// AnchorPopover is a panel anchored to the control that opens it. The caller builds the control (Trigger) and what
// floats (Content); the popover wires the opening, the closing (×, Esc, a press outside) and the focus back to the control.
//
// Example:
//
//	trigger := Button().Attr("type", "button").Text("History")
//	p := &anchorpopover.AnchorPopover{Title: "History", Trigger: trigger, Content: list}
//	row.Child(p) // the popover renders the trigger itself; p.Open() / p.Close() / p.Toggle() work from code too
type AnchorPopover struct {
	Element

	// Title names the panel (English key, translated when drawn). It labels the dialog for screen readers.
	Title lang.Text
	// Trigger is the control that opens the panel, built by the caller (typically a Button). Required.
	Trigger *Element
	// Content is what floats. Required.
	Content Component
	// OverTrigger opens the panel over the control instead of under it: the panel starts at the control's top edge and covers it,
	// so it reads as the control opened up and the origin is never in doubt. Put the popover in a row of its own (the root is the
	// anchor), or the panel covers more than the control.
	OverTrigger bool

	open  *SignalBool
	panel *Element
}

func (p *AnchorPopover) WidgetName() widget.Name { return NameAnchorPopover }

// WidgetKind is Disclosure: a panel revealed by a control, one layer under a modal.
func (p *AnchorPopover) WidgetKind() widget.Kind { return widget.Disclosure }

func (p *AnchorPopover) Init(_ Ctx) {
	p.open = NewBool(false)
}

func (p *AnchorPopover) Render() *Element {
	if p.Trigger == nil {
		panic("anchorpopover: Trigger is required")
	}
	if p.Content == nil {
		panic("anchorpopover: Content is required")
	}

	p.Trigger.
		Attr("aria-haspopup", "dialog").
		BindAttrBool("aria-expanded", p.open).
		OnClick(func(Event) { p.Toggle() })

	panelClass := clsPanel
	if p.OverTrigger {
		panelClass = clsPanelOver
	}
	title := H2().Set(clsTitle.AsAttr()).Text(lang.Translate(p.Title).String())
	p.panel = Div().Set(panelClass.AsAttr()).
		Attr("role", "dialog").
		Attr("tabindex", "-1").
		Attr("aria-labelledby", title.GetID()).
		Child(Div().Set(clsHandle.AsAttr())).
		Child(Div().Set(clsHeader.AsAttr()).
			Child(title).
			Child(Button().Attr("type", "button").Set(clsClose.AsAttr()).
				Attr("aria-label", lang.Translate(closeLabel).String()).
				Text("×").
				OnClick(func(Event) { p.Close() }))).
		Child(Div().Set(clsBody.AsAttr()).Child(p.Content))

	// The backdrop renders BEFORE the panel: both sit on the same stacking layer and DOM order puts the panel on top.
	backdrop := Div().Set(clsBackdrop.AsAttr()).OnClick(func(Event) { p.Close() })

	return Div().Set(clsRoot.AsAttr()).
		BindState(widget.Open, p.open).
		OnKeyDown(func(e KeyEvent) {
			if e.Key() == KeyEscape && p.open.Get() {
				e.PreventDefault()
				p.Close()
			}
		}).
		Child(p.Trigger).
		Child(Show(p.open, func() *Element { return backdrop })).
		Child(Show(p.open, func() *Element { return p.panel }))
}

// Open shows the panel and moves the focus into it, so Esc works from the keyboard at once.
func (p *AnchorPopover) Open() {
	p.open.Set(true)
	if p.panel == nil {
		return
	}
	if ref, ok := p.panel.Ref(); ok {
		ref.Focus()
	}
}

// Close hides the panel and gives the focus back to the control it came from.
func (p *AnchorPopover) Close() {
	if !p.open.Get() {
		return
	}
	p.open.Set(false)
	if ref, ok := p.Trigger.Ref(); ok {
		ref.Focus()
	}
}

// Toggle opens a closed panel and closes an open one.
func (p *AnchorPopover) Toggle() {
	if p.open.Get() {
		p.Close()
		return
	}
	p.Open()
}

// IsOpen tells whether the panel is showing.
func (p *AnchorPopover) IsOpen() bool { return p.open.Get() }
