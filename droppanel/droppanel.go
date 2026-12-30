// Package droppanel is a small panel that hangs from the control that was pressed, over everything else on the page: what a
// label in a list row explains when it is pressed. The page behind stays sharp and in place.
//
// The panel is a native popover: it floats in the browser's top layer, so no scrolling ancestor clips it and the next row does
// not cover it, and Esc, a press outside and a second press on the control close it without code. A panel as wide as the row it
// opens from, or a sheet on a phone, is anchorpopover; a dialog that must be answered is modaldialog.
package droppanel

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// NameDropPanel is the widget identity.
const NameDropPanel = widget.Name("droppanel")

const (
	PartPanel = widget.Part("panel")
	PartTitle = widget.Part("title")
	PartBody  = widget.Part("body")
)

var (
	clsRoot  = NameDropPanel.Root()
	clsPanel = NameDropPanel.Class(PartPanel)
	clsTitle = NameDropPanel.Class(PartTitle)
	clsBody  = NameDropPanel.Class(PartBody)
)

// DropPanel is a control and the panel that hangs from it. The control may sit inside a row that listens to presses: neither
// a press on it nor one inside the panel reaches the row.
//
//	&droppanel.DropPanel{Title: "Changes", Trigger: label, Content: Div().BindChildren(lines), OnPress: load}
type DropPanel struct {
	Element

	// Title names the panel (English key, translated when drawn).
	Title lang.Text
	// Trigger is the control, a Button built by the caller. Required.
	Trigger *Element
	// Content is what the panel says. It may arrive after the panel opened. Required.
	Content Component
	// OnPress runs at each press of the control: the moment to load Content. Nil: nothing to load.
	OnPress func()
}

func (p *DropPanel) WidgetName() widget.Name { return NameDropPanel }
func (p *DropPanel) WidgetKind() widget.Kind { return widget.Disclosure }

func (p *DropPanel) Render() *Element {
	if p.Trigger == nil {
		panic("droppanel: Trigger is required")
	}
	if p.Content == nil {
		panic("droppanel: Content is required")
	}
	p.Trigger.Attr("aria-haspopup", "dialog").OnClick(func(Event) {
		if p.OnPress != nil {
			p.OnPress()
		}
	})
	title := Span().Set(clsTitle.AsAttr()).Text(lang.Translate(p.Title).String())
	card := Div().Set(clsPanel.AsAttr()).
		Attr("role", "dialog").
		Attr("aria-labelledby", title.GetID()).
		Child(title).
		Child(Div().Set(clsBody.AsAttr()).Child(p.Content))
	return Div().Set(clsRoot.AsAttr()).
		OnClick(func(e Event) { e.StopPropagation() }).
		Child(p.Trigger).
		Child(Hang(p.Trigger, card))
}

// Hang returns the popover that shows card hanging from trigger, right edge with right edge; pressing trigger opens and
// closes it. Put it beside trigger. A button inside card closes it with popovertarget = its id and
// popovertargetaction = "hide".
//
// The browser places it (CSS anchor positioning), above the control when there is no room below; one without anchor positioning shows it
// centred, one without popovers uses the script of buildassets.RenderJS.
func Hang(trigger, card *Element) *Element {
	// The popover itself carries no look: a `display` of ours would override the browser's «closed = hidden». Its look
	// is the card inside it.
	panel := Div().Attr("popover", "auto").Child(card)
	anchor := "--" + trigger.GetID()
	trigger.StyleProp("anchor-name", anchor).Attr("popovertarget", panel.GetID())
	return panel.StyleProp("position-anchor", anchor).
		StyleProp("position-area", "bottom span-left").
		StyleProp("position-try-fallbacks", "flip-block").
		StyleProp("inset", "auto").
		StyleProp("margin", "0").
		StyleProp("padding", "0").
		StyleProp("border", "0").
		StyleProp("background", "transparent").
		StyleProp("overflow", "visible")
}
