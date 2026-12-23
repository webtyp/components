// Package rowmenu drives the ⋮ of a list row (components/rowmenu).
package rowmenu

import (
	"webtyp.com/apptest"
	rm "webtyp.com/components/rowmenu"
	"webtyp.com/widget"
)

var (
	clsTrigger = rm.NameRowMenu.Class(rm.PartTrigger)
	clsPanel   = rm.NameRowMenu.Class(rm.PartPanel)
	clsChoice  = rm.NameRowMenu.Class(rm.PartChoice)
	clsItem    = rm.NameRowMenu.Class(rm.PartItem)
	clsDanger  = rm.NameRowMenu.Class(rm.PartItemDanger)
)

// Driver is the ⋮ of one row.
type Driver struct{ row *apptest.Element }

// Drive takes the row the ⋮ belongs to (found by the story's own module: a reservation row, a patient row).
func Drive(row *apptest.Element) *Driver { return &Driver{row: row} }

// Choose opens the ⋮ and picks label: a value of its Choice (a condition), a module item or a base item («Select
// several…», «Delete»). It returns once the menu closed, so what the pick opened (a field) has the focus.
func (d *Driver) Choose(label string) {
	d.row.Child(clsTrigger).Click()
	for _, cls := range []widget.Class{clsChoice, clsItem, clsDanger} {
		el := d.row.Child(cls).WithText(label)
		if el.IsVisible() {
			el.Click()
			d.row.Child(clsPanel).ExpectGone()
			return
		}
	}
	d.row.Child(clsItem).WithText(label).Click() // not offered: fails with the menu open in the screenshot
}

// ExpectOffers opens the ⋮, waits until it offers label and closes it again.
func (d *Driver) ExpectOffers(label string) {
	d.row.Child(clsTrigger).Click()
	d.row.Child(clsPanel).WithText(label).ExpectVisible()
	d.row.Child(clsTrigger).Click()
}

// ExpectNotOffered opens the ⋮, checks label is absent and closes it again.
func (d *Driver) ExpectNotOffered(label string) {
	d.row.Child(clsTrigger).Click()
	d.row.Child(clsPanel).ExpectVisible()
	d.row.Child(clsItem).WithText(label).ExpectGone()
	d.row.Child(clsChoice).WithText(label).ExpectGone()
	d.row.Child(clsDanger).WithText(label).ExpectGone()
	d.row.Child(clsTrigger).Click()
}
