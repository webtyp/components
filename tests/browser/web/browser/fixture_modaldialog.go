package main

import (
	"webtyp.com/components/modaldialog"
	. "webtyp.com/dom"
	"webtyp.com/js"
)

func init() {
	// dlgOpen() / dlgClose() are what a screen calls on the dialog; dlgIsModal() says whether the open dialog is a
	// <dialog> shown modally (the browser's top layer); dlgEsc() does what the browser does on Esc (it closes the dialog itself).
	// fixtures["modaldialog"] is a short question with a button; "modaldialog-full" fills the screen.
	build := func(full bool) func(func(string)) Component {
		return func(func(string)) Component {
			m := &modaldialog.ModalDialog{Title: "Confirm", Content: NewElement("button").ID("dlg-ok").Attr("name", "dlg-ok").Text("OK"), FillsScreen: full}
			m.Init(nil)
			g := js.Global()
			dialog := func() js.Value { return g.Get("document").Call("querySelector", "dialog") }
			g.Set("dlgOpen", js.FuncOf(func(this js.Value, args []js.Value) any { m.Open(); return nil }))
			g.Set("dlgClose", js.FuncOf(func(this js.Value, args []js.Value) any { m.Close(); return nil }))
			g.Set("dlgIsModal", js.FuncOf(func(this js.Value, args []js.Value) any {
				if d := dialog(); d.Truthy() && d.Call("matches", ":modal").Bool() {
					return "yes"
				}
				return "no"
			}))
			// dlgReopen() closes and opens in the same breath, as a screen that swaps one dialog for another does:
			// the browser's close event of the first arrives after the second is already open and must not close it.
			g.Set("dlgReopen", js.FuncOf(func(this js.Value, args []js.Value) any { m.Close(); m.Open(); return nil }))
			g.Set("dlgEsc", js.FuncOf(func(this js.Value, args []js.Value) any { dialog().Call("close"); return nil }))
			return m.Render()
		}
	}
	fixtures["modaldialog"] = build(false)
	fixtures["modaldialog-full"] = build(true)
}
