package main

import (
	"webtyp.com/components/yeargrid"
	. "webtyp.com/dom"
	"webtyp.com/js"
)

// closureReason is as long as a person writes it: longer than the room left beside the last days of a month.
const closureReason = "The clinic does not open all day because of the internal year-end stocktaking, and it opens again on the first working day of January"

func init() {
	g := js.Global()
	dayCell := func(name string) js.Value {
		return g.Get("document").Call("querySelector", "[name='"+name+"']")
	}
	// pointOver("yg-12-30") / pointAway("yg-12-30") are the mouse arriving at a day and leaving it.
	pointer := func(event string) js.Func {
		return js.FuncOf(func(this js.Value, args []js.Value) any {
			cell := dayCell(args[0].String())
			cell.Call("scrollIntoView") // on a narrow window the grid scrolls sideways: a mouse only reaches a day in view
			cell.Call("dispatchEvent", g.Get("PointerEvent").New(event))
			return nil
		})
	}
	g.Set("pointOver", pointer("pointerenter"))
	g.Set("pointAway", pointer("pointerleave"))
	// nativeTip("yg-12-30") is the browser's own tooltip of a day, which no page can place or wrap.
	g.Set("nativeTip", js.FuncOf(func(this js.Value, args []js.Value) any {
		return dayCell(args[0].String()).Call("hasAttribute", "title").Bool()
	}))
	// tipOutside("") says which edges of the grid the tip crosses: "" when it is whole inside it. The card an app puts
	// the grid in clips what leaves it, so inside the window is not enough.
	g.Set("tipOutside", js.FuncOf(func(this js.Value, args []js.Value) any {
		box := func(class string) js.Value {
			return g.Get("document").Call("querySelector", class).Call("getBoundingClientRect")
		}
		tip, grid := box(".yeargrid__tip"), box(".yeargrid")
		out := ""
		for _, edge := range []string{"left", "top"} {
			if tip.Get(edge).Float() < grid.Get(edge).Float() {
				out += edge + " "
			}
		}
		for _, edge := range []string{"right", "bottom"} {
			if tip.Get(edge).Float() > grid.Get(edge).Float() {
				out += edge + " "
			}
		}
		return out
	}))
	fixtures["yeargrid"] = func(func(string)) Component {
		return &yeargrid.YearGrid{Year: 2026, Marks: []yeargrid.DayMark{
			{Month: 1, Day: 1, Label: "New Year", Kind: yeargrid.KindHoliday},
			{Month: 12, Day: 30, Label: closureReason, Kind: yeargrid.KindClosure},
		}}
	}
}
