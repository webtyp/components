// Package selectsearch drives a components/selectsearch on a page.
package selectsearch

import (
	"webtyp.com/apptest"
	ss "webtyp.com/components/selectsearch"
	"webtyp.com/lang"
)

// Driver is one selector, found by its placeholder (the text it shows while nothing is chosen), never by its order.
type Driver struct {
	ses  *apptest.Session
	root *apptest.Element
}

// Drive finds the selector whose placeholder is placeholder (the same lang.Text the screen gives it).
//
// Example: selectsearch.Drive(ses, ui.TextServicePlaceholder).Choose("Consulta médica")
func Drive(ses *apptest.Session, placeholder lang.Text) *Driver {
	return &Driver{ses: ses, root: ses.Find(ss.ClsSsBox).WithAttr(ss.AttrPlaceholder, lang.Translate(placeholder).String())}
}

// Only drives the one selector of a screen that has a single one.
func Only(ses *apptest.Session) *Driver {
	return &Driver{ses: ses, root: ses.Find(ss.ClsSsBox)}
}

func (d *Driver) option(label string) *apptest.Element { return d.root.Child(ss.ClsSsOption).WithText(label) }

// Open shows the list of options if it is not showing.
func (d *Driver) Open() *Driver {
	if !d.root.Child(ss.ClsSsDropdown).IsVisible() {
		d.root.Child(ss.ClsSsHeader).Click()
	}
	return d
}

// Choose picks the option whose text contains label, opening the list first when needed.
func (d *Driver) Choose(label string) {
	if !d.option(label).IsVisible() {
		d.root.Child(ss.ClsSsHeader).Click()
	}
	d.option(label).Click()
}

// Search writes term in the selector's search field and presses Enter: the list filters as it is typed and Enter
// hands the term to the screen, which may act on an exact match by itself (the patient step on a RUT).
func (d *Driver) Search(term string) {
	d.Open()
	d.root.Child(ss.ClsSsSearch).Search(term)
}

// ExpectOption waits until the list offers label (opening it when needed).
func (d *Driver) ExpectOption(label string) {
	d.Open()
	d.option(label).ExpectVisible()
}

// ExpectNoOption waits until the list does not offer label.
func (d *Driver) ExpectNoOption(label string) {
	d.option(label).ExpectGone()
}

// ExpectChosen waits until the closed selector shows text (the chosen option, or a part of it).
func (d *Driver) ExpectChosen(text string) {
	d.root.Child(ss.ClsSsHeader).WithText(text).ExpectVisible()
}

// Option is one option of the list, for a story that checks its own marks on it (a state, a tag).
func (d *Driver) Option(label string) *apptest.Element { return d.option(label) }
