package main

import (
	"webtyp.com/components/inboxlist"
	"webtyp.com/components/presencelist"
	"webtyp.com/components/stepindicator"
	. "webtyp.com/dom"
)

func init() {
	fixtures["presencelist"] = func(log func(string)) Component {
		pl := &presencelist.PresenceList{OnSelect: func(id string) { log(id) }}
		pl.SetPeople([]presencelist.Person{{ID: "p1", Label: "Alice", Online: true}, {ID: "p2", Label: "Bob"}})
		return pl
	}
	fixtures["inboxlist"] = func(log func(string)) Component {
		l := &inboxlist.InboxList{OnSelect: func(id string) { log(id) }}
		l.SetRows([]inboxlist.Row{
			{ID: "msg1", Title: "Alice", Preview: "Hi", Time: "12:00", Unread: 1},
			{ID: "msg2", Title: "Bob", Preview: "Hey", Time: "12:01"},
		})
		return l
	}
	fixtures["stepindicator"] = func(log func(string)) Component {
		c := &stepindicator.StepIndicator{
			Steps:    []stepindicator.Step{{Key: "s1", Label: "Step 1"}, {Key: "s2", Label: "Step 2"}},
			OnChange: func(i int) { log(string(rune('0' + i))) },
		}
		c.Init(nil)
		return c
	}
}
