package buildassets

import "webtyp.com/js"

// RenderJS declares that PhotoCapture opens the camera, so sitec writes it to the app's csp.json and the server
// sends Permissions-Policy camera=(self). Without it the page's policy keeps the camera closed and the browser
// refuses it ("permission denied") even after the person allows it.
func RenderJS() []*js.Script {
	return []*js.Script{{Camera: true}}
}
