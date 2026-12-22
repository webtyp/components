package browser_test

import (
	"testing"
	"time"

	"webtyp.com/apptest"
	"webtyp.com/components/busybar"
	"webtyp.com/widget"
)

func wait(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

func TestBusyBar(t *testing.T) {
	bar := func(page *apptest.Session) *apptest.Element { return page.Find(busybar.NameBusyBar.Root()) }
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-BUSYBAR-01", Says: "a wait shorter than 150 ms never shows the bar",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "busybar")
				page.CallPageFunction("busyTrack", "1")
				wait(50)
				page.CallPageFunction("busyTrack", "0")
				wait(250)
				bar(page).ExpectNotState(widget.Busy)
			},
		},
		apptest.SiteStory{
			ID: "H-BUSYBAR-02", Says: "a long wait shows the bar and it leaves the moment the wait ends",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "busybar")
				page.CallPageFunction("busyTrack", "1")
				wait(300)
				bar(page).ExpectState(widget.Busy)
				page.CallPageFunction("busyTrack", "0")
				bar(page).ExpectNotState(widget.Busy)
			},
		},
		apptest.SiteStory{
			ID: "H-BUSYBAR-03", Says: "two waits keep the bar until the last one ends",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "busybar")
				page.CallPageFunction("busyTrack", "2")
				wait(300)
				page.CallPageFunction("busyTrack", "1")
				bar(page).ExpectState(widget.Busy)
				page.CallPageFunction("busyTrack", "0")
				bar(page).ExpectNotState(widget.Busy)
			},
		},
		apptest.SiteStory{
			ID: "H-BUSYBAR-04", Says: "a heavy answer shows the bar at once and it stays while a wait is open",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "busybar")
				page.CallPageFunction("busyTrack", "1h")
				bar(page).ExpectState(widget.Busy)
				page.CallPageFunction("busyTrack", "1")
				bar(page).ExpectState(widget.Busy)
			},
		},
	)
}
