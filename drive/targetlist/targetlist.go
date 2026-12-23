// Package targetlist drives a components/targetlist (the list of records of a screen: patients, rooms, services).
package targetlist

import (
	"webtyp.com/apptest"
	tl "webtyp.com/components/targetlist"
	"webtyp.com/widget"
)

var (
	clsRow   = tl.NameTargetList.Class(tl.PartRow)
	clsAlert = tl.NameTargetList.Class(tl.PartAlertDot)
)

// Driver is the record list of the open screen.
type Driver struct{ ses *apptest.Session }

// Drive takes the list of the open screen.
func Drive(ses *apptest.Session) *Driver { return &Driver{ses: ses} }

// Row is the row whose text contains label, for its ⋮ (drive/rowmenu) or a story's own check.
func (d *Driver) Row(label string) *apptest.Element { return d.ses.Find(clsRow).WithText(label) }

// Open opens the record whose row contains label (a press on the row).
func (d *Driver) Open(label string) { d.Row(label).Click() }

// ExpectRow waits until a row contains label.
func (d *Driver) ExpectRow(label string) { d.Row(label).ExpectVisible() }

// ExpectNoRow waits until no row contains label.
func (d *Driver) ExpectNoRow(label string) { d.Row(label).ExpectGone() }

// ExpectRows waits until the list shows at least n rows.
func (d *Driver) ExpectRows(n int) { d.ses.Find(clsRow).ExpectAtLeast(n) }

// ExpectAlert waits until a row carries the red alert dot (a record with something to resolve).
func (d *Driver) ExpectAlert() {
	d.ses.Find(clsAlert).WithAttr(widget.Open.Key(), widget.Open.Value()).ExpectVisible()
}
