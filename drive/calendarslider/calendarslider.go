// Package calendarslider drives a components/calendarslider (the month calendar to pick a day).
package calendarslider

import (
	"webtyp.com/apptest"
	cs "webtyp.com/components/calendarslider"
)

var (
	clsDay       = cs.NameCalendarSlider.Class(cs.PartDay)
	clsDayButton = cs.NameCalendarSlider.Class(cs.PartDayButton)
	clsMonth     = cs.NameCalendarSlider.Class(cs.PartMonth)
	clsNext      = cs.NameCalendarSlider.Class(cs.PartNext)
)

// Driver is the calendar of the open screen.
type Driver struct{ ses *apptest.Session }

// Drive takes the calendar of the open screen.
func Drive(ses *apptest.Session) *Driver { return &Driver{ses: ses} }

// day finds the button of date, moving to its month first: only one month shows at a time, so near the end of a month
// the wanted day is in one that is still hidden.
func (d *Driver) day(date string) *apptest.Element {
	d.showMonth(date[:len("2006-01")])
	return d.ses.Find(clsDay).WithAttr("data-date", date).Child(clsDayButton)
}

// showMonth presses › until month («YYYY-MM») is the one on screen, as a person does.
func (d *Driver) showMonth(month string) {
	card := d.ses.Find(clsMonth).WithAttr("data-month", month)
	card.ExpectAtLeast(1) // every month is on the page, shown or not
	next := d.ses.Find(clsNext)
	for range next.Count() {
		if card.IsVisible() {
			return
		}
		for i := range next.Count() {
			if arrow := next.Nth(i); arrow.IsVisible() {
				arrow.Click()
				break
			}
		}
	}
	card.ExpectVisible()
}

// Pick picks the day date («YYYY-MM-DD»), in whichever month of the calendar it is.
func (d *Driver) Pick(date string) { d.day(date).Click() }

// ExpectPickable waits until date can be picked.
func (d *Driver) ExpectPickable(date string) { d.day(date).ExpectVisible() }

// ExpectNotPickable waits until date cannot be picked (closed, past, a holiday), with its month on screen.
func (d *Driver) ExpectNotPickable(date string) { d.day(date).ExpectGone() }
