package browser_test

import (
	"testing"

	"webtyp.com/apptest"
	"webtyp.com/components/mediaviewer"
	"webtyp.com/widget"
)

func TestMediaViewer(t *testing.T) {
	part := func(page *apptest.Session, p widget.Part) *apptest.Element {
		return page.Find(mediaviewer.NameMediaViewer.Class(p))
	}
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-MEDIAVIEWER-01", Says: "«Full screen» asks the browser to fill the screen with the viewer; once it does the picture shows whole with no zoom, and back from it the zoom returns",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "mediaviewer-image")
				page.CallPageFunction("mvTrap", "")
				part(page, mediaviewer.PartFull).Click()
				if got := page.CallPageFunction("mvAsked", ""); got != "1" {
					t.Fatalf("«Full screen» asked the browser %s times, want 1", got)
				}
				page.CallPageFunction("mvFullscreen", "on")
				part(page, mediaviewer.PartWhole).ExpectCount(1)
				part(page, mediaviewer.PartZoomBtn).ExpectCount(0)
				page.CallPageFunction("mvFullscreen", "off")
				part(page, mediaviewer.PartImage).ExpectCount(1)
				part(page, mediaviewer.PartZoomBtn).ExpectAtLeast(1)
			},
		},
		apptest.SiteStory{
			ID: "H-MEDIAVIEWER-02", Says: "an HTML document's style is applied through the stylesheet API when its frame loads, so a strict CSP does not leave it unstyled",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "mediaviewer-html")
				if got := page.CallPageFunction("mvFrameLoads", ""); got != "1" {
					t.Fatalf("the frame adopted %s stylesheets when it loaded, want 1", got)
				}
			},
		},
		apptest.SiteStory{
			ID: "H-MEDIAVIEWER-03", Says: "«Print» on an HTML document prints the frame that shows it, once",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "mediaviewer-html")
				page.CallPageFunction("mvTrap", "")
				if err := page.CallPageFunction("mvPrint", ""); err != "" {
					t.Fatalf("Print: %s", err)
				}
				if got := page.CallPageFunction("mvPrinted", ""); got != "1" {
					t.Fatalf("the frame printed %s times, want 1", got)
				}
			},
		},
	)
}
