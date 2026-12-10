package statusbutton

import (
	"webtyp.com/components/countbadge"
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/widget"
)

// NameStatusButton is the widget name for statusbutton.
const NameStatusButton = widget.Name("statusbutton")

// PartLabel is the state in words, beside the bubble.
const PartLabel = widget.Part("label")

var (
	clsRoot  = NameStatusButton.Root()
	clsLabel = NameStatusButton.Class(PartLabel)
)

// StatusButton tells a state of the app in words, with a bubble on its top-end corner, and opens what explains it.
// It shows only while there is something to say: an empty Label hides it.
//
//	&statusbutton.StatusButton{Label: words, Detail: sentence, Badge: &countbadge.CountBadge{…}, OnClick: tray.Open}
type StatusButton struct {
	Element
	Label   *SignalString          // the state in a few words («Offline since 10:42»); "" hides the button. Required.
	Detail  *SignalString          // the whole state in a sentence: hover text and what a screen reader says; nil = Label
	Badge   *countbadge.CountBadge // the bubble; nil = none
	OnClick func()                 // nil = the button only tells
}

func (b *StatusButton) WidgetName() widget.Name { return NameStatusButton }
func (b *StatusButton) WidgetKind() widget.Kind { return widget.Disclosure }

func (b *StatusButton) Render() *Element {
	detail := b.Detail
	if detail == nil {
		detail = b.Label
	}
	btn := Button().Set(clsRoot.AsAttr()).Attr("type", "button").
		BindAttr("title", detail).
		BindAttr("aria-label", detail).
		BindStateFunc(widget.Open, func() bool { return b.Label.Get() != "" }).
		Child(Span().Set(clsLabel.AsAttr()).BindText(b.Label))
	if b.Badge != nil {
		btn.Child(b.Badge.Render())
	}
	if b.OnClick != nil {
		btn.OnClick(func(Event) { b.OnClick() })
	}
	return btn
}
