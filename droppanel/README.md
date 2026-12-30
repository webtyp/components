# DropPanel

A small panel that hangs from the control that was pressed: what a label in a list row explains. It floats over the whole
page, which stays sharp and in place, so the person never loses the row they pressed.

| Use | When |
|---|---|
| `droppanel` | the control is small (a label, an icon) and sits in a list: the panel is as wide as what it says |
| [`anchorpopover`](../anchorpopover/README.md) | the panel is as wide as the row it opens from; a sheet on a phone |
| [`modaldialog`](../modaldialog/README.md) | the person must answer before going on |

## Usage

```go
label := Button().Attr("type", "button").Text("Waiting ▾")
row.Child(&droppanel.DropPanel{
	Title: "Changes", Trigger: label,
	Content: Div().BindChildren(lines),
	OnPress: func() { load(lines) }, // Content may arrive after the panel opened
})
```

## Behaviour

- Esc, a press outside and a second press on the control close it; the browser does it, there is no state to keep.
- Neither a press on the control nor one inside the panel reaches the row behind.
- It opens under the control, or above it when there is no room below. A long body scrolls inside.
- A browser without `popover` (Chrome before 114: Windows 8.1 stops at 109) gets the same from a small script
  ([`buildassets/js.go`](buildassets/js.go)) that does nothing elsewhere.

`Hang(trigger, card)` is the floating alone, for a component with its own look: [`rowmenu`](../rowmenu/README.md) uses it.

## Parts

`panel`, `title`, `body`.
