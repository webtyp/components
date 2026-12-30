# RowMenu

The ⋮ menu of a list row: every action on one record, one press from the row, the same in every list. The framework gives the
base — **Select several…**, **Delete** (last, red) — and the module adds what is its own: a `Choice` (one value among a
few, e.g. the status, drawn as chips) and `Items` (a custom action each). A callback left `nil` draws nothing.

## Usage

```go
row.Child(&rowmenu.RowMenu{
	Choice: &rowmenu.Choice{Title: "Condition", Options: opts, Current: cur, Pick: setStatus},
	Items:  []rowmenu.Item{{Label: "Move to another day", Pick: move}},
	Select: startSelecting, Delete: remove,
})
```

Put it **beside** the row's content, never inside a button (it is one). `targetlist.TargetList{Menu: …}` draws it on every row;
`crudview` gives every generic screen the base (Select several enters the bulk mode, Delete keeps the screen's confirmation).

There is no «Edit»: pressing the row already opens the record with its fields editable. A menu holds only what the row's
press cannot do; repeating the primary action adds an option that does nothing new.

## Behaviour

- The panel is a native `popover` (browser top layer): no scrolling ancestor clips it, and Esc, a press outside and the press of an
  item close it without code. It hangs from the ⋮ button with CSS anchor positioning (`position-anchor`, `position-area`); a browser
  without it shows the panel centred, still usable. A browser without `popover` (Chrome before 114: Windows 8.1 stops at 109)
  gets the same behaviour from a small script (`buildassets/js.go`) that does nothing elsewhere.
- A press on ⋮ does not reach the row behind it.
- A pick runs **after** the menu closed (next turn): the browser hands focus back to ⋮ when a popover closes, so a
  callback run inside the click would lose the focus it moves (a field it opens). Run later, its `Ref().Focus()` sticks.
- Offer only what is allowed: a `Choice` lists the values the record may take now, and `Delete` is left `nil` when it may not be
  deleted. A status change is saved by the host on the first press and the host offers «Undo» (see the booking desk).

In selection mode the host hides the ⋮ and the row's `listselect` check takes its place: style the row with
`listselectbuildassets.ApplyRowInFlow` and append the check as the row's last child.

## Parts

`trigger`, `panel`, `heading`, `choices`, `choice`, `item`, `item-danger`.
