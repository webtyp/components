# UndoBar

«Undo» instead of «Are you sure?». A change is shown at once; a bar says what happened with an **Undo** button; the
change is committed only when the time runs out (`DefaultMillis`, 6 s — Material's snackbar range is 4–10 s). One bar,
one waiting change: a second change commits the first at once.

```go
bar := &undobar.UndoBar{}
footerSlot.Child(bar.Render())
bar.Queue("Reservation removed", func() { save(id) }, func() { redraw() })
```

## When

- **Can be taken back** (a status change, a record annulled or archived): remove at once and `Queue` it.
- **Deleted for real** (the row leaves the database, e.g. a patient with clinical history): keep the screen's
  confirmation. When the time ran out there would be nothing to restore.

The change lives only in the page while it waits: closing the page inside the time drops it. Call `Flush` when the
screen closes if it must reach the server.

## Parts

`text`, `button`.
