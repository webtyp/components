package main

import (
	"webtyp.com/components/cellgrid"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
)

func init() {
	fixtures["cellgrid"] = func(log func(string)) Component {
		return &cellgrid.CellGrid{Cols: 3, Rows: 3, OnCellClick: func(r, c int) { log(fmt.Sprintf("%d,%d", r, c)) }}
	}
}
