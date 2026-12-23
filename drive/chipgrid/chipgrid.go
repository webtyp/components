// Package chipgrid drives a components/chipgrid (a grid of chips to pick from: specialties, areas).
package chipgrid

import (
	"webtyp.com/apptest"
	cg "webtyp.com/components/chipgrid"
)

var clsChip = cg.NameChipGrid.Class(cg.PartChip)

// Driver is the chip grid of the open screen.
type Driver struct{ ses *apptest.Session }

// Drive takes the chip grid of the open screen.
func Drive(ses *apptest.Session) *Driver { return &Driver{ses: ses} }

// Choose presses the chip whose text contains label.
func (d *Driver) Choose(label string) { d.ses.Find(clsChip).WithText(label).Click() }

// ExpectChip waits until a chip contains label.
func (d *Driver) ExpectChip(label string) { d.ses.Find(clsChip).WithText(label).ExpectVisible() }
