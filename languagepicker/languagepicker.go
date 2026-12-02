// Package languagepicker is the language choice of a page: a pill that shows
// the language in effect and, when tapped, unfolds the page's languages under
// it, each by its own name, the app's own first. Choosing one reloads the page
// in it (webtyp.com/lang.ChooseLanguage). With one language there is nothing
// to choose and it renders nothing.
package languagepicker

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/svg"
	"webtyp.com/widget"
)

// NameLanguagePicker is the widget name.
const NameLanguagePicker = widget.Name("languagepicker")

const (
	PartTrigger = widget.Part("trigger")
	PartGlobe   = widget.Part("globe")
	PartValue   = widget.Part("value")
	PartChevron = widget.Part("chevron")
	PartList    = widget.Part("list")
	PartOption  = widget.Part("option")
	PartLabel   = widget.Part("label")
	PartCheck   = widget.Part("check")
)

var (
	clsRoot    = NameLanguagePicker.Root()
	clsTrigger = NameLanguagePicker.Class(PartTrigger)
	clsGlobe   = NameLanguagePicker.Class(PartGlobe)
	clsValue   = NameLanguagePicker.Class(PartValue)
	clsChevron = NameLanguagePicker.Class(PartChevron)
	clsList    = NameLanguagePicker.Class(PartList)
	clsOption  = NameLanguagePicker.Class(PartOption)
	clsLabel   = NameLanguagePicker.Class(PartLabel)
	clsCheck   = NameLanguagePicker.Class(PartCheck)
)

const (
	IconGlobe   = svg.Icon("languagepicker-globe")
	IconChevron = svg.Icon("languagepicker-chevron")
	IconCheck   = svg.Icon("languagepicker-check")
)

const textLanguage lang.Text = "Language"

// LanguagePicker offers the languages of the page (lang.Offered, the app's
// own first) and switches to the one chosen. It needs no configuration: the
// page's dictionary decides what it lists.
type LanguagePicker struct {
	Element
	open *SignalBool

	offered []string // lang.Offered(), read once in Init
	current string   // the language the page is in
	listID  string
}

func (p *LanguagePicker) WidgetName() widget.Name { return NameLanguagePicker }
func (p *LanguagePicker) WidgetKind() widget.Kind { return widget.Menu }

func (p *LanguagePicker) Render() *Element {
	if len(p.offered) < 2 {
		return Span() // one language: nothing to choose
	}
	list := Div().ID(p.listID).
		Set(clsList.AsAttr()).
		Attr("role", "radiogroup").
		Attr("aria-label", lang.Translate(textLanguage).String()).
		BindState(widget.Open, p.open)
	for _, code := range p.offered {
		list.Child(p.option(code))
	}
	return Div().
		Set(clsRoot.AsAttr()).
		BindState(widget.Open, p.open).
		Child(
			Button().
				Set(clsTrigger.AsAttr()).
				Attr("type", "button").
				Attr("aria-label", lang.Translate(textLanguage).String()).
				Attr("aria-controls", p.listID).
				BindAttrFunc("aria-expanded", p.expanded).
				Child(
					IconGlobe.Render(string(clsGlobe)),
					Span().Set(clsValue.AsAttr()).Text(lang.NativeName(p.current)),
					IconChevron.Render(string(clsChevron)).BindState(widget.Open, p.open),
				).
				OnClick(func(Event) { p.open.Set(!p.open.Get()) }),
			list,
		)
}

// option is one language of the list. The one in effect wears Current and the
// check; choosing reloads the page, so it never moves while the list is open.
func (p *LanguagePicker) option(code string) *Element {
	current := code == p.current
	checked := "false"
	if current {
		checked = "true"
	}
	row := Button().
		Set(clsOption.AsAttr()).
		Attr("type", "button").
		Attr("role", "radio").
		Attr("aria-checked", checked).
		Attr("lang", code). // each name is read in its own language
		BindStateFunc(widget.Current, func() bool { return current }).
		Child(Span().Set(clsLabel.AsAttr()).Text(lang.NativeName(code)))
	if current {
		row.Child(IconCheck.Render(string(clsCheck)))
	}
	return row.OnClick(func(Event) { p.choose(code) })
}

func (p *LanguagePicker) expanded() string {
	if p.open.Get() {
		return "true"
	}
	return "false"
}
