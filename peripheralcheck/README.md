# PeripheralCheck

The screen that tests the devices used during a visit, read from where the machine stands (about 3 m away): today the
camera and the joystick (a foot switch, the endoscope's capture button). Each device has its own card: whether it is
there («Ready», «Live · 1920 × 1080», «Not detected», «Not found»), what its count means, and the count itself in
display-size figures that light up right after they grow. A card whose device is not there recedes and shows «—», so
testing only one device works the same.

The camera is the same [PhotoCapture](../photocapture/README.md) the attachments of a record use, and the captures go
to the same [ThumbStrip](../thumbstrip/thumbstrip.go), newest first; the last one (or the tile tapped) shows large under
the cards. **Nothing is saved**: the captures live in memory and are freed when the check leaves the screen, and
opening it again starts from zero.

## Usage

```go
check := &modaldialog.ModalDialog{ // webtyp.com/components/modaldialog
	Title:       "Peripherals",
	FillsScreen: true,
	Content:     &frontend.PeripheralCheck{}, // webtyp.com/components/peripheralcheck/frontend
}
check.Open()
```

A new device (the keyboard, the printer) is one more card: a `deviceCard` in
[frontend/peripheralcheck.go](frontend/peripheralcheck.go) fed by that device's own events.

## Parts

| Part | What |
|---|---|
| `note` | «Test: nothing is saved, it is cleared on close», across the top |
| `camera` | the live picture and the strip of captures |
| `devices` | the cards, one per device |
| `device` | one card, named by `aria-label`; `data-receded` while its device is not there |
| `name` · `state` · `detail` | the device, whether it is there, what the count is (or how to make the device show) |
| `count` | the count, display size, `aria-live`; `data-recently-changed` for a moment after it grows |
| `last` | the last capture, large, under the cards (at most half the screen tall) |

Three places, as PhotoCapture: the root holds the name, the parts and `Identity`; `frontend/` the component (browser
only); `buildassets/` the stylesheet (`RenderCSS`).
