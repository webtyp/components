package browser_test

import (
	"testing"

	"webtyp.com/apptest"
	"webtyp.com/components/composebar"
	"webtyp.com/components/searchbar"
	"webtyp.com/components/selectsearch"
)

// The text a component draws is English in Go and reads in the language the person picked before the screen was drawn.
func TestFixedText_Translated(t *testing.T) {
	inSpanish := func(site *apptest.RunningSite, component string) *apptest.Session {
		page := site.NewSession().OpenHome()
		page.CallPageFunction("outLang", "es")
		if err := page.CallPageFunction("mount", component); err != "" {
			t.Fatalf("mounting %s: %s", component, err)
		}
		return page
	}
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-TRANSLATED-01", Says: "the search bar's placeholder reads in Spanish",
			Run: func(site *apptest.RunningSite) {
				page := inSpanish(site, "searchbar-translated")
				page.Find(searchbar.NameSearchBar.Class(searchbar.PartInput)).ExpectAttr("placeholder", "Buscar pacientes")
			},
		},
		apptest.SiteStory{
			ID: "H-TRANSLATED-02", Says: "the compose bar's send button reads in Spanish",
			Run: func(site *apptest.RunningSite) {
				page := inSpanish(site, "composebar-translated")
				page.Find(composebar.NameComposeBar.Class(composebar.PartSend)).WithText("Enviar").ExpectVisible()
			},
		},
		apptest.SiteStory{
			ID: "H-TRANSLATED-03", Says: "the picker's placeholder reads in Spanish",
			Run: func(site *apptest.RunningSite) {
				page := inSpanish(site, "selectsearch-translated")
				page.Find(selectsearch.NameSelectSearch.Class(selectsearch.PartPlaceholder)).WithText("Buscar pacientes").ExpectVisible()
			},
		},
	)
}
