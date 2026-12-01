// Package floatbar is a reusable floating contextual toolbar anchored above a
// selected item (e.g. a map space or a weekly time band). In rest state it
// renders configurable icon/text actions; while a gesture is active (Status
// set) it switches to a single live status readout in the same spot so the
// readout is never covered by the pointer or duplicated elsewhere.
package floatbar

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/svg"
	"webtyp.com/widget"
)

// NameFloatBar is the widget identity.
const NameFloatBar = widget.Name("floatbar")

const (
	PartAction       = widget.Part("action")
	PartActionActive = widget.Part("action-active")
	PartIcon         = widget.Part("icon")
	PartInfo         = widget.Part("info")
	PartStatus       = widget.Part("status")
)

var (
	clsRoot         = NameFloatBar.Root()
	clsAction       = NameFloatBar.Class(PartAction)
	clsActionActive = NameFloatBar.Class(PartActionActive)
	clsIcon         = NameFloatBar.Class(PartIcon)
	clsInfo         = NameFloatBar.Class(PartInfo)
	clsStatus       = NameFloatBar.Class(PartStatus)
)

// Action is one button inside a FloatBar.
type Action struct {
	Name    string   // stable button name attribute for tests and stories
	Label   string   // accessible aria-label/title (and visible text when Icon == "")
	Icon    svg.Icon // optional glyph rendered inside PartIcon
	Active  bool     // highlights the button in AccentInverse (e.g. active Move mode)
	OnClick func()
}

// FloatBar renders a floating contextual action bar (with optional Info text
// beside the actions) or, when Status is set, a live status pill (such as a
// time range during resize).
type FloatBar struct {
	Element
	Actions []Action
	Info    string // optional contextual readout shown beside Actions in rest state
	Status  string // live gesture status that replaces the bar while dragging/resizing
}

func (f *FloatBar) WidgetName() widget.Name { return NameFloatBar }
func (f *FloatBar) WidgetKind() widget.Kind { return widget.Toolbar }

func (f *FloatBar) Render() *Element {
	root := Div().Set(clsRoot.AsAttr()).
		Attr("role", "toolbar").
		OnPointerDown(func(e Event) { e.StopPropagation() })
	if f.Status != "" {
		root.Child(Span().Set(clsStatus.AsAttr()).Text(f.Status))
		return root
	}
	if f.Info != "" {
		root.Child(Span().Set(clsInfo.AsAttr()).Text(f.Info))
	}
	for _, a := range f.Actions {
		act := a
		cls := clsAction.String()
		if act.Active {
			cls += " " + clsActionActive.String()
		}
		btn := Button().Class(cls).
			Attr("type", "button").
			Attr("aria-label", act.Label).
			Attr("title", act.Label).
			OnPointerDown(func(e Event) { e.StopPropagation() })
		if act.Name != "" {
			btn.Attr("name", act.Name)
		}
		if act.Active {
			btn.Attr("aria-pressed", "true")
		}
		if act.Icon != "" {
			btn.Child(act.Icon.Render(clsIcon.String()))
		} else {
			btn.Text(act.Label)
		}
		if act.OnClick != nil {
			btn.OnClick(func(e Event) {
				e.StopPropagation()
				act.OnClick()
			})
		}
		root.Child(btn)
	}
	return root
}
