package main

import (
	"webtyp.com/components/themetoggle"
	. "webtyp.com/dom"
	"webtyp.com/js"
	"webtyp.com/preferences"
)

// What the person and the page had before the toggle is drawn:
//
//	themeReset()       no saved theme, the document carries none of the attributes the toggle writes
//	themeForce("dark") the scheme the app or the OS imposes (color-scheme on the document)
//	themeSave("light") the theme the person chose before
//	docAttr("data-theme")  what the document carries now
func init() {
	g := js.Global()
	saved := preferences.OfThePerson("theme")
	g.Set("themeReset", js.FuncOf(func(this js.Value, args []js.Value) any {
		_ = saved.Forget()
		SetDocumentAttr("data-theme", "")
		SetDocumentAttr("style", "")
		return nil
	}))
	g.Set("themeForce", js.FuncOf(func(this js.Value, args []js.Value) any {
		SetDocumentAttr("style", "color-scheme: "+args[0].String())
		return nil
	}))
	g.Set("themeSave", js.FuncOf(func(this js.Value, args []js.Value) any { _ = saved.Set(args[0].String()); return nil }))
	g.Set("docAttr", js.FuncOf(func(this js.Value, args []js.Value) any {
		return GetDocumentAttr(args[0].String())
	}))
	fixtures["themetoggle"] = func(func(string)) Component {
		t := &themetoggle.ThemeToggle{}
		t.Init(nil)
		return t
	}
}
