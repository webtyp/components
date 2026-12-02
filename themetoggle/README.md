# ThemeToggle

Signal-driven component to toggle the application theme (system, light, and dark).

## Features

- 3 states: `system`, `light`, and `dark`. With nothing saved it imposes neither: `<html>` is left
  alone and the icon shows the scheme in effect — the app's declared default
  (`css.Theme(css.DefaultLight())`) or, without one, the OS preference. Only a click
  writes `data-theme`.
- The choice is the person's (`preferences.OfThePerson("theme")`, [webtyp/preferences](https://github.com/webtyp/preferences)): it follows them to any device they sign in on and is erased from the browser when they sign out.
- A segmented control that adapts to its host container.
- Signal-driven: updates icon and labels surgically without re-rendering the whole button.

## Usage

```go
import (
	"webtyp.com/components/themetoggle"
	"webtyp.com/dom"
)

func main() {
	ts := &themetoggle.ThemeToggle{}
	dom.Append("body", ts)
	select {}
}
```
