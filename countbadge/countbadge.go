package countbadge

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/widget"
)

// NameCountBadge is the widget name for countbadge.
const NameCountBadge = widget.Name("countbadge")

const (
	// PartBadge is the bubble itself. It straddles the host's top-end
	// corner (see css.go); the host must be an Anchor — position: relative —
	// so the bubble resolves against the button, not the page.
	PartBadge = widget.Part("badge")
	// PartWarning paints PartBadge at the Warning level.
	PartWarning = widget.Part("warning")
	// PartError paints PartBadge at the Error level.
	PartError = widget.Part("error")
)

var (
	clsBadge   = NameCountBadge.Class(PartBadge)
	clsWarning = NameCountBadge.Class(PartWarning)
	clsError   = NameCountBadge.Class(PartError)
)

// Level says how much a bubble asks for attention. No bubble means all is well; the three levels go from the
// calmest to the most urgent, and when one bubble stands for several things the most urgent wins.
type Level uint8

const (
	// Notice: something new, look when you can (unread messages, a new appointment). White bubble, amber figure.
	Notice Level = iota
	// Warning: safe, but look (changes kept only on this device while offline). Amber bubble, white figure.
	Warning
	// Error: look now (an action failed, a change the server refused). Red bubble, white figure.
	Error
)

// Fixed is the Level of a bubble that never changes level.
//
// Example: &countbadge.CountBadge{Count: n, Visible: clash, Level: countbadge.Fixed(countbadge.Error)}
func Fixed(l Level) func() Level {
	return func() Level { return l }
}

// CountBadge is a notification bubble: a count riding the top-end corner of
// the button that owns it. Out of the flow by construction (OnEdge), so the
// host keeps its box whether the bubble shows "1", "99" or nothing at all.
//
// Both signals are required:
//   - Count is the number to show, as text. It is a signal (not a string)
//     because the count changes without re-rendering the host.
//   - Visible decides whether the bubble paints. Showing "0" is noise — a
//     disabled commit button already says there is nothing to confirm — so
//     wire something that is false at zero (e.g. n > 0), not the mode.
type CountBadge struct {
	Element
	Count   *SignalString
	Visible *SignalBool
	// Level is the bubble's level now; nil is Notice. A function, not a value, so one bubble follows its module from
	// one level to another (offline, then a refused change): the signals it reads repaint the bubble.
	Level func() Level
}

// CurrentLevel is the level the bubble shows now.
func (b *CountBadge) CurrentLevel() Level {
	if b.Level == nil {
		return Notice
	}
	return b.Level()
}

func (b *CountBadge) WidgetName() widget.Name { return NameCountBadge }
func (b *CountBadge) WidgetKind() widget.Kind { return widget.Region }

func (b *CountBadge) Render() *Element {
	return Span().Class(clsBadge.String()).
		BindClassFunc(clsWarning.String(), func() bool { return b.CurrentLevel() == Warning }).
		BindClassFunc(clsError.String(), func() bool { return b.CurrentLevel() == Error }).
		BindText(b.Count).
		BindStateFunc(widget.Open, func() bool { return b.Visible.Get() && b.Count.Get() != "" })
}
