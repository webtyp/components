package browser_test

import (
	"strings"
	"testing"
	"time"

	"webtyp.com/apptest"
	"webtyp.com/components/peripheralcheck"
	"webtyp.com/components/photocapture"
	"webtyp.com/widget"
)

// openWith starts a page whose machine is set up by the page calls in setup before the component is drawn.
func openWith(t *testing.T, site *apptest.RunningSite, component string, setup ...[2]string) *apptest.Session {
	t.Helper()
	page := site.NewSession().OpenHome()
	for _, call := range setup {
		page.CallPageFunction(call[0], call[1])
	}
	if err := page.CallPageFunction("mount", component); err != "" {
		t.Fatalf("mounting %s: %s", component, err)
	}
	return page
}

// toldWithin waits up to five seconds for the component to have told want (it may tell more, as a pad is read every frame).
func toldWithin(t *testing.T, page *apptest.Session, want string) {
	t.Helper()
	var all []string
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		all = append(all, told(page)...)
		for _, got := range all {
			if got == want {
				return
			}
		}
	}
	t.Fatalf("the component never told %q, it told %q", want, strings.Join(all, "|"))
}

func TestPhotoCapture(t *testing.T) {
	part := func(page *apptest.Session, p widget.Part) *apptest.Element {
		return page.Find(photocapture.NamePhotoCapture.Class(p))
	}
	noCamera := [2]string{"mockNoCamera", ""}
	noPad := [2]string{"mockGamepads", "none"}
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-PHOTOCAPTURE-01", Says: "the shutter waits for the camera: no photo is taken before it is ready",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "photocapture", noCamera, noPad)
				part(page, photocapture.PartShoot).ExpectAttr("aria-disabled", "true")
				part(page, photocapture.PartShoot).Click()
				page.CallPageFunction("takePhoto", "") // the joystick path
				for _, e := range told(page) {
					if e == "taken" {
						t.Fatal("a photo was taken without a camera")
					}
				}
			},
		},
		apptest.SiteStory{
			ID: "H-PHOTOCAPTURE-02", Says: "the ✕ in the picture's corner closes the camera; a caller that passes no Close gets no ✕",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "photocapture-close", noCamera, noPad)
				part(page, photocapture.PartStage).Child(photocapture.NamePhotoCapture.Class(photocapture.PartClose)).ExpectCount(1)
				part(page, photocapture.PartClose).Click()
				toldWithin(t, page, "closed")
				plain := openWith(t, site, "photocapture", noCamera, noPad)
				part(plain, photocapture.PartStatus).ExpectVisible()
				part(plain, photocapture.PartClose).ExpectCount(0)
			},
		},
		apptest.SiteStory{
			ID: "H-PHOTOCAPTURE-03", Says: "the status line is announced to a screen reader",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "photocapture", noCamera, noPad)
				part(page, photocapture.PartStatus).ExpectAttr("role", "status")
			},
		},
		apptest.SiteStory{
			ID: "H-PHOTOCAPTURE-04", Says: "with no joystick the glyph is grey and tapping it says how to turn one on; a second tap hides the text",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "photocapture", noCamera, noPad)
				part(page, photocapture.PartJoystick).ExpectState(widget.Receded)
				part(page, photocapture.PartHelp).ExpectCount(0)
				part(page, photocapture.PartJoystick).Click()
				part(page, photocapture.PartHelp).WithText("Using a joystick? Press one of its buttons to turn it on").ExpectVisible()
				part(page, photocapture.PartJoystick).ExpectAttr("aria-expanded", "true")
				part(page, photocapture.PartJoystick).Click()
				part(page, photocapture.PartHelp).ExpectCount(0)
			},
		},
		apptest.SiteStory{
			ID: "H-PHOTOCAPTURE-05", Says: "once a joystick button is pressed the glyph turns on and each press names its button",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "photocapture", noCamera, [2]string{"mockGamepads", "1"})
				part(page, photocapture.PartJoystick).ExpectNotState(widget.Receded)
				part(page, photocapture.PartJoystick).Click()
				part(page, photocapture.PartHelp).WithText("Joystick ready: any of its buttons takes the photo").ExpectVisible()
				toldWithin(t, page, "joy:1")
			},
		},
		apptest.SiteStory{
			ID: "H-PHOTOCAPTURE-06", Says: "the camera tells whether it works and how big its picture is",
			Run: func(site *apptest.RunningSite) {
				without := openWith(t, site, "photocapture", noCamera, noPad)
				toldWithin(t, without, "cam:false,0,0")
				with := openWith(t, site, "photocapture", [2]string{"simulateCamera", ""}, noPad)
				toldWithin(t, with, "cam:true,1280,720")
			},
		},
		apptest.SiteStory{
			ID: "H-PHOTOCAPTURE-07", Says: "the joystick is not ready at first and is once the browser shows one",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "photocapture", noCamera, noPad)
				toldWithin(t, page, "pad:false")
				page.CallPageFunction("mockGamepads", "0")
				toldWithin(t, page, "pad:true")
			},
		},
	)
}

func TestPeripheralCheck(t *testing.T) {
	card := func(page *apptest.Session, name string) *apptest.Element {
		return page.Find(peripheralcheck.NamePeripheralCheck.Class(peripheralcheck.PartDevice)).WithAttr("aria-label", name)
	}
	in := func(c *apptest.Element, p widget.Part) *apptest.Element {
		return c.Child(peripheralcheck.NamePeripheralCheck.Class(p))
	}
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-PERIPHERALCHECK-01", Says: "without a camera and before any joystick press each card says so for its own device and recedes",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "peripheralcheck", [2]string{"mockNoCamera", ""}, [2]string{"mockGamepads", "none"})
				in(card(page, "Camera"), peripheralcheck.PartState).WithText("Not found").ExpectVisible()
				in(card(page, "Camera"), peripheralcheck.PartDetail).WithText("The other devices are tested anyway").ExpectVisible()
				in(card(page, "Joystick"), peripheralcheck.PartState).WithText("Not detected").ExpectVisible()
				in(card(page, "Joystick"), peripheralcheck.PartCount).WithText("—").ExpectVisible()
				card(page, "Camera").ExpectState(widget.Receded)
				card(page, "Joystick").ExpectState(widget.Receded)
			},
		},
		apptest.SiteStory{
			ID: "H-PERIPHERALCHECK-02", Says: "each joystick press counts on the joystick card, lights up and names the button",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "peripheralcheck", [2]string{"mockGamepads", "2"})
				in(card(page, "Joystick"), peripheralcheck.PartCount).WithText("1").ExpectVisible()
				in(card(page, "Joystick"), peripheralcheck.PartState).WithText("Ready").ExpectVisible()
				in(card(page, "Joystick"), peripheralcheck.PartDetail).WithText("Last button 3").ExpectVisible()
				in(card(page, "Joystick"), peripheralcheck.PartCount).ExpectState(widget.RecentlyChanged)
				card(page, "Joystick").ExpectNotState(widget.Receded)
			},
		},
		apptest.SiteStory{
			ID: "H-PERIPHERALCHECK-03", Says: "each shot counts on the camera card, joins the strip newest first and shows large",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "peripheralcheck", [2]string{"mockGamepads", "none"}, [2]string{"simulateCamera", ""})
				in(card(page, "Camera"), peripheralcheck.PartState).WithText("Live · 1280 × 720").ExpectVisible()
				shoot := page.Find(photocapture.NamePhotoCapture.Class(photocapture.PartShoot))
				for deadline := time.Now().Add(10 * time.Second); page.CallPageFunction("videoMoving", "") != "yes"; time.Sleep(50 * time.Millisecond) {
					if time.Now().After(deadline) {
						t.Fatal("the camera's picture never moved")
					}
				}
				shoot.Click()
				in(card(page, "Camera"), peripheralcheck.PartCount).WithText("1").ExpectVisible()
				shoot.Click()
				in(card(page, "Camera"), peripheralcheck.PartCount).WithText("2").ExpectVisible()
				page.Find(peripheralcheck.NamePeripheralCheck.Class(peripheralcheck.PartLast)).ExpectVisible()
				if got := page.CallPageFunction("lastMatchesFirstThumb", ""); got != "yes" {
					t.Fatalf("the large photo is not the newest, first in the strip")
				}
			},
		},
	)
}
