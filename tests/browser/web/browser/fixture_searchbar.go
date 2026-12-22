package main

import (
	"webtyp.com/components/searchbar"
	. "webtyp.com/dom"
)

func init() {
	fixtures["searchbar"] = func(log func(string)) Component {
		s := &searchbar.SearchBar{}
		s.OnFilterChange(func(term string) { log("search:" + term) })
		s.OnFilterTyping(func() { log("typing") })
		return s
	}
}
