//go:build !wasm

package languagepicker

import (
	. "webtyp.com/dom"
	"webtyp.com/lang"
)

// Init on the server: no person has chosen yet, so the page is drawn in the
// app's language (Offered puts it first); the browser's Init corrects it.
func (p *LanguagePicker) Init(_ Ctx) {
	p.open = NewBool(false)
	p.listID = NewElement("div").GetID()
	p.offered = lang.Offered()
	p.current = p.offered[0]
}

func (p *LanguagePicker) choose(string) {}
