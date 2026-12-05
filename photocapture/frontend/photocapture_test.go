package frontend_test

import (
	"testing"

	"webtyp.com/components/photocapture"
	"webtyp.com/components/photocapture/frontend"
	"webtyp.com/dom"
	"webtyp.com/dom/domtest"
	"webtyp.com/widget"
)

// sel is the CSS selector of a part of the component.
func sel(p widget.Part) string {
	return "." + photocapture.NamePhotoCapture.Class(p).String()
}

// The test page has no camera, so the camera never becomes ready: this is the state the doctor
// sees while the browser asks for permission, or when the capture card is unplugged.
func TestPhotoCapture_ShutterWaitsForTheCamera(t *testing.T) {
	domtest.Mount(t, "app")
	taken := 0
	c := &frontend.PhotoCapture{PhotoTaken: func([]byte) { taken++ }}
	if err := dom.Render("app", c); err != nil {
		t.Fatalf("Render: %v", err)
	}
	shoot, ok := domtest.Query(sel(photocapture.PartShoot))
	if !ok {
		t.Fatal("no «Take photo» button")
	}
	if got := shoot.GetAttr("aria-disabled"); got != "true" {
		t.Fatalf("«Take photo» aria-disabled = %q before the camera is ready, want \"true\"", got)
	}
	domtest.Fire(sel(photocapture.PartShoot), "click")
	c.TakePhoto() // the joystick path
	if taken != 0 {
		t.Fatalf("PhotoTaken called %d times without a camera, want 0", taken)
	}
}

func TestPhotoCapture_DoneCallsDone(t *testing.T) {
	domtest.Mount(t, "app")
	done := 0
	c := &frontend.PhotoCapture{Done: func() { done++ }}
	if err := dom.Render("app", c); err != nil {
		t.Fatalf("Render: %v", err)
	}
	domtest.Fire(sel(photocapture.PartDone), "click")
	if done != 1 {
		t.Fatalf("Done called %d times, want 1", done)
	}
}

func TestPhotoCapture_StatusIsAnnounced(t *testing.T) {
	domtest.Mount(t, "app")
	c := &frontend.PhotoCapture{}
	if err := dom.Render("app", c); err != nil {
		t.Fatalf("Render: %v", err)
	}
	status, ok := domtest.Query(sel(photocapture.PartStatus))
	if !ok {
		t.Fatal("no status line")
	}
	if got := status.GetAttr("role"); got != "status" {
		t.Fatalf("status role = %q, want \"status\"", got)
	}
}
