package main

import (
	"webtyp.com/components/composebar"
	"webtyp.com/components/searchbar"
	"webtyp.com/components/selectsearch"
	. "webtyp.com/dom"
)

// Fixed copy a component draws is English in Go and reads in the person's language: these three carry texts the page's dictionary knows.
func init() {
	fixtures["searchbar-translated"] = func(func(string)) Component { return &searchbar.SearchBar{Placeholder: "Search patients"} }
	fixtures["composebar-translated"] = func(func(string)) Component {
		return &composebar.ComposeBar{SendLabel: "Send", OnSend: func(string) {}}
	}
	fixtures["selectsearch-translated"] = func(func(string)) Component {
		ss := &selectsearch.SelectSearch{Placeholder: "Search patients", Options: []selectsearch.SsOption{{ID: "1", Label: "Delete"}}}
		ss.Init(nil)
		return ss
	}
}
