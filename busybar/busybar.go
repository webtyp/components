package busybar

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/time"
	"webtyp.com/widget"
)

const NameBusyBar = widget.Name("busybar")

const PartStripe = widget.Part("stripe")

var (
	clsRoot   = NameBusyBar.Root()
	clsStripe = NameBusyBar.Class(PartStripe)
)

const (
	showAfterMs = 150 // a wait shorter than this never shows: a fast answer must not flash the bar
)

// BusyBar is the app's one waiting indicator: a thin stripe that sweeps along the screen's top edge while
// something is in flight. Feed it the number of waits with Track (e.g. from rpc.WatchInFlight); it decides
// when to appear (after 150 ms) and leaves the moment the last wait ends.
//
// Example:
//
//	bar := &busybar.BusyBar{}
//	rpc.WatchInFlight(bar.Track)
type BusyBar struct {
	Element

	shown     *SignalBool
	showTimer time.Timer
	pending   int
}

func (b *BusyBar) WidgetName() widget.Name { return NameBusyBar }

// WidgetKind is Alert for its stacking layer: the stripe must sit above the page chrome. It carries no role (aria-hidden).
func (b *BusyBar) WidgetKind() widget.Kind { return widget.Alert }

// Track says how many waits are open now and whether the screen is about to be blocked reading a big answer
// (heavy: the bar shows at once, there is no time to wait the delay out). Zero waits hides the bar at once.
func (b *BusyBar) Track(n int, heavy bool) {
	b.pending = n
	b.signal()
	if heavy {
		b.stop(&b.showTimer)
		b.shown.Set(true)
		return
	}
	if n > 0 {
		if !b.shown.Get() && b.showTimer == nil {
			b.showTimer, _ = AfterFunc(showAfterMs, b.appear)
		}
		return
	}
	b.stop(&b.showTimer)
	b.shown.Set(false)
}

func (b *BusyBar) appear() {
	b.showTimer = nil
	if b.pending == 0 {
		return
	}
	b.shown.Set(true)
}

func (b *BusyBar) stop(t *time.Timer) {
	if *t != nil {
		(*t).Stop()
		*t = nil
	}
}

func (b *BusyBar) signal() {
	if b.shown == nil {
		b.shown = NewBool(false)
	}
}

func (b *BusyBar) Render() *Element {
	b.signal()
	return Div().
		Set(clsRoot.AsAttr()).
		Attr("aria-hidden", "true").
		StyleProp("--meter-fill", "100%").
		BindState(widget.Busy, b.shown).
		Child(Div().Set(clsStripe.AsAttr()))
}
