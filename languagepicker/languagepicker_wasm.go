//go:build wasm

package languagepicker

import (
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/preferences"
)

func (p *LanguagePicker) Init(_ Ctx) {
	p.open = NewBool(false)
	p.listID = NewElement("div").GetID()
	p.offered = lang.Offered()
	p.current = fmt.Convert(lang.Current()).ToLower().String()
}

// choose keeps the person's language (preferences.Language) and reloads the page, so every text is drawn again in
// it. Choosing the app's own language (the first offered) keeps no choice: the page follows the app again.
func (p *LanguagePicker) choose(code string) {
	if code == p.current {
		p.open.Set(false)
		return
	}
	var err error
	if len(p.offered) > 0 && code == p.offered[0] {
		err = preferences.Language.Forget()
	} else {
		err = preferences.Language.Set(code)
	}
	if err != nil {
		Log(err) // the browser refuses storage: the list stays open and the page keeps its language
		return
	}
	preferences.WhenSaved(func() { Navigate("") }) // a reload before the server answers would lose the choice
}
