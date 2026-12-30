package components

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// handlerCall marks a component the user acts on: a story drives it, so it ships a test driver in drive/<name>.
var handlerCall = regexp.MustCompile(`\.On(Click|Input|Change|KeyDown|PointerDown|Submit|Toggle)\(`)

// pendingDrivers lists the interactive components that still have no driver. It only shrinks: a component that
// gains its driver leaves this list in the same change, and a new interactive component never enters it.
var pendingDrivers = []string{
	"actionbutton", "anchorpopover", "composebar", "crudfooter", "droppanel", "floatbar", "footerbutton", "inboxlist",
	"languagepicker", "listselect", "modaldialog", "pagedots", "presencelist", "scheduleeditor", "searchbar",
	"segmentedcontrol", "statusbutton", "stepindicator", "targetdate", "targethour", "thumbstrip", "usermenu",
}

// TestInteractiveComponentsShipADriver keeps stories off component internals: a story reaches a component only
// through its driver (drive/<name>), so a change of how the component behaves is fixed once, in the driver.
func TestInteractiveComponentsShipADriver(t *testing.T) {
	pending := map[string]bool{}
	for _, name := range pendingDrivers {
		pending[name] = true
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || !interactive(t, name) {
			continue
		}
		_, statErr := os.Stat(filepath.Join("drive", name))
		hasDriver := statErr == nil
		switch {
		case hasDriver && pending[name]:
			t.Errorf("%s has its driver now: remove it from pendingDrivers", name)
		case !hasDriver && !pending[name]:
			t.Errorf("%s is interactive and has no driver: write drive/%s (see drive/doc.go)", name, name)
		}
	}
}

func interactive(t *testing.T, dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "buildassets")); err != nil {
		return false
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if handlerCall.Match(src) {
			return true
		}
	}
	return false
}
