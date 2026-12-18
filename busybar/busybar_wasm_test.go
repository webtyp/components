//go:build wasm

package busybar

import (
	"testing"
	"time"
)

func wait(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

func newBar() *BusyBar {
	b := &BusyBar{}
	b.Render()
	return b
}

// A wait shorter than 150 ms never shows the bar.
func TestShortWaitNeverShows(t *testing.T) {
	b := newBar()
	b.Track(1, false)
	wait(50)
	b.Track(0, false)
	wait(200)
	if b.shown.Get() {
		t.Fatal("a wait shorter than 150 ms must not show the bar")
	}
}

// A long wait shows the bar, and it leaves the moment the wait ends.
func TestLongWaitShowsAndLeavesWhenItEnds(t *testing.T) {
	b := newBar()
	b.Track(1, false)
	wait(250)
	if !b.shown.Get() {
		t.Fatal("a wait past 150 ms must show the bar")
	}
	b.Track(0, false)
	if b.shown.Get() {
		t.Fatal("the bar must leave as soon as the wait ends")
	}
}

// Two waits keep the bar until the last one ends.
func TestBarStaysWhileAnyWaitIsOpen(t *testing.T) {
	b := newBar()
	b.Track(2, false)
	wait(250)
	b.Track(1, false)
	if !b.shown.Get() {
		t.Fatal("one wait still open must keep the bar")
	}
	b.Track(0, false)
	if b.shown.Get() {
		t.Fatal("the bar must leave after the last wait")
	}
}

// A heavy answer shows the bar at once, without the 150 ms wait, and the bar stays until the waits end.
func TestHeavyAnswerShowsAtOnce(t *testing.T) {
	b := newBar()
	b.Track(1, false)
	b.Track(1, true)
	if !b.shown.Get() {
		t.Fatal("a heavy answer must show the bar immediately")
	}
	b.Track(1, false)
	if !b.shown.Get() {
		t.Fatal("the bar must stay while the wait is open")
	}
	b.Track(0, false)
	if b.shown.Get() {
		t.Fatal("the bar must leave when the waits end")
	}
}
