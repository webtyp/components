package browser_test

import (
	"testing"

	"webtyp.com/apptest"
	"webtyp.com/components/listselect"
	"webtyp.com/widget"
)

func TestListSelectHeader(t *testing.T) {
	const name = widget.Name("uitest")
	count := func(page *apptest.Session) *apptest.Element { return page.Find(name.Class(listselect.PartSelCount)) }
	box := func(page *apptest.Session) *apptest.Element { return page.Find(name.Class(listselect.PartSelAll)) }
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-LISTSELECT-01", Says: "the header selects all and clears, and its count follows",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "listselect")
				count(page).WithText("0 / 3").ExpectVisible()
				box(page).Click()
				count(page).WithText("3 / 3").ExpectVisible()
				box(page).Click()
				count(page).WithText("0 / 3").ExpectVisible()
			},
		},
		apptest.SiteStory{
			ID: "H-LISTSELECT-02", Says: "entering selection mode alone does not tone the box; marking a row does",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "listselect")
				page.CallPageFunction("modeOn", "")
				box(page).ExpectNoAttr("data-invalid")
				box(page).ExpectNoAttr("data-selected")
				page.CallPageFunction("modeToggle", "a")
				box(page).ExpectAttr("data-selected", "true")
			},
		},
		apptest.SiteStory{
			ID: "H-LISTSELECT-03", Says: "marked for delete the box is red (invalid), never selected; disarmed it turns selected",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "listselect")
				page.CallPageFunction("modeDanger", "1")
				page.CallPageFunction("modeOn", "")
				page.CallPageFunction("modeToggle", "a")
				box(page).ExpectAttr("data-invalid", "true")
				box(page).ExpectNoAttr("data-selected")
				page.CallPageFunction("modeDanger", "0")
				box(page).ExpectNoAttr("data-invalid")
				box(page).ExpectAttr("data-selected", "true")
			},
		},
	)
}
