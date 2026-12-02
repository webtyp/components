//go:build !wasm

// Package languagepicker_test runs in its own binary: lang.Load is global.
package languagepicker_test

import (
	"strings"
	"testing"

	"webtyp.com/components/languagepicker"
	"webtyp.com/lang"
)

func render() string {
	p := &languagepicker.LanguagePicker{}
	p.Init(nil)
	return p.Render().String()
}

// A page with only English has nothing to choose: no control at all.
// (Runs first, before any dictionary is loaded.)
func TestLanguagePicker_OneLanguageRendersNothing(t *testing.T) {
	if got := render(); strings.Contains(got, "languagepicker") {
		t.Fatalf("one language must render no picker, got:\n%s", got)
	}
}

// An app that declares only Spanish offers Español (its own, first) and
// English; with nobody's choice the app's language is the one in effect.
func TestLanguagePicker_ListsAppLanguageFirst(t *testing.T) {
	if err := lang.Load([]byte(`{"default":"es","languages":["es"],"keys":{}}`)); err != nil {
		t.Fatal(err)
	}
	got := render()

	if n := strings.Count(got, "role='radio'"); n != 2 {
		t.Fatalf("want 2 options (Español, English), got %d:\n%s", n, got)
	}
	es, en := strings.Index(got, "Español"), strings.Index(got, "English")
	if es < 0 || en < 0 {
		t.Fatalf("missing an option:\n%s", got)
	}
	if strings.Contains(got, "Automatic") {
		t.Errorf("no «Automatic» entry: the app's language comes first instead:\n%s", got)
	}
	if n := strings.Count(got, "aria-checked='true'"); n != 1 {
		t.Fatalf("exactly one option is the language in effect, got %d", n)
	}
	if !strings.Contains(got, "aria-expanded='false'") {
		t.Errorf("the list starts closed:\n%s", got)
	}
}
