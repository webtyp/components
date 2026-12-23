// Package undobar is «Undo» instead of «Are you sure?»: a change is shown at once, a bar says what happened with an
// Undo button, and the change is committed only when the time runs out. One bar, one waiting change.
//
// It is for what can be taken back (a status change, a record that is annulled or archived). A record deleted for
// real keeps the screen's confirmation: when the time ran out there would be nothing to restore (owner rule,
// 2026-12-22, skill ui-consistency).
package undobar

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/time"
	"webtyp.com/widget"
)

// NameUndoBar is the widget identity.
const NameUndoBar = widget.Name("undobar")

const (
	PartText   = widget.Part("text")
	PartButton = widget.Part("button")
)

var (
	clsRoot   = NameUndoBar.Root()
	clsText   = NameUndoBar.Class(PartText)
	clsButton = NameUndoBar.Class(PartButton)
)

const textUndo lang.Text = "Undo"

// DefaultMillis is how long a change can be taken back: Material's snackbar range is 4–10 s.
const DefaultMillis = 6000

// UndoBar is the bar and the one change waiting behind it. Render it once where the footer sits; call Queue for each
// change.
//
//	bar := &undobar.UndoBar{}
//	bar.Queue("Reservation removed", func() { save(id) }, func() { redraw() })
type UndoBar struct {
	Element

	// Millis is the time to take the change back; 0 means DefaultMillis.
	Millis int

	said           *SignalString
	on             *SignalBool
	commit, revert func()
	timer          time.Timer
}

func (b *UndoBar) WidgetName() widget.Name { return NameUndoBar }
func (b *UndoBar) WidgetKind() widget.Kind { return widget.Alert }

func (b *UndoBar) init() {
	if b.on == nil {
		b.said, b.on = NewString(""), NewBool(false)
	}
}

// Waiting holds while a change can still be taken back.
func (b *UndoBar) Waiting() *SignalBool { b.init(); return b.on }

// Queue shows the bar with said and starts the time. When it runs out commit runs; Undo runs revert instead. A change
// queued while another waits commits the earlier one first: one bar never stands for two changes.
func (b *UndoBar) Queue(said lang.Text, commit, revert func()) {
	b.init()
	b.Flush()
	b.commit, b.revert = commit, revert
	b.said.Set(lang.Translate(said).String())
	b.on.Set(true)
	ms := b.Millis
	if ms <= 0 {
		ms = DefaultMillis
	}
	b.timer, _ = AfterFunc(ms, b.Flush)
}

// Flush commits the waiting change now (the time ran out, another change came, the screen closes).
func (b *UndoBar) Flush() {
	if fn := b.take(); fn.commit != nil {
		fn.commit()
	}
}

// Undo drops the waiting change: it never reached the server.
func (b *UndoBar) Undo() {
	if fn := b.take(); fn.revert != nil {
		fn.revert()
	}
}

type pair struct{ commit, revert func() }

// take clears the waiting change and hands back its callbacks.
func (b *UndoBar) take() pair {
	b.init()
	p := pair{b.commit, b.revert}
	if p.commit == nil && p.revert == nil {
		return p
	}
	if b.timer != nil {
		b.timer.Stop()
	}
	b.commit, b.revert, b.timer = nil, nil, nil
	b.on.Set(false)
	return p
}

// Render draws the bar; it shows only while a change waits.
func (b *UndoBar) Render() *Element {
	b.init()
	return Show(b.on, func() *Element {
		return Div().Set(clsRoot.AsAttr()).Attr("role", "status").Child(
			Span().Set(clsText.AsAttr()).BindText(b.said),
			Button().Attr("type", "button").Set(clsButton.AsAttr()).
				Text(lang.Translate(textUndo).String()).
				OnClick(func(Event) { b.Undo() }),
		)
	})
}
