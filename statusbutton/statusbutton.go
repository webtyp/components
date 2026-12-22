package statusbutton

import (
	"webtyp.com/components/countbadge"
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/widget"
)

// NameStatusButton is the widget name for statusbutton.
const NameStatusButton = widget.Name("statusbutton")

const (
	// PartDot is the circular severity indicator on the leading side.
	PartDot = widget.Part("dot")
	// PartDotError paints PartDot at the Error level.
	PartDotError = widget.Part("dot-error")
	// PartLabel is the state in words.
	PartLabel = widget.Part("label")
	// PartCount is the inline numeric badge shown only when non-empty.
	PartCount = widget.Part("count")
	// PartCountError paints PartCount at the Error level.
	PartCountError = widget.Part("count-error")
	// PartError paints the pill at the Error level.
	PartError = widget.Part("error")
	// PartInteractive adds interactive pointer/hover/focus styling when OnClick is set.
	PartInteractive = widget.Part("interactive")
)

var (
	clsRoot        = NameStatusButton.Root()
	clsError       = NameStatusButton.Class(PartError)
	clsInteractive = NameStatusButton.Class(PartInteractive)
	clsDot         = NameStatusButton.Class(PartDot)
	clsDotError    = NameStatusButton.Class(PartDotError)
	clsLabel       = NameStatusButton.Class(PartLabel)
	clsCount       = NameStatusButton.Class(PartCount)
	clsCountError  = NameStatusButton.Class(PartCountError)
)

// StatusButton tells a state of the app in words as an integrated pill with a severity dot
// and an optional inline count, and opens what explains it when OnClick is set.
// It shows only while there is something to say: an empty Label hides it.
//
//	&statusbutton.StatusButton{Label: words, Detail: sentence, Count: n, Level: levelFn, OnClick: tray.Open}
type StatusButton struct {
	Element
	Label    *SignalString           // the state in a few words («Offline · 10:42»); "" hides the pill. Required.
	Detail   *SignalString           // the whole state in a sentence: hover text and aria-label; nil = Label
	Count    *SignalString           // optional inline count; "" hides the counter
	Level    func() countbadge.Level // severity level; nil defaults to Badge.CurrentLevel() or Warning
	Badge    *countbadge.CountBadge  // optional legacy source for Count/Level
	OnClick  func()                  // nil = non-interactive status pill
	CanClick *SignalBool             // optional gate for OnClick; nil = always clickable when OnClick != nil
}

func (b *StatusButton) WidgetName() widget.Name { return NameStatusButton }
func (b *StatusButton) WidgetKind() widget.Kind { return widget.Disclosure }

func (b *StatusButton) currentLevel() countbadge.Level {
	if b.Level != nil {
		return b.Level()
	}
	if b.Badge != nil {
		return b.Badge.CurrentLevel()
	}
	return countbadge.Warning
}

func (b *StatusButton) Render() *Element {
	detail := b.Detail
	if detail == nil {
		detail = b.Label
	}
	isError := func() bool { return b.currentLevel() == countbadge.Error }

	var root *Element
	if b.OnClick != nil {
		canClick := func() bool { return b.CanClick == nil || b.CanClick.Get() }
		root = Button().Set(clsRoot.AsAttr()).Attr("type", "button").
			BindClassFunc(clsInteractive.String(), canClick).
			OnClick(func(Event) {
				if canClick() {
					b.OnClick()
				}
			})
	} else {
		root = Div().Set(clsRoot.AsAttr()).Attr("role", "status")
	}

	tooltip := func() string {
		d := detail.Get()
		if d == "" || d == b.Label.Get() {
			return ""
		}
		return d
	}

	root.BindAttrFunc("title", tooltip).
		BindAttr("aria-label", detail).
		BindClassFunc(clsError.String(), isError).
		BindStateFunc(widget.Open, func() bool { return b.Label.Get() != "" }).
		Child(Span().Set(clsDot.AsAttr()).BindClassFunc(clsDotError.String(), isError)).
		Child(Span().Set(clsLabel.AsAttr()).BindText(b.Label))

	countSig := b.Count
	var countVisible *SignalBool
	if countSig == nil && b.Badge != nil {
		countSig = b.Badge.Count
		countVisible = b.Badge.Visible
	}
	if countSig != nil {
		root.Child(Span().Set(clsCount.AsAttr()).
			BindClassFunc(clsCountError.String(), isError).
			BindText(countSig).
			BindStateFunc(widget.Open, func() bool {
				if countVisible != nil && !countVisible.Get() {
					return false
				}
				return countSig.Get() != ""
			}))
	}
	return root
}
