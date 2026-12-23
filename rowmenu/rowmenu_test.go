package rowmenu

import (
	"strings"
	"testing"
)

// The base the framework gives (Select, Delete) draws only what the host hands in, Delete last.
func TestRowMenu_DrawsOnlyWhatTheHostSets(t *testing.T) {
	only := (&RowMenu{Select: func() {}}).Render().String()
	if !strings.Contains(only, "Select several") || strings.Contains(only, "Delete") || strings.Contains(only, "Edit") {
		t.Fatalf("a menu with only Select must draw only Select several\ngot: %s", only)
	}

	all := (&RowMenu{Select: func() {}, Delete: func() {}}).Render().String()
	if strings.Index(all, "Select several") > strings.Index(all, "Delete") {
		t.Fatalf("order must be Select several, Delete\ngot: %s", all)
	}
	if !strings.Contains(all, "rowmenu__item-danger") {
		t.Fatalf("Delete must wear the danger part\ngot: %s", all)
	}
}

// A Choice draws one chip per option and marks the one in effect; the module's Items come before the base.
func TestRowMenu_ChoiceAndItemsComeFirst(t *testing.T) {
	m := &RowMenu{
		Choice: &Choice{Title: "Condition", Options: []ChoiceOption{{Key: "A", Label: "First"}, {Key: "B", Label: "Second"}}, Current: func() string { return "A" }, Pick: func(string) {}},
		Items:  []Item{{Label: "Custom", Pick: func() {}}},
		Delete: func() {},
	}
	html := m.Render().String()
	for _, want := range []string{"Condition", "First", "Second", "Custom", "popover", "rowmenu__trigger"} {
		if !strings.Contains(html, want) {
			t.Errorf("menu missing %q\ngot: %s", want, html)
		}
	}
	if strings.Index(html, "First") > strings.Index(html, "Custom") || strings.Index(html, "Custom") > strings.Index(html, "Delete") {
		t.Errorf("order must be Choice, module Items, base\ngot: %s", html)
	}
}
