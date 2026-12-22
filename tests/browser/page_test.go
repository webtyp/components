package browser_test

import (
	"strings"
	"testing"

	"webtyp.com/apptest"
)

// open starts a page with the component mounted, as an app does.
func open(t *testing.T, site *apptest.RunningSite, component string) *apptest.Session {
	t.Helper()
	page := site.NewSession().OpenHome()
	if err := page.CallPageFunction("mount", component); err != "" {
		t.Fatalf("mounting %s: %s", component, err)
	}
	return page
}

// told is what the component told its caller since the last look, in order.
func told(page *apptest.Session) []string {
	got := page.CallPageFunction("events", "")
	if got == "" {
		return nil
	}
	return strings.Split(got, "|")
}

func expectTold(t *testing.T, page *apptest.Session, want ...string) {
	t.Helper()
	if got := told(page); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("the component told its caller %q, want %q", got, want)
	}
}
