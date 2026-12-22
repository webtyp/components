package main

import (
	"webtyp.com/components/listselect"
	. "webtyp.com/dom"
	"webtyp.com/js"
	"webtyp.com/widget"
)

// listselectName is the widget identity the header is dressed with: the header belongs to whichever list uses it.
const listselectName = widget.Name("uitest")

func init() {
	// modeOn() / modeToggle("a") / modeDanger("1" or "0") are the calls a list makes on its selection mode from outside.
	fixtures["listselect"] = func(func(string)) Component {
		var m listselect.Mode
		ids := func() []string { return []string{"a", "b", "c"} }
		g := js.Global()
		g.Set("modeOn", js.FuncOf(func(this js.Value, args []js.Value) any { m.SetOn(true); return nil }))
		g.Set("modeToggle", js.FuncOf(func(this js.Value, args []js.Value) any { m.Toggle(args[0].String()); return nil }))
		g.Set("modeDanger", js.FuncOf(func(this js.Value, args []js.Value) any { m.SetDanger(args[0].String() == "1"); return nil }))
		return listselect.Header(&m, ids, listselectName)
	}
}
