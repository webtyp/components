// Package calendarslider drives a components/calendarslider (the month calendar to pick a day).
package calendarslider

import (
	"webtyp.com/apptest"
	cs "webtyp.com/components/calendarslider"
)

var (
	clsDay       = cs.NameCalendarSlider.Class(cs.PartDay)
	clsDayButton = cs.NameCalendarSlider.Class(cs.PartDayButton)
)

// Driver is the calendar of the open screen.
type Driver struct{ ses *apptest.Session }

// Drive takes the calendar of the open screen.
func Drive(ses *apptest.Session) *Driver { return &Driver{ses: ses} }

func (d *Driver) day(date string) *apptest.Element {
	return d.ses.Find(clsDay).WithAttr("data-date", date).Child(clsDayButton)
}

// Pick picks the day date («YYYY-MM-DD»).
func (d *Driver) Pick(date string) { d.day(date).Click() }

// ExpectPickable waits until date can be picked.
func (d *Driver) ExpectPickable(date string) { d.day(date).ExpectVisible() }

// ExpectNotPickable waits until date cannot be picked (closed, past, a holiday).
func (d *Driver) ExpectNotPickable(date string) { d.day(date).ExpectGone() }
