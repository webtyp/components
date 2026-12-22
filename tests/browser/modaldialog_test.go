package browser_test

import (
	"testing"
	"time"

	"webtyp.com/apptest"
	"webtyp.com/components/modaldialog"
)

func TestModalDialog(t *testing.T) {
	root := func(page *apptest.Session) *apptest.Element { return page.Find(modaldialog.NameModalDialog.Root()) }
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-MODALDIALOG-01", Says: "a press on the wash closes the dialog; a press on the panel or on its content does not",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "modaldialog")
				root(page).ExpectCount(0)
				page.CallPageFunction("dlgOpen", "")
				root(page).ExpectVisible()
				root(page).Click()
				root(page).ExpectCount(0)
				page.CallPageFunction("dlgOpen", "")
				page.Find(modaldialog.NameModalDialog.Class(modaldialog.PartPanel)).Click()
				root(page).ExpectVisible()
				page.FindButton("dlg-ok").Click()
				root(page).ExpectVisible()
			},
		},
		apptest.SiteStory{
			ID: "H-MODALDIALOG-02", Says: "an open dialog is in the browser's top layer; Esc closes it for the component too and it opens again",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "modaldialog")
				page.CallPageFunction("dlgOpen", "")
				if got := page.CallPageFunction("dlgIsModal", ""); got != "yes" {
					t.Fatalf("an open dialog must be a <dialog> shown modally, got %q", got)
				}
				page.CallPageFunction("dlgEsc", "")
				root(page).ExpectCount(0)
				page.CallPageFunction("dlgOpen", "")
				if got := page.CallPageFunction("dlgIsModal", ""); got != "yes" {
					t.Fatalf("a dialog closed by Esc must open again modally, got %q", got)
				}
			},
		},
		apptest.SiteStory{
			ID: "H-MODALDIALOG-04", Says: "a dialog closed and opened again in the same breath stays open: the browser's late close event of the first one does not close the second",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "modaldialog")
				page.CallPageFunction("dlgOpen", "")
				page.CallPageFunction("dlgReopen", "")
				time.Sleep(500 * time.Millisecond) // the close event of the first arrives a task later
				root(page).ExpectVisible()
				if got := page.CallPageFunction("dlgIsModal", ""); got != "yes" {
					t.Fatalf("the reopened dialog is not shown modally (%q): it was closed by the late close event of the first", got)
				}
			},
		},
		apptest.SiteStory{
			ID: "H-MODALDIALOG-03", Says: "a dialog that fills the screen draws the large panel, not the content-sized one",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "modaldialog-full")
				page.CallPageFunction("dlgOpen", "")
				page.Find(modaldialog.NameModalDialog.Class(modaldialog.PartPanelFull)).ExpectCount(1)
				page.Find(modaldialog.NameModalDialog.Class(modaldialog.PartPanel)).ExpectCount(0)
			},
		},
	)
}
