package searchbar

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/svg"
	"webtyp.com/widget"
)

// NameSearchBar is the widget identity; it produces the class prefix
// "searchbar" and the part classes "searchbar__icon", "searchbar__glyph",
// "searchbar__input".
const NameSearchBar = widget.Name("searchbar")

const (
	PartIcon  = widget.Part("icon")  // subtle inline leading container holding the magnifier
	PartGlyph = widget.Part("glyph") // the magnifier glyph (IconSm, currentColor)
	PartInput = widget.Part("input") // the text field, the body of the bar
)

var (
	clsSearchBar = NameSearchBar.Root()
	clsIcon      = NameSearchBar.Class(PartIcon)
	clsGlyph     = NameSearchBar.Class(PartGlyph)
	clsInput     = NameSearchBar.Class(PartInput)
)

// IconMagnifier is the magnifier glyph; its geometry is in buildassets/svg.go.
const IconMagnifier = svg.Icon("searchbar-magnifier")

// defaultPlaceholder is what the field says when the host sets none.
const defaultPlaceholder lang.Text = "Search…"

// SearchBar is a single-control filter bar: a magnifier cap followed by a text
// field. It holds no list and knows nothing about what it filters — it reports
// the term and the host decides what that means.
//
// It satisfies widget.Filterable, which is the whole reason it is swappable: a
// host holds the seam, not this type, so a calendar or a select that also
// implements Filterable takes its place with no change to the host.
type SearchBar struct {
	Element // value embed — NEVER *dom.Element (TinyGo heap constraint)

	// Placeholder is the field's placeholder text. Empty uses defaultPlaceholder.
	// English; translated in Render.
	Placeholder lang.Text

	// Live fires OnFilterChange on every keystroke instead of waiting for Enter.
	// Set to true when the host already holds the full list in memory; false
	// (the default) keeps Enter-to-search for server-side / search-first lists.
	Live bool

	onFilter func(term string)
	onTyping func()
	input    *Element
}

// Compile-time proof that the seam is satisfied. Keep this line: if the
// upstream interface ever changes shape, this is what fails, here, instead of
// failing at a host's type assertion where it would silently evaluate false and
// leave the bar wired to nothing.
var _ widget.Filterable = (*SearchBar)(nil)
var _ widget.TypingAware = (*SearchBar)(nil)

func (s *SearchBar) WidgetName() widget.Name { return NameSearchBar }

// Form, not Combobox: the bar has no popup and no options list. Combobox would
// license Open/Selected states this control can never be in.
func (s *SearchBar) WidgetKind() widget.Kind { return widget.Form }

// OnFilterChange implements widget.Filterable: it registers the sink for every
// keystroke. The host calls it once while wiring its filter slot; passing nil
// clears the sink.
//
// The signature is fixed by widget.Filterable — do not add a parameter, do not
// return anything, do not add a companion getter.
//
// The sink fires when the person presses Enter, never per keystroke: typing and
// clearing the field do not search.
func (s *SearchBar) OnFilterChange(fn func(term string)) { s.onFilter = fn }

// OnTyping implements widget.TypingAware: fn runs on every keystroke and every
// clear, so a host can say that Enter is what searches.
func (s *SearchBar) OnFilterTyping(fn func()) { s.onTyping = fn }

// Focus moves keyboard focus to the search input if rendered.
func (s *SearchBar) Focus() {
	if s.input != nil {
		if ref, ok := s.input.Ref(); ok {
			ref.Focus()
		}
	}
}

func (s *SearchBar) Render() *Element {
	root := Div().Set(clsSearchBar.AsAttr())

	placeholder := s.Placeholder
	if placeholder == "" {
		placeholder = defaultPlaceholder
	}

	// size="1" collapses the input's intrinsic width (the UA default is 20
	// characters): the Row flexbox wraps on the flex base size, and ~240px of
	// intrinsic width made the bar wrap onto two lines inside narrow hosts. The
	// flex Grow still sizes the rendered field; size only feeds the intrinsic
	// measurement.
	//
	// type="search" carries its own clear control — the browser paints and
	// wires the ✕. The bar does not add one: a second ✕ is the thing this
	// note exists to prevent. Clearing it fires an "input" event, which only
	// announces typing: the list changes on Enter.
	input := Input("search").Set(clsInput.AsAttr()).
		Attr("placeholder", lang.Translate(placeholder).String()).
		Attr("aria-label", lang.Translate(placeholder).String()).
		Attr("autocomplete", "off").
		Attr("size", "1")
	s.input = input
	input.OnInput(func(e Event) {
		if s.Live {
			if s.onFilter != nil {
				s.onFilter(e.TargetValue())
			}
			return
		}
		if s.onTyping != nil {
			s.onTyping()
		}
	})
	input.OnKeyDown(func(e KeyEvent) {
		if e.Key() == KeyEnter && s.onFilter != nil {
			s.onFilter(e.TargetValue())
		}
	})
	// A <label> for the field: a click on the magnifier focuses the field, and
	// the glyph stays decoration (aria-hidden), not a button.
	root.Child(Label().Set(clsIcon.AsAttr()).For(input).
		Child(IconMagnifier.Render(string(clsGlyph))))
	root.Child(input)

	return root
}
