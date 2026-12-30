package main

import (
	"webtyp.com/components/anchorpopover"
	"webtyp.com/components/composebar"
	"webtyp.com/components/droppanel"
	"webtyp.com/components/segmentedcontrol"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/sitenav"
	"webtyp.com/components/stepaccordion"
	"webtyp.com/components/tapinfotip"
	. "webtyp.com/dom"
	"webtyp.com/html"
	"webtyp.com/js"
)

func init() {
	// The (i) sits in a form, as a field places it: a tap must not submit the form (it tells "submit" if it does).
	fixtures["tapinfotip"] = func(log func(string)) Component {
		tip := &tapinfotip.TapInfotip{Help: "Document number, as written on the document."}
		tip.Init(nil)
		form := NewElement("form").ID("tip-form")
		form.Child(tip.Button(), tip.Panel())
		js.Global().Get("document").Call("addEventListener", "submit", js.FuncOf(func(this js.Value, args []js.Value) any {
			log("submit")
			return nil
		}))
		return form
	}
	fixtures["composebar"] = func(log func(string)) Component {
		return &composebar.ComposeBar{Placeholder: "Escribe...", SendLabel: "Enviar", OnSend: func(body string) { log(body) }}
	}
	fixtures["segmentedcontrol"] = func(log func(string)) Component {
		c := &segmentedcontrol.SegmentedControl{
			Options:  []segmentedcontrol.Option{{Value: "day", Label: "Day"}, {Value: "week", Label: "Week"}},
			Selected: "day",
			OnChange: func(v string) { log(v) },
		}
		c.Init(nil)
		return c
	}
	// Three steps; the first two advance by their own button; "reopened:<key>" is what OnReopen tells.
	fixtures["stepaccordion"] = func(log func(string)) Component {
		a := &stepaccordion.StepAccordion{}
		a.Steps = []stepaccordion.Step{
			{Key: "one", Title: "One", Body: html.Button().Attr("type", "button").Attr("name", "next-1").Text("next").OnClick(func(Event) { a.Advance("first") })},
			{Key: "two", Title: "Two", Body: html.Button().Attr("type", "button").Attr("name", "next-2").Text("next").OnClick(func(Event) { a.Advance("second") })},
			{Key: "three", Title: "Three", Body: html.P().Text("last")},
		}
		a.OnReopen = func(k string) { log("reopened:" + k) }
		a.Init(nil)
		return a
	}
	// A list clips and scrolls, and its row listens to presses: the panel must escape the first and never reach the second.
	fixtures["droppanel"] = func(record func(string)) Component {
		lines := NewNodes()
		p := &droppanel.DropPanel{
			Title:   "Changes",
			Trigger: html.Button().Attr("type", "button").Attr("name", "drop-trigger").Text("Waiting"),
			Content: html.Div().BindChildren(lines),
			OnPress: func() { lines.Set([]*Element{html.P().Text("Arrived 09:40")}) },
		}
		return html.Div().StyleProp("overflow", "hidden").StyleProp("height", "2rem").
			OnClick(func(Event) { record("row") }).Child(p)
	}
	// popOpen() / popClose() are the calls a screen makes on the popover from outside.
	fixtures["anchorpopover"] = func(func(string)) Component {
		trigger := html.Button().ID("pop-trigger").Attr("type", "button").Attr("name", "pop-trigger").Text("History")
		p := &anchorpopover.AnchorPopover{Title: "History", Trigger: trigger, Content: html.P().Text("rows")}
		p.Init(nil)
		js.Global().Set("popOpen", js.FuncOf(func(this js.Value, args []js.Value) any { p.Open(); return nil }))
		js.Global().Set("popClose", js.FuncOf(func(this js.Value, args []js.Value) any { p.Close(); return nil }))
		return p.Render()
	}
	fixtures["sitenav"] = func(func(string)) Component {
		return &sitenav.SiteNav{Links: []sitenav.NavItem{{Label: "A", Href: "/a"}}}
	}
	// Two pickers share the page; each tells which one chose what ("1:a", "2:b").
	fixtures["selectsearch"] = func(log func(string)) Component {
		ss1 := &selectsearch.SelectSearch{Options: []selectsearch.SsOption{{ID: "a", Label: "Option A"}}, OnSelect: func(id, _ string) { log("1:" + id) }}
		ss2 := &selectsearch.SelectSearch{Options: []selectsearch.SsOption{{ID: "b", Label: "Option B"}}, OnSelect: func(id, _ string) { log("2:" + id) }}
		ss1.Init(nil)
		ss2.Init(nil)
		return NewElement("div").Child(ss1).Child(ss2)
	}
}
