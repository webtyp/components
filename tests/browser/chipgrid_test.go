package browser_test

import (
	"testing"

	"webtyp.com/apptest"
	"webtyp.com/components/chipgrid"
	"webtyp.com/widget"
)

func TestChipGrid(t *testing.T) {
	chip := func(page *apptest.Session) *apptest.Element {
		return page.Find(chipgrid.NameChipGrid.Class(chipgrid.PartChip))
	}
	empty := func(page *apptest.Session) *apptest.Element {
		return page.Find(chipgrid.NameChipGrid.Class(chipgrid.PartEmpty))
	}
	story := func(id, says string, run func(page *apptest.Session), component string) apptest.SiteStory {
		return apptest.SiteStory{ID: id, Says: says, Run: func(site *apptest.RunningSite) { run(open(t, site, component)) }}
	}
	apptest.RunStaticSite(t, ".",
		story("H-CHIPGRID-01", "pressing a chip picks it, tells OnPick and marks it selected", func(page *apptest.Session) {
			chip(page).Nth(2).Click()
			expectTold(t, page, "10:00")
			chip(page).Nth(2).ExpectState(widget.Selected)
			if got := page.CallPageFunction("cgSelected", ""); got != "10:00" {
				t.Fatalf("Selected = %q, want 10:00", got)
			}
		}, "chipgrid"),
		story("H-CHIPGRID-02", "a disabled chip does not pick", func(page *apptest.Session) {
			chip(page).Nth(1).ExpectAttr("disabled", "")
			if got := page.CallPageFunction("cgSelected", ""); got != "" {
				t.Fatalf("Selected = %q before any pick", got)
			}
			chip(page).Nth(1).Click()
			expectTold(t, page)
		}, "chipgrid"),
		story("H-CHIPGRID-03", "a grid without OnPick still picks", func(page *apptest.Session) {
			chip(page).Nth(0).Click()
			if got := page.CallPageFunction("cgSelected", ""); got != "09:00" {
				t.Fatalf("Selected = %q, want 09:00", got)
			}
		}, "chipgrid-nocallback"),
		story("H-CHIPGRID-04", "arrows move the focus skipping disabled chips and the tab stop follows it", func(page *apptest.Session) {
			chip(page).Nth(0).Press("ArrowRight")
			chip(page).Nth(2).ExpectFocused()
			chip(page).Nth(2).Press("ArrowDown")
			chip(page).Nth(3).ExpectFocused()
			chip(page).Nth(3).Press("ArrowUp")
			chip(page).Nth(2).Press("ArrowLeft")
			chip(page).Nth(0).ExpectFocused()
			chip(page).Nth(0).ExpectAttr("tabindex", "0")
			chip(page).Nth(2).ExpectAttr("tabindex", "-1")
		}, "chipgrid-five"),
		story("H-CHIPGRID-05", "Home and End go to the first and last enabled chip", func(page *apptest.Session) {
			chip(page).Nth(2).Press("End")
			chip(page).Nth(3).ExpectFocused()
			chip(page).Nth(3).Press("Home")
			chip(page).Nth(0).ExpectFocused()
		}, "chipgrid-five"),
		story("H-CHIPGRID-06", "an arrow at the edge and an unrelated key leave the focus where it is", func(page *apptest.Session) {
			chip(page).Nth(3).Press("ArrowRight") // only a disabled chip after d
			chip(page).Nth(3).ExpectFocused()
			chip(page).Nth(3).Press("x")
			chip(page).Nth(3).ExpectFocused()
		}, "chipgrid-five"),
		story("H-CHIPGRID-07", "Enter and Space pick the focused chip", func(page *apptest.Session) {
			chip(page).Nth(2).Press("Enter")
			expectTold(t, page, "c")
			chip(page).Nth(3).Press(" ")
			expectTold(t, page, "d")
		}, "chipgrid-five"),
		story("H-CHIPGRID-08", "an empty grid shows the default text and no chips", func(page *apptest.Session) {
			empty(page).WithText("No options available").ExpectVisible()
			chip(page).ExpectCount(0)
		}, "chipgrid-empty"),
		apptest.SiteStory{
			ID: "H-CHIPGRID-09", Says: "an empty grid shows its own text translated to the person's language",
			Run: func(site *apptest.RunningSite) {
				page := site.NewSession().OpenHome()
				page.CallPageFunction("outLang", "es") // the person's language is known before the screen is drawn
				if err := page.CallPageFunction("mount", "chipgrid-empty-custom"); err != "" {
					t.Fatalf("mounting: %s", err)
				}
				empty(page).WithText("Horario").ExpectVisible()
			},
		},
		story("H-CHIPGRID-10", "a grid draws one option per chip with its state and announces the selected one", func(page *apptest.Session) {
			page.FindRole("listbox").ExpectCount(1)
			page.FindRole("option").ExpectCount(3)
			chip(page).Nth(1).ExpectState(widget.Disabled)
			chip(page).Nth(0).ExpectNotState(widget.Disabled)
			empty(page).ExpectCount(0)
			page.CallPageFunction("cgSelect", "10:00")
			chip(page).Nth(2).ExpectAttr("aria-selected", "true")
			chip(page).Nth(2).ExpectState(widget.Selected)
			chip(page).Nth(0).ExpectAttr("aria-selected", "false")
		}, "chipgrid"),
		story("H-CHIPGRID-11", "the tab stop is on the selected chip or the first enabled one", func(page *apptest.Session) {
			chip(page).Nth(0).ExpectAttr("tabindex", "-1")
			chip(page).Nth(1).ExpectAttr("tabindex", "0")
			chip(page).Nth(2).ExpectAttr("tabindex", "-1")
			page.CallPageFunction("cgSelect", "c")
			chip(page).Nth(1).ExpectAttr("tabindex", "-1")
			chip(page).Nth(2).ExpectAttr("tabindex", "0")
		}, "chipgrid-first-disabled"),
		story("H-CHIPGRID-12", "the empty text leaves when chips arrive", func(page *apptest.Session) {
			empty(page).ExpectVisible()
			page.CallPageFunction("cgChips", "")
			empty(page).ExpectCount(0)
			chip(page).ExpectCount(3)
		}, "chipgrid-empty"),
	)
}
