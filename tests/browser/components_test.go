package browser_test

import (
	"testing"

	"webtyp.com/apptest"
	"webtyp.com/components/bubblethread"
	"webtyp.com/components/cellgrid"
	"webtyp.com/components/searchbar"
	"webtyp.com/components/usermenu"
)

func TestUserMenu(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-USERMENU-01", Says: "a row says what it is and what it shows, the one in effect is marked current, and pressing a row runs its choice",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "usermenu")
			page.Find(usermenu.NameUserMenu.Class(usermenu.PartTrigger)).Click() // a person opens the menu first
			rows := page.Find(usermenu.NameUserMenu.Class(usermenu.PartRow))
			rows.ExpectCount(2)
			rows.WithAttr("aria-current", "true").ExpectCount(1)
			page.Find(usermenu.NameUserMenu.Class(usermenu.PartRowDetail)).WithText("camera + joystick").ExpectVisible()
			rows.Nth(1).Click()
			expectTold(t, page, "gastro")
		},
	})
}

func TestSearchBar(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-SEARCHBAR-01", Says: "typing and clearing never search; Enter searches with the typed term",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "searchbar")
			input := page.Find(searchbar.NameSearchBar.Class(searchbar.PartInput))
			input.Type("lucia")
			input.Type("")
			expectTold(t, page, "typing", "typing")
			input.Type("lucia")
			input.Press("Enter")
			expectTold(t, page, "typing", "search:lucia")
		},
	})
}

func TestCellGrid(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-CELLGRID-01", Says: "pressing a cell tells its row and column",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "cellgrid")
			cells := page.Find(cellgrid.NameCellGrid.Class(cellgrid.PartCell))
			cells.ExpectCount(9)
			cells.Nth(0).Click()
			expectTold(t, page, "0,0")
			cells.Nth(5).Click()
			expectTold(t, page, "1,2")
		},
	})
}

func TestBubbleThread(t *testing.T) {
	apptest.RunStaticSite(t, ".", apptest.SiteStory{
		ID: "H-BUBBLETHREAD-01", Says: "a message that arrives after the thread is on the page shows at the end of it",
		Run: func(site *apptest.RunningSite) {
			page := open(t, site, "bubblethread")
			page.Find(bubblethread.NameBubbleThread.Class(bubblethread.PartBody)).WithText("Hello").ExpectVisible()
			page.CallPageFunction("appendBubble", "m2")
			page.Find(bubblethread.NameBubbleThread.Class(bubblethread.PartBody)).WithText("Hi Alice").ExpectVisible()
		},
	})
}
