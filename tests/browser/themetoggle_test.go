package browser_test

import (
	"testing"

	"webtyp.com/apptest"
)

// The options of the toggle, in order: system, light, dark.
const (
	themeSystem = iota
	themeLight
	themeDark
)

func TestThemeToggle(t *testing.T) {
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-THEMETOGGLE-01", Says: "without a saved choice the toggle marks the scheme in effect and leaves the document alone",
			Run: func(site *apptest.RunningSite) {
				for scheme, option := range map[string]int{"light": themeLight, "dark": themeDark} {
					page := openWith(t, site, "themetoggle", [2]string{"themeReset", ""}, [2]string{"themeForce", scheme})
					page.FindRole("radio").Nth(option).ExpectAttr("aria-checked", "true")
					if got := page.CallPageFunction("docAttr", "data-theme"); got != "" {
						t.Fatalf("scheme %s: the toggle wrote data-theme=%q without a saved choice", scheme, got)
					}
				}
			},
		},
		apptest.SiteStory{
			ID: "H-THEMETOGGLE-02", Says: "the theme the person chose before is applied and marked",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "themetoggle", [2]string{"themeReset", ""}, [2]string{"themeSave", "light"})
				page.FindRole("radio").Nth(themeLight).ExpectAttr("aria-checked", "true")
				if got := page.CallPageFunction("docAttr", "data-theme"); got != "light" {
					t.Fatalf("data-theme = %q, want light", got)
				}
			},
		},
		apptest.SiteStory{
			ID: "H-THEMETOGGLE-03", Says: "the toggle is a group of three options",
			Run: func(site *apptest.RunningSite) {
				page := openWith(t, site, "themetoggle", [2]string{"themeReset", ""})
				page.FindRole("radiogroup").ExpectCount(1)
				page.FindRole("radio").ExpectCount(3)
				page.FindRole("radio").Nth(themeDark).Click()
				page.FindRole("radio").Nth(themeDark).ExpectAttr("aria-checked", "true")
				if got := page.CallPageFunction("docAttr", "data-theme"); got != "dark" {
					t.Fatalf("after choosing dark data-theme = %q", got)
				}
			},
		},
	)
}
