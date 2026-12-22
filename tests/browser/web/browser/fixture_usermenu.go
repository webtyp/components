package main

import (
	"webtyp.com/components/usermenu"
	. "webtyp.com/dom"
)

func init() {
	fixtures["usermenu"] = func(log func(string)) Component {
		return &usermenu.UserMenu{Name: "Ana", Rows: []usermenu.Row{
			{Label: "General practice", Current: true, Choose: func() { log("general") }},
			{Label: "Gastroscopy room", Detail: "camera + joystick", Choose: func() { log("gastro") }},
		}}
	}
}
