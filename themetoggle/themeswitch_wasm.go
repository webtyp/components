//go:build wasm

package themetoggle

import (
	. "webtyp.com/dom"
	domfrontend "webtyp.com/dom/frontend"
	"webtyp.com/preferences"
)

// theme is the theme the person chose; it follows them to any device they sign in on.
var theme = preferences.OfThePerson("theme")

func (t *ThemeToggle) Init(_ Ctx) {
	t.supported = domfrontend.SupportsLightDark() // before the first Render — see the field's doc comment
	if s, ok := theme.Get(); ok && valid(TsTheme(s)) {
		t.theme = NewString(s)           // value ready before first paint → correct icon, no flash
		SetDocumentAttr("data-theme", s) // the user's own choice, applied
		return
	}
	// No choice yet: mark the scheme in effect and leave <html> alone, so the
	// app's declared default (css.DefaultLight) or the OS keeps deciding.
	// Marking "system" here would lie on an app pinned to light over a dark OS.
	effective := TsThemeLight
	if domfrontend.DarkSchemeActive() {
		effective = TsThemeDark
	}
	t.theme = NewString(string(effective))
}

func (t *ThemeToggle) selectTheme(next TsTheme) {
	SetDocumentAttr("data-theme", string(next)) // applies the theme
	if err := theme.Set(string(next)); err != nil {
		Log(err) // the theme still applies on this page; it is not kept
	}
	t.theme.Set(string(next)) // patches aria-checked + current state surgically
}
