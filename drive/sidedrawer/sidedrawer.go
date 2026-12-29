// Package sidedrawer drives a components/sidedrawer (floating right-hand drawer over a full-screen stage).
package sidedrawer

import (
	"webtyp.com/apptest"
	sd "webtyp.com/components/sidedrawer"
)

var (
	clsToggle = sd.NameSideDrawer.Class(sd.PartToggle)
	clsPanel  = sd.NameSideDrawer.Class(sd.PartPanel)
	clsClose  = sd.NameSideDrawer.Class(sd.PartClose)
)

// Driver is the SideDrawer of the open screen.
type Driver struct{ ses *apptest.Session }

// Drive takes the SideDrawer of the open screen.
func Drive(ses *apptest.Session) *Driver { return &Driver{ses: ses} }

// Open opens the floating drawer via its edge toggle button.
func (d *Driver) Open() { d.ses.Find(clsToggle).Click() }

// Close closes the floating drawer via its header close button.
func (d *Driver) Close() { d.ses.Find(clsClose).Click() }

// ExpectOpen waits until the drawer panel is open.
func (d *Driver) ExpectOpen() { d.ses.Find(clsPanel).WithAttr("data-open", "true").ExpectVisible() }

// ExpectClosed waits until the drawer toggle reports collapsed state.
func (d *Driver) ExpectClosed() { d.ses.Find(clsToggle).WithAttr("aria-expanded", "false").ExpectVisible() }
