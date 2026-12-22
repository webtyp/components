package main

import (
	"webtyp.com/components/calendarslider"
	"webtyp.com/components/scheduleeditor"
	. "webtyp.com/dom"
	"webtyp.com/js"
	"webtyp.com/time"
)

var scheduleThu, scheduleFri string

func init() {
	g := js.Global()
	// calSelected() is the day the calendar holds; calSelect("2026-08-11") picks one from outside (as a host does);
	// today() is the machine's date; hash() is location.hash (navigating the calendar must never touch it);
	// meterFill("2026-08-11") is the occupation meter's fill of a day.
	g.Set("today", js.FuncOf(func(this js.Value, args []js.Value) any { return time.MachineZone().Date(time.NowUnix()) }))
	g.Set("hash", js.FuncOf(func(this js.Value, args []js.Value) any { return g.Get("location").Get("hash").String() }))
	g.Set("meterFill", js.FuncOf(func(this js.Value, args []js.Value) any {
		el := g.Get("document").Call("querySelector", "[data-date='"+args[0].String()+"'] .calendarslider__day-use")
		return el.Get("style").Call("getPropertyValue", "--meter-fill").String()
	}))
	calendar := func(c *calendarslider.CalendarSlider) {
		g.Set("calSelected", js.FuncOf(func(this js.Value, args []js.Value) any { return c.Selected.Get() }))
		g.Set("calSelect", js.FuncOf(func(this js.Value, args []js.Value) any { c.Selected.Set(args[0].String()); return nil }))
	}
	// "calendarslider": August 2026 with a holiday and some occupied days; a day press tells "select:<day>" and "filter:<day>".
	fixtures["calendarslider"] = func(log func(string)) Component {
		c := calendarslider.New(time.MachineZone(), calendarslider.Options{
			Start:      "2026-08",
			Holidays:   []calendarslider.Holiday{{Date: "2026-08-15", Name: "Asunción"}},
			Occupation: []calendarslider.OccupationDay{{Date: "2026-08-11", Percent: 60}, {Date: "2026-08-12", Percent: 30}, {Date: "2026-08-13", Percent: 90}},
		})
		c.OnSelect = func(d string) { log("select:" + d) }
		c.OnFilterChange(func(term string) { log("filter:" + term) })
		calendar(c)
		return c
	}
	fixtures["calendarslider-empty"] = func(func(string)) Component {
		return calendarslider.New(time.MachineZone(), calendarslider.Options{Start: "2026-08", NumMonths: 3})
	}
	fixtures["calendarslider-two"] = func(func(string)) Component {
		a := calendarslider.New(time.MachineZone(), calendarslider.Options{Start: "2026-08", NumMonths: 3})
		b := calendarslider.New(time.MachineZone(), calendarslider.Options{Start: "2026-08", NumMonths: 3})
		return NewElement("div").Child(a).Child(b)
	}

	// scheduleDates("<thursday>|<friday>") says the days the schedule editor story uses (they move with the clock).
	g.Set("scheduleDates", js.FuncOf(func(this js.Value, args []js.Value) any {
		s := args[0].String()
		for i := range s {
			if s[i] == '|' {
				scheduleThu, scheduleFri = s[:i], s[i+1:]
			}
		}
		return nil
	}))
	pattern := []scheduleeditor.PatternRow{{StartMin: 540, EndMin: 1020, Days: []int{1, 2, 3, 4, 5}}}
	fixtures["scheduleeditor"] = func(log func(string)) Component {
		se := &scheduleeditor.ScheduleEditor{Zone: time.MachineZone(), Pattern: pattern,
			Exceptions: []scheduleeditor.Exception{{ID: "x1", Date: scheduleFri, Type: scheduleeditor.ExcHoliday}},
			Holidays:   []string{},
		}
		se.OnExceptionAdd = func(ex scheduleeditor.Exception) { log("add:" + ex.Date + ":" + string(ex.Type)) }
		se.OnExceptionRemove = func(id string) { log("remove:" + id) }
		se.Init(nil)
		return se
	}
	fixtures["scheduleeditor-two"] = func(func(string)) Component {
		a := &scheduleeditor.ScheduleEditor{Zone: time.MachineZone(), Pattern: pattern}
		b := &scheduleeditor.ScheduleEditor{Zone: time.MachineZone(), Pattern: pattern}
		a.Init(nil)
		b.Init(nil)
		return NewElement("div").Child(a).Child(b)
	}
}
