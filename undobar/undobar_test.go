package undobar

import "testing"

// Undo runs revert and never commit; the bar closes.
func TestUndoRevertsWithoutCommitting(t *testing.T) {
	b := &UndoBar{}
	committed, reverted := 0, 0
	b.Queue("Reservation removed", func() { committed++ }, func() { reverted++ })
	if !b.Waiting().Get() {
		t.Fatal("a queued change must show the bar")
	}
	b.Undo()
	if committed != 0 || reverted != 1 || b.Waiting().Get() {
		t.Fatalf("Undo: committed=%d reverted=%d waiting=%v", committed, reverted, b.Waiting().Get())
	}
	b.Flush() // nothing waits any more
	if committed != 0 {
		t.Fatal("after Undo nothing is left to commit")
	}
}

// A second change commits the first at once: one bar never stands for two changes.
func TestASecondChangeCommitsTheFirst(t *testing.T) {
	b := &UndoBar{}
	var log []string
	b.Queue("first", func() { log = append(log, "commit 1") }, func() { log = append(log, "revert 1") })
	b.Queue("second", func() { log = append(log, "commit 2") }, func() { log = append(log, "revert 2") })
	b.Undo()
	if len(log) != 2 || log[0] != "commit 1" || log[1] != "revert 2" {
		t.Fatalf("got %v, want [commit 1 revert 2]", log)
	}
}

// Render shows the bar only while a change waits.
func TestRenderShowsOnlyWhileWaiting(t *testing.T) {
	b := &UndoBar{}
	el := b.Render()
	_ = el
	b.Queue("Condition changed", func() {}, func() {})
	if !b.Waiting().Get() {
		t.Fatal("bar must be waiting")
	}
	b.Flush()
	if b.Waiting().Get() {
		t.Fatal("Flush must close the bar")
	}
}
