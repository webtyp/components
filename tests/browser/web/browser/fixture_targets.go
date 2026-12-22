package main

import (
	"strings"

	"webtyp.com/components/targetdate"
	"webtyp.com/components/targethour"
	"webtyp.com/components/targetlist"
	. "webtyp.com/dom"
	"webtyp.com/js"
	"webtyp.com/time"
)

// The three target components are interchangeable for crudview, so one set of page functions drives each of them:
//
//	setItems("1:a,2:b")  reloads the rows (id:label), as a filter or a calendar day switch does
//	selectID("x")        sets the selected id from outside
//	markRow("td-1")      stamps the row's node; isMarked("td-1") says whether the same node is still there
func driveTargets(set func(items [][2]string), selectID func(string)) {
	g := js.Global()
	g.Set("setItems", js.FuncOf(func(this js.Value, args []js.Value) any {
		var items [][2]string
		if spec := args[0].String(); spec != "" {
			for _, part := range strings.Split(spec, ",") {
				id, label, _ := strings.Cut(part, ":")
				items = append(items, [2]string{id, label})
			}
		}
		set(items)
		return nil
	}))
	g.Set("selectID", js.FuncOf(func(this js.Value, args []js.Value) any {
		selectID(args[0].String())
		return nil
	}))
	row := func(key string) js.Value { return g.Get("document").Call("querySelector", "[data-row='"+key+"']") }
	g.Set("markRow", js.FuncOf(func(this js.Value, args []js.Value) any {
		row(args[0].String()).Set("__same", true)
		return nil
	}))
	g.Set("isMarked", js.FuncOf(func(this js.Value, args []js.Value) any {
		if r := row(args[0].String()); r.Truthy() && r.Get("__same").Truthy() {
			return "yes"
		}
		return "no"
	}))
}

func init() {
	fixtures["targetdate"] = func(log func(string)) Component {
		td := &targetdate.TargetDate{Zone: time.MachineZone()}
		td.Init(nil)
		td.OnSelect = func(it targetdate.Item) { log(it.ID + ":" + it.Label) }
		set := func(items [][2]string) {
			var out []targetdate.Item
			for _, it := range items {
				out = append(out, targetdate.Item{ID: it[0], Label: it[1]})
			}
			td.SetItems(out)
		}
		set([][2]string{{"1", ""}, {"2", ""}})
		driveTargets(set, func(id string) { td.Selected.Set(id) })
		return td
	}
	fixtures["targetlist"] = func(log func(string)) Component {
		tl := &targetlist.TargetList{}
		tl.Init(nil)
		tl.OnSelect = func(it targetlist.Item) { log(it.ID + ":" + it.Label) }
		set := func(items [][2]string) {
			var out []targetlist.Item
			for _, it := range items {
				out = append(out, targetlist.Item{ID: it[0], Label: it[1]})
			}
			tl.SetItems(out)
		}
		set([][2]string{{"1", ""}, {"2", ""}})
		driveTargets(set, func(id string) { tl.Selected.Set(id) })
		return tl
	}
	fixtures["targethour"] = func(log func(string)) Component {
		th := &targethour.TargetHour{Zone: time.MachineZone()}
		th.Init(nil)
		th.FreeSlots = []string{"09:00", "10:30"}
		th.OnPickFree = func(hhmm string) { log(hhmm) }
		th.OnSelect = func(it targethour.Item) { log(it.ID + ":" + it.Label) }
		set := func(items [][2]string) {
			var out []targethour.Item
			for _, it := range items {
				out = append(out, targethour.Item{ID: it[0], Label: it[1]})
			}
			th.SetItems(out)
		}
		set([][2]string{{"1", ""}, {"2", ""}})
		driveTargets(set, func(id string) { th.Selected.Set(id) })
		return th
	}
}
