// Package rowmenu is the ⋮ menu of a list row: every action on one record, one press from the row, the same in every list.
//
// The framework gives the base — Select several, Delete — and the module adds what is its own: a Choice (one value
// among a few, e.g. the status) and Items (a custom action each). A callback left nil draws nothing.
//
// There is no «Edit»: pressing the row already opens the record with its fields editable, and a menu holds only what
// the row's press cannot do (owner, 2026-12-22).
//
// The panel is a native popover: it floats in the browser's top layer, so no scrolling ancestor clips it, and Esc, a press
// outside and the press of an item close it without code. It hangs from the ⋮ button (CSS anchor positioning).
package rowmenu

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// NameRowMenu is the widget identity.
const NameRowMenu = widget.Name("rowmenu")

const (
	PartTrigger    = widget.Part("trigger")
	PartPanel      = widget.Part("panel")
	PartHeading    = widget.Part("heading")
	PartChoices    = widget.Part("choices")
	PartChoice     = widget.Part("choice")
	PartItem       = widget.Part("item")
	PartItemDanger = widget.Part("item-danger")
)

var (
	clsRoot       = NameRowMenu.Root()
	clsTrigger    = NameRowMenu.Class(PartTrigger)
	clsPanel      = NameRowMenu.Class(PartPanel)
	clsHeading    = NameRowMenu.Class(PartHeading)
	clsChoices    = NameRowMenu.Class(PartChoices)
	clsChoice     = NameRowMenu.Class(PartChoice)
	clsItem       = NameRowMenu.Class(PartItem)
	clsItemDanger = NameRowMenu.Class(PartItemDanger)
)

const (
	textOptions lang.Text = "Options"
	textSelect  lang.Text = "Select several…"
	textDelete  lang.Text = "Delete"
)

// ChoiceOption is one value a Choice offers. Key is what Pick receives; Label is the English key of its text.
type ChoiceOption struct {
	Key   string
	Label lang.Text
}

// Choice is one value among a few, drawn as a row of chips at the top of the menu: a press picks it and closes the menu.
// Current says which Option is in effect now (outline = passing, fill = in effect).
type Choice struct {
	Title   lang.Text
	Options []ChoiceOption
	Current func() string
	Pick    func(key string)
}

// Item is a custom action of the module.
type Item struct {
	Label lang.Text
	Pick  func()
}

// RowMenu is the ⋮ button and its menu. Put it inside the row, beside the content (not inside a button: it is one).
//
//	row.Child(&rowmenu.RowMenu{
//		Choice: &rowmenu.Choice{Title: "Condition", Options: opts, Current: cur, Pick: setStatus},
//		Items:  []rowmenu.Item{{Label: "Move to another day", Pick: move}},
//		Select: startSelecting, Delete: remove,
//	})
type RowMenu struct {
	Element

	// Choice is the module's value to pick, first in the menu. Nil: none.
	Choice *Choice
	// Items are the module's own actions, after the Choice.
	Items []Item
	// Select and Delete are the base the framework gives every list. Nil draws nothing; Delete is last and red.
	Select, Delete func()
}

func (m *RowMenu) WidgetName() widget.Name { return NameRowMenu }
func (m *RowMenu) WidgetKind() widget.Kind { return widget.Menu }

func (m *RowMenu) Render() *Element {
	trigger := Button().Attr("type", "button").Set(clsTrigger.AsAttr()).
		Attr("aria-label", lang.Translate(textOptions).String()).
		Attr("aria-haspopup", "menu").
		Text("⋮").
		// A press on ⋮ is not a press on the row behind it.
		OnClick(func(e Event) { e.StopPropagation() })

	// The popover itself carries no look: a `display` of ours would override the browser's «closed = hidden». Its look
	// is the card inside it.
	card := Div().Set(clsPanel.AsAttr()).Attr("role", "menu")
	panel := Div().Attr("popover", "auto").Child(card)
	// The panel hangs from the button: the browser anchors it, no measuring in Go. A browser without anchor positioning
	// shows it centred in the top layer, still usable.
	anchor := "--" + trigger.GetID()
	trigger.StyleProp("anchor-name", anchor).Attr("popovertarget", panel.GetID())
	panel.StyleProp("position-anchor", anchor).
		StyleProp("position-area", "bottom span-left").
		StyleProp("inset", "auto").
		StyleProp("margin", "0").
		StyleProp("padding", "0").
		StyleProp("border", "0").
		StyleProp("background", "transparent").
		StyleProp("overflow", "visible")

	// closing makes an item shut the popover declaratively, then run its callback once the popover is closed. The
	// browser closes it AFTER the click listeners and, on closing, hands focus back to ⋮: a callback run inside the
	// click would lose any focus it moves (a field it opens). Run on the next turn, after the close, its focus sticks.
	closing := func(b *Element, run func()) *Element {
		b.Attr("popovertarget", panel.GetID()).Attr("popovertargetaction", "hide")
		return b.OnClick(func(Event) {
			if run != nil {
				_, _ = AfterFunc(0, run)
			}
		})
	}

	if c := m.Choice; c != nil && len(c.Options) > 0 {
		card.Child(Span().Set(clsHeading.AsAttr()).Text(lang.Translate(c.Title).String()))
		chips := Div().Set(clsChoices.AsAttr()).Attr("role", "group")
		for _, o := range c.Options {
			key := o.Key
			chip := Button().Attr("type", "button").Set(clsChoice.AsAttr()).Attr("role", "menuitemradio").
				Text(lang.Translate(o.Label).String())
			if c.Current != nil {
				chip.BindStateFunc(widget.Current, func() bool { return c.Current() == key })
			}
			pick := c.Pick
			chips.Child(closing(chip, func() {
				if pick != nil {
					pick(key)
				}
			}))
		}
		card.Child(chips)
	}

	item := func(label lang.Text, cls widget.Class, run func()) *Element {
		return closing(Button().Attr("type", "button").Set(cls.AsAttr()).Attr("role", "menuitem").
			Text(lang.Translate(label).String()), run)
	}
	for _, it := range m.Items {
		card.Child(item(it.Label, clsItem, it.Pick))
	}
	if m.Select != nil {
		card.Child(item(textSelect, clsItem, m.Select))
	}
	if m.Delete != nil {
		card.Child(item(textDelete, clsItemDanger, m.Delete))
	}

	return Div().Set(clsRoot.AsAttr()).Child(trigger).Child(panel)
}
