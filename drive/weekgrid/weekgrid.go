// Package weekgrid drives a components/weekgrid (the week of opening hours or shifts, drawn by dragging).
package weekgrid

import (
	"strconv"

	"webtyp.com/apptest"
	wg "webtyp.com/components/weekgrid"
)

// Driver is the week grid of the open screen.
type Driver struct{ ses *apptest.Session }

// Drive takes the week grid of the open screen.
func Drive(ses *apptest.Session) *Driver { return &Driver{ses: ses} }

func day(weekday int) string { return strconv.Itoa(weekday) }

// Draw drags a band on weekday (0 = Sunday … 6 = Saturday) from one height to another of the day's column, each a
// fraction of it (0 = the top, the earliest hour shown; 1 = the bottom).
//
// Example: weekgrid.Drive(admin).Draw(1, 0.1, 0.45) // Monday, a morning
func (d *Driver) Draw(weekday int, from, to float64) {
	d.ses.Find(wg.ClsCol).WithAttr("data-day", day(weekday)).
		DragThrough(apptest.Point{X: 0.5, Y: from}, apptest.Point{X: 0.5, Y: to})
}

// Band is the band of weekday, for a story's own check.
func (d *Driver) Band(weekday int) *apptest.Element {
	return d.ses.Find(wg.ClsBand).WithAttr("data-day", day(weekday))
}

// Open selects the band of weekday: its toolbar (move, edit, remove) shows.
func (d *Driver) Open(weekday int) { d.Band(weekday).Click() }

// Edit presses the edit button of the selected band's toolbar.
func (d *Driver) Edit() { d.ses.FindButton(wg.ButtonEdit).Click() }

// ExpectBand waits until weekday has a band.
func (d *Driver) ExpectBand(weekday int) { d.Band(weekday).ExpectVisible() }
