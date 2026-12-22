//go:build !wasm

package browser

import "webtyp.com/css"

// Styles is the root the test site declares to sitec; the page needs no look of its own.
type Styles struct{}

func (s *Styles) RenderCSS() *css.Stylesheet { return css.NewStylesheet() }
