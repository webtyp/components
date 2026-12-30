package browser_test

import (
	"testing"

	"webtyp.com/apptest"
	"webtyp.com/components/anchorpopover"
	"webtyp.com/components/composebar"
	"webtyp.com/components/droppanel"
	"webtyp.com/components/segmentedcontrol"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/sitenav"
	"webtyp.com/components/stepaccordion"
	"webtyp.com/components/tapinfotip"
	"webtyp.com/widget"
)

func TestTapInfotip(t *testing.T) {
	button := func(page *apptest.Session) *apptest.Element {
		return page.Find(tapinfotip.NameTapInfotip.Class(tapinfotip.PartButton))
	}
	panel := func(page *apptest.Session) *apptest.Element {
		return page.Find(tapinfotip.NameTapInfotip.Class(tapinfotip.PartPanel))
	}
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-TAPINFOTIP-01", Says: "a tap opens the help text and a second tap closes it",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "tapinfotip")
				panel(page).ExpectNotState(widget.Open)
				button(page).Click()
				panel(page).ExpectState(widget.Open)
				button(page).ExpectAttr("aria-expanded", "true")
				button(page).Click()
				panel(page).ExpectNotState(widget.Open)
				button(page).ExpectAttr("aria-expanded", "false")
			},
		},
		apptest.SiteStory{
			ID: "H-TAPINFOTIP-02", Says: "the (i) is a button inside a form: a tap does not submit it",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "tapinfotip")
				button(page).Click()
				panel(page).ExpectState(widget.Open)
				expectTold(t, page)
			},
		},
	)
}

func TestComposeBar(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-COMPOSEBAR-01", Says: "an empty message is not sent; a typed one is sent trimmed and the field empties",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "composebar")
			input := page.Find(composebar.NameComposeBar.Class(composebar.PartInput))
			send := page.Find(composebar.NameComposeBar.Class(composebar.PartSend))
			send.Click()
			expectTold(t, page)
			input.Type("  hola ")
			send.Click()
			expectTold(t, page, "hola")
			input.ExpectValue("")
		},
	})
}

func TestSegmentedControl(t *testing.T) {
	tab := func(page *apptest.Session) *apptest.Element { return page.FindRole("tab") }
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-SEGMENTEDCONTROL-01", Says: "pressing a segment tells its value and only that tab says it is selected",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "segmentedcontrol")
			tab(page).Nth(1).Click()
			expectTold(t, page, "week")
			tab(page).Nth(1).ExpectAttr("aria-selected", "true")
			tab(page).Nth(0).ExpectAttr("aria-selected", "false")
		},
	})
	_ = segmentedcontrol.NameSegmentedControl
}

func TestStepAccordion(t *testing.T) {
	section := func(page *apptest.Session) *apptest.Element {
		return page.Find(stepaccordion.NameStepAccordion.Class(stepaccordion.PartStep))
	}
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-STEPACCORDION-01", Says: "editing a finished step reopens it and locks the steps after it",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "stepaccordion")
				page.FindButton("next-1").Click()
				page.FindButton("next-2").Click()
				section(page).Nth(0).ExpectState(widget.Locked)
				section(page).Nth(2).ExpectState(widget.Open)
				page.Find(stepaccordion.NameStepAccordion.Class(stepaccordion.PartEdit)).Nth(0).Click()
				section(page).Nth(0).ExpectState(widget.Open)
				section(page).Nth(1).ExpectState(widget.Disabled)
				section(page).Nth(2).ExpectState(widget.Disabled)
				expectTold(t, page, "reopened:one")
			},
		},
		apptest.SiteStory{
			ID: "H-STEPACCORDION-02", Says: "a locked step has nothing to tab into",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "stepaccordion")
				section(page).Nth(1).ExpectState(widget.Disabled)
				page.Find(stepaccordion.NameStepAccordion.Class(stepaccordion.PartHeader)).Nth(1).ExpectNoAttr("tabindex")
			},
		},
	)
}

func TestAnchorPopover(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-ANCHORPOPOVER-01", Says: "a press on the trigger opens the panel, a press outside closes it and the focus goes back to the trigger",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "anchorpopover")
			panel := page.Find(anchorpopover.NameAnchorPopover.Class(anchorpopover.PartPanel))
			trigger := page.FindButton("pop-trigger")
			panel.ExpectCount(0)
			trigger.Click()
			panel.ExpectVisible()
			trigger.ExpectAttr("aria-expanded", "true")
			page.Find(anchorpopover.NameAnchorPopover.Class(anchorpopover.PartBackdrop)).Click()
			panel.ExpectCount(0)
			trigger.ExpectFocused()
			page.CallPageFunction("popOpen", "")
			panel.ExpectVisible()
			page.CallPageFunction("popClose", "")
			panel.ExpectCount(0)
		},
	})
}

func TestDropPanel(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-DROPPANEL-01", Says: "a press on the control hangs the panel from it, with what arrives after opening; a second press closes it, and the row behind never hears",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "droppanel")
			panel := page.Find(droppanel.NameDropPanel.Class(droppanel.PartPanel))
			trigger := page.FindButton("drop-trigger")
			panel.ExpectGone()
			trigger.Click()
			panel.WithText("Arrived 09:40").ExpectVisible()
			panel.Click()
			panel.ExpectVisible()
			trigger.Click()
			panel.ExpectGone()
			expectTold(t, page, "")
		},
	})
}

// The behaviour of the site nav ships as JavaScript that looks the menu up by its id and the toggle by aria-controls;
// swapping that id breaks the mobile menu silently (the script's guards just stop matching).
func TestSiteNav_TheMenuKeepsTheIDItsScriptLooksUp(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-SITENAV-01", Says: "the menu keeps the id its script looks up and the toggle points at it",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "sitenav")
			page.Find(sitenav.NameSiteNav.Class(sitenav.PartMenu)).WithAttr("id", "sitenav-menu").ExpectCount(1)
			page.Find(sitenav.NameSiteNav.Class(sitenav.PartToggle)).WithAttr("aria-controls", "sitenav-menu").ExpectCount(1)
		},
	})
}

func TestSelectSearch_TwoInstancesShareAPage(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-SELECTSEARCH-01", Says: "choosing in the first picker tells only the first one",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "selectsearch")
			page.Find(selectsearch.ClsSsToggle).ExpectCount(2)
			page.Find(selectsearch.NameSelectSearch.Class(selectsearch.PartHeader)).Nth(0).Click() // the header is the label of the hidden checkbox: what a person presses
			page.FindRole("option").Nth(0).Click()
			expectTold(t, page, "1:a")
		},
	})
}

// Re-entering a screen restores the tools the person left enabled (kept by preferences in the browser's storage).
func TestAssistantPanel_RestoresTheScreenSetup(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-ASSISTANTPANEL-01", Says: "re-entering the same screen restores the tools the person left enabled",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "assistantpanel")
			if got := page.CallPageFunction("panelRestores", ""); got != "yes" {
				t.Fatalf("a new panel for the same screen answered %q, want the saved per-screen setup restored (yes)", got)
			}
		},
	})
}
