package browser_test

import (
	"testing"

	"webtyp.com/apptest"
	"webtyp.com/components/yeargrid"
)

func TestYearGrid(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-YEARGRID-01", Says: "the reason of a day shows whole inside the calendar while the mouse is over it, whatever its length and place, and goes when the mouse leaves",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "yeargrid")
			if page.CallPageFunction("nativeTip", yeargrid.ButtonDay(12, 30)) == "true" {
				t.Fatal("the day uses the browser's own tooltip: a long reason leaves the screen")
			}
			tip := page.Find(yeargrid.NameYearGrid.Class(yeargrid.PartTip))
			tip.ExpectGone()
			for _, day := range []struct {
				button, reason string
			}{
				{yeargrid.ButtonDay(12, 30), "opens again on the first working day of January"},
				{yeargrid.ButtonDay(1, 1), "New Year"},
				{yeargrid.ButtonDay(1, 31), "31 "},
				{yeargrid.ButtonDay(12, 1), "01 "},
			} {
				page.CallPageFunction("pointOver", day.button)
				tip.WithText(day.reason).ExpectVisible()
				if crossed := page.CallPageFunction("tipOutside", ""); crossed != "" {
					t.Fatalf("the reason of %s leaves the calendar, whose card cuts it: %s", day.button, crossed)
				}
				page.CallPageFunction("pointAway", day.button)
				tip.ExpectGone()
			}
		},
	})
}
