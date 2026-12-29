# sidedrawer

A stage paired with a collapsible drawer on the inline-end edge. On a wide screen they share the width; on a phone
the drawer covers the stage. A button on the stage opens a closed drawer. `Top` stays above the drawer's content
while it scrolls (tabs, the name of what is open) and `Footer` holds actions that stay at its foot; `Badge` shows its count on the button too.

```go
&sidedrawer.SideDrawer{
    Stage:    preview,
    Drawer:   editor,
    TabLabel: textEdit,
    Open:     openSig,
}
```
