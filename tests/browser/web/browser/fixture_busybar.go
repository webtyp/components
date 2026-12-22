package main

import (
	"webtyp.com/components/busybar"
	. "webtyp.com/dom"
	"webtyp.com/js"
)

func init() {
	fixtures["busybar"] = func(func(string)) Component {
		bar := &busybar.BusyBar{}
		// busyTrack("<open waits><h if heavy>"): the call rpc.WatchInFlight makes on the bar.
		js.Global().Set("busyTrack", js.FuncOf(func(this js.Value, args []js.Value) any {
			var n int
			heavy := false
			for _, r := range args[0].String() {
				switch {
				case r >= '0' && r <= '9':
					n = n*10 + int(r-'0')
				case r == 'h':
					heavy = true
				}
			}
			bar.Track(n, heavy)
			return nil
		}))
		return bar
	}
}
