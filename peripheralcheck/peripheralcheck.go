// Package peripheralcheck is the screen that tests the devices used during a visit, read from a few metres away: today
// the camera and the joystick (a foot switch, the endoscope's button). Each device has its own card that says whether
// it is there and counts what it did in large figures; the camera shows its live picture, the captures in a strip and
// the last one large. Nothing is saved: the captures live in memory and go when the screen closes.
// The component is peripheralcheck/frontend.PeripheralCheck (browser only); its stylesheet is
// peripheralcheck/buildassets.RenderCSS (build time only). This root holds what both read: the name, the parts and
// the Identity.
package peripheralcheck

import "webtyp.com/widget"

// NamePeripheralCheck is the widget name for peripheralcheck.
const NamePeripheralCheck = widget.Name("peripheralcheck")

const (
	PartNote    = widget.Part("note")    // «Test: nothing is saved»
	PartCamera  = widget.Part("camera")  // the live picture and, under it, the captures
	PartDevices = widget.Part("devices") // the cards, one per device
	PartDevice  = widget.Part("device")  // one device's card; Receded while the device is not there
	PartName    = widget.Part("name")    // the device's name
	PartState   = widget.Part("state")   // whether it is there («Ready», «Not found»)
	PartDetail  = widget.Part("detail")  // what the count is, or what to do to make it show
	PartCount   = widget.Part("count")   // the count, in figures read from a few metres; RecentlyChanged right after it grows
	PartLast    = widget.Part("last")    // the last capture, large
)

// Identity is the widget identity both sides read: frontend.PeripheralCheck embeds it, buildassets styles it with
// widgetstyle.For(peripheralcheck.Identity{}).
type Identity struct{}

func (Identity) WidgetName() widget.Name { return NamePeripheralCheck }
func (Identity) WidgetKind() widget.Kind { return widget.Region }
