package main

import (
	"webtyp.com/components/chipgrid"
	. "webtyp.com/dom"
	"webtyp.com/js"
	"webtyp.com/lang"
)

func init() {
	hours := []chipgrid.Chip{{Value: "09:00", Label: "09:00"}, {Value: "09:30", Label: "09:30", Disabled: true}, {Value: "10:00", Label: "10:00"}}
	five := []chipgrid.Chip{{Value: "a", Label: "a"}, {Value: "b", Label: "b", Disabled: true}, {Value: "c", Label: "c"}, {Value: "d", Label: "d"}, {Value: "e", Label: "e", Disabled: true}}
	laterFirstDisabled := []chipgrid.Chip{{Value: "a", Label: "a", Disabled: true}, {Value: "b", Label: "b"}, {Value: "c", Label: "c"}}
	// A chip grid per case; cgSelected() says which chip is picked, cgSelect("c") picks one from outside and
	// cgChips("hours") hands the grid its chips (as a screen does when they arrive later).
	grid := func(chips []chipgrid.Chip, callback bool, empty string) func(log func(string)) Component {
		return func(log func(string)) Component {
			g := &chipgrid.ChipGrid{}
			if callback {
				g.OnPick = func(v string) { log(v) }
			}
			if empty != "" {
				g.Empty = lang.Text(empty)
			}
			g.Init(nil)
			g.SetChips(chips)
			gl := js.Global()
			gl.Set("cgSelected", js.FuncOf(func(this js.Value, args []js.Value) any { return g.Selected.Get() }))
			gl.Set("cgSelect", js.FuncOf(func(this js.Value, args []js.Value) any {
				g.Selected.Set(args[0].String())
				g.SetChips(chips)
				return nil
			}))
			gl.Set("cgChips", js.FuncOf(func(this js.Value, args []js.Value) any { g.SetChips(hours); return nil }))
			return g
		}
	}
	fixtures["chipgrid"] = grid(hours, true, "")
	fixtures["chipgrid-nocallback"] = grid(hours, false, "")
	fixtures["chipgrid-five"] = grid(five, true, "")
	fixtures["chipgrid-empty"] = grid(nil, false, "")
	fixtures["chipgrid-empty-custom"] = grid(nil, false, "Hours")
	fixtures["chipgrid-first-disabled"] = grid(laterFirstDisabled, true, "")
}
