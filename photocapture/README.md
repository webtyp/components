# PhotoCapture

The live camera with its shutter: the video, at most half the screen tall, with the round shutter every camera shows centred over its bottom. Each photo reaches the caller as
JPEG bytes and the camera stays on for the next one (an endoscopy takes many in a row). The camera opens when the
component is drawn and its light turns off when the component leaves the screen, or when its ✕ is pressed if the
caller asked for one.

A joystick takes the photo too: any button of any device the browser sees as a gamepad (a foot switch, the endoscope's
own capture button). The glyph in the picture's top corner takes the selection colour while one is ready and is muted while none is; tapping
it says which, and how to turn one on (the browser shows a gamepad only after one of its buttons is pressed).

## Usage

```go
capture := &frontend.PhotoCapture{ // webtyp.com/components/photocapture/frontend
	PhotoTaken: func(photo []byte) { attachments.Add(photo) },
	Close:      func() { viewer.Close() }, // optional: draws the ✕ in the picture's top-right corner
	PhotoSize:  media.FullQualityPhoto,    // optional: every pixel the camera gives (default media.SmallerPhoto, ≤ 1920 px)
	JoystickPressed: func(button int) {},  // optional: which joystick button was pressed (a check screen shows it)
	CameraChanged:   func(live bool, width, height int) {}, // optional: the camera turned on (and its size) or cannot open
	JoystickChanged: func(connected bool) {},               // optional: a joystick is ready or went away
}
```

`TakePhoto` does nothing while the camera is not ready (permission prompt, capture card unplugged): a press then is
not an error. When the camera cannot open, a line under the picture says so and suggests dropping the photos on the
attachments field.

## Parts

| Part | What |
|---|---|
| `stage` | 4:3, at most half the screen tall, holds the video and the controls drawn over it |
| `video` | the live picture, filling the stage |
| `controls` | the band along the picture's bottom that centres the shutter |
| `shoot` | the shutter button «Take photo» (accessible name only); `aria-disabled` until the camera is ready |
| `shutter` | the shutter glyph phones show: a white ring around a disc |
| `joystick` | bare joystick glyph over the top-start corner: selection colour when ready, muted (`data-receded`) when not; a tap shows `help` |
| `glyph` | the joystick drawing |
| `help` | what the joystick glyph means, shown after the tap |
| `error` | the camera could not open or a photo failed, `role="alert"` |
| `close` | ✕ «Close camera» in the picture's top-right corner, drawn only when `Close` is set |
| `status` | what happened last, `role="status"`, for screen readers only |

Three places (BUILD_DESTINATIONS D25, D34): the root holds the name, the parts and `Identity`; `frontend/` the component
(browser only, uses `webtyp/media/frontend` for the camera and `webtyp/gamepad/frontend` for the joystick);
`buildassets/` the stylesheet (`RenderCSS`) and the shutter and joystick glyphs (`IconSvg`), package functions `sitec`
runs while building.
