package browser_test

import (
	"testing"

	"webtyp.com/apptest"
	"webtyp.com/components/inboxlist"
	"webtyp.com/components/listselect"
	"webtyp.com/components/presencelist"
	"webtyp.com/components/stepindicator"
	"webtyp.com/components/targethour"
	"webtyp.com/widget"
)

func option(page *apptest.Session) *apptest.Element { return page.FindRole("option") }

func TestPresenceList(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-PRESENCELIST-01", Says: "pressing a person tells their id",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "presencelist")
			page.Find(presencelist.NamePresenceList.Root()).ExpectVisible()
			option(page).Nth(0).Click()
			expectTold(t, page, "p1")
		},
	})
}

func TestInboxList(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-INBOXLIST-01", Says: "pressing a message tells its id and marks it selected",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "inboxlist")
			page.Find(inboxlist.NameInboxList.Root()).ExpectVisible()
			option(page).Nth(0).Click()
			expectTold(t, page, "msg1")
			option(page).WithAttr("aria-selected", "true").ExpectCount(1)
		},
	})
}

func TestStepIndicator(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-STEPINDICATOR-01", Says: "pressing the second step tells its position",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "stepindicator")
			page.Find(stepindicator.NameStepIndicator.Class(stepindicator.PartStep)).Nth(1).Click()
			expectTold(t, page, "1")
		},
	})
}

// The count in the header of a target list is bound to its rows: a list mounted once and then reloaded, like a real
// page after a filter or a calendar day switch, must show the new total (it showed the previous one once).
func TestTargets_CountFollowsAReload(t *testing.T) {
	count := func(page *apptest.Session, name string) *apptest.Element {
		return page.Find(widget.Name(name).Class(listselect.PartSelCount))
	}
	for _, name := range []string{"targetdate", "targetlist", "targethour"} {
		apptest.RunStaticSite(t, ".", apptest.SiteStory{
			ID: "H-" + name + "-01", Says: name + " shows the new total after its rows are reloaded",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, name)
				count(page, name).WithText("0 / 2").ExpectVisible()
				page.CallPageFunction("setItems", "1:,2:,3:")
				count(page, name).WithText("0 / 3").ExpectVisible()
			},
		})
	}
}

func TestTargetHour_PressingAFreeSlotTellsItsHour(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-TARGETHOUR-02", Says: "pressing a free slot tells its hour",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "targethour")
			page.Find(targethour.NameTargetHour.Class(targethour.PartFree)).WithAttr("data-free", "10:30").Click()
			expectTold(t, page, "10:30")
		},
	})
}

// Row-content contract of the three target components: a reused row shows current data and a press resolves the
// current record, never the strings the node was built with (static text froze the first render into nodes the
// reconciler reuses), and records sharing every word but the id keep their own identity end to end.
func TestTargets_RowsKeepTheirContentAndIdentity(t *testing.T) {
	for _, c := range []struct {
		name widget.Name
		key  string
	}{{"targetdate", "td-"}, {"targetlist", "tl-"}, {"targethour", "th-"}} {
		row := func(page *apptest.Session) *apptest.Element { return page.Find(c.name.Class(widget.Part("row"))) }
		label := func(page *apptest.Session) *apptest.Element { return page.Find(c.name.Class(widget.Part("label"))) }
		apptest.RunStaticSite(t, ".",
			apptest.SiteStory{
				ID: "H-" + string(c.name) + "-02", Says: string(c.name) + ": the same id with new words keeps its node, shows the new label and a press ships the new record",
				Run: func(site *apptest.RunningSite) {
					page := open(t, site, string(c.name))
					page.CallPageFunction("setItems", "1:a")
					page.CallPageFunction("markRow", c.key+"1")
					page.CallPageFunction("setItems", "1:a2")
					label(page).WithText("a2").ExpectVisible()
					if got := page.CallPageFunction("isMarked", c.key+"1"); got != "yes" {
						t.Fatalf("the row of id 1 was rebuilt instead of reused")
					}
					told(page)
					row(page).WithAttr("data-row", c.key+"1").Click()
					expectTold(t, page, "1:a2")
				},
			},
			apptest.SiteStory{
				ID: "H-" + string(c.name) + "-03", Says: string(c.name) + ": records that differ only by id keep their own identity when the list grows, and selecting one highlights one row",
				Run: func(site *apptest.RunningSite) {
					page := open(t, site, string(c.name))
					page.CallPageFunction("setItems", "x:Same,y:Other")
					page.CallPageFunction("setItems", "z:Same,x:Same,y:Other")
					rows := row(page)
					rows.ExpectCount(3)
					told(page)
					rows.Nth(0).Click()
					rows.Nth(1).Click()
					rows.Nth(2).Click()
					expectTold(t, page, "z:Same", "x:Same", "y:Other")
					page.CallPageFunction("selectID", "x")
					row(page).WithAttr("data-selected", "true").ExpectCount(1)
					row(page).WithAttr("data-row", c.key+"x").WithAttr("data-selected", "true").ExpectCount(1)
				},
			},
		)
	}
}
