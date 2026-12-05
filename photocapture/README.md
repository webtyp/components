# PhotoCapture

The live camera with its shutter: the video, a «Take photo» button and «Done». Each photo reaches the caller as JPEG
bytes. The camera opens when the component is drawn and its light turns off when the component leaves the screen or
«Done» is pressed.

## Usage

```go
capture := &frontend.PhotoCapture{ // webtyp.com/components/photocapture/frontend
	PhotoTaken: func(photo []byte) { attachments.Add(photo) },
	Done:       func() { tabs.Show(viewerTab) },
}
// any other trigger calls the same method as the button:
gamepadfrontend.Watch(gamepad.Handlers{ButtonPressed: capture.TakePhoto})
```

`TakePhoto` does nothing while the camera is not ready (permission prompt, capture card unplugged): a press then is
not an error. When the camera cannot open, the status line says so and suggests dropping the photos on the
attachments field.

## Parts

| Part | What |
|---|---|
| `video` | the live picture, 4:3 |
| `bar` | the row of buttons |
| `shoot` | «Take photo», primary action, camera glyph (`webtyp/icons/camera`); `aria-disabled` until the camera is ready |
| `icon` | the camera glyph |
| `done` | «Done» |
| `status` | what happened last, `role="status"` |

Three places (BUILD_DESTINATIONS D25, D34): the root holds the name, the parts and `Identity`; `frontend/` the component
(browser only, uses `webtyp/media/frontend`: `Request`, `AttachTo`, `TakePhoto`, `Stop`); `buildassets/` the stylesheet
(`RenderCSS`) and the camera glyph (`IconSvg`), package functions `sitec` runs while building when the page reaches the root. It does not import `webtyp/gamepad`: the
screen wires the trigger.
