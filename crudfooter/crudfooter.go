// Package crudfooter owns one concern: the footer of a record screen — [🗑 delete][＋ new / ↺ undo][✏ edit][✔ save] — and
// the rule of when each button shows, when it is dead and what a press does. It is a lego piece: crudview (the generic
// record screen) and any module that draws its own screen for a record (a reservation desk) assemble it, they do not
// re-declare it, so "doing X" shows the same controls in every screen of the product.
//
// The host owns what a press MEANS (its hooks); the piece owns WHEN a press is possible and what it asks for. The skin
// is one block, buildassets.Apply, painted under the host's widget name.
package crudfooter

import (
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/icons/check"
	"webtyp.com/icons/pencil"
	"webtyp.com/icons/plus"
	"webtyp.com/icons/trash"
	"webtyp.com/icons/undo"
	"webtyp.com/widget"
)

// Modes of the list the footer drives. Plain strings so a host keeps its own typed constants over them.
const (
	ModeNormal = ""       // browsing: tapping a row opens it
	ModeDelete = "delete" // rows are marked to be deleted
	ModeEdit   = "edit"   // rows are marked to be edited together
)

// Parts the footer draws, under the host's widget name.
const (
	PartFooter     = widget.Part("footer")
	PartAction     = widget.Part("action")
	PartDelete     = widget.Part("action-delete")
	PartEdit       = widget.Part("action-edit")
	PartSave       = widget.Part("action-save")
	PartNew        = widget.Part("action-new")
	PartCancel     = widget.Part("action-cancel")
	PartDeleteIcon = widget.Part("action-delete-icon")
	PartEditIcon   = widget.Part("action-edit-icon")
	PartEditDone   = widget.Part("action-edit-done") // ✔ que sustituye al lápiz mientras se está editando
	PartSaveIcon   = widget.Part("action-save-icon")
)

// Tips is the hover text of each button — what pressing it does NOW, so it follows the state. Optional: crudview
// draws none, a screen whose buttons change meaning with the step (a reservation desk) explains each one.
type Tips struct {
	Toggle, Delete, Edit, Save *SignalString
}

// CrudFooter is the footer. Fill the fields, then Render once. Signals are the host's: the footer reads them and the
// host keeps writing them.
type CrudFooter struct {
	// Host is the widget whose sheet carries the skin (buildassets.Apply); its Class names the parts.
	Host widget.Name
	// NamePrefix gives the buttons their name attribute: NamePrefix+"toggle", "delete", "edit", "save".
	NamePrefix string

	// Mode is ModeNormal, ModeDelete or ModeEdit.
	Mode *SignalString
	// Composing: an unsaved draft is open. HasRows: the list has records. HasMultiRows: at least two (a bulk action
	// needs a crowd). HasChecked: some rows are marked. HasEdits: there is something to write to the marked rows.
	Composing, HasRows, HasMultiRows, HasChecked, HasEdits *SignalBool
	// SaveOn: the open record has pending changes to save. While it holds, ✔ takes ✏'s slot — a record being saved is
	// not being bulk-edited. Nil: this screen has no explicit save.
	SaveOn *SignalBool
	// SaveOff: ✔ is drawn but dead (the record cannot be saved yet, e.g. a time was picked and no patient). Nil: never dead.
	SaveOff *SignalBool

	// Active: a record is loaded or being drafted (so entering a selection mode would discard it).
	Active func() bool
	// Loaded: the id of the loaded record, "" when none.
	Loaded func() string

	// Capabilities. A button the host cannot serve is not drawn (the toggle is: it is also the exit of a mode).
	CanCreate, CanDelete, CanBulkEdit bool
	// NoNew: the screen has no "new record" button at all (its records are born elsewhere, a reservation desk). The toggle
	// then appears only as "↺", while a mode or an open record is there to leave.
	NoNew bool

	// Tips: optional hover text per button.
	Tips *Tips

	// Hooks: what a press means.
	SetMode      func(mode string) // enter or leave a selection mode
	Toggle       func()            // "+" in normal mode: new record / undo the draft
	DeleteLoaded func(id string)   // 🗑 on a loaded record
	BulkDelete   func()            // 🗑 in delete mode
	BulkEdit     func()            // ✏ in edit mode
	Save         func()            // ✔
}

// Render builds the footer.
func (f *CrudFooter) Render() *Element {
	cls := func(p widget.Part) fmt.KeyValue { return f.Host.Class(p).AsAttr() }
	mode := func() string { return f.Mode.Get() }
	saving := func() bool { return f.SaveOn != nil && f.SaveOn.Get() }
	editing := func() bool { return mode() == ModeEdit }
	toggleOpen := func() bool { return mode() != ModeNormal || f.Active() }

	// The footer's Open state is the delete-mode tone: the skin paints 🗑 red only while it holds.
	footer := Div().Set(cls(PartFooter)).
		BindStateFunc(widget.Open, func() bool { return mode() == ModeDelete })

	// tip puts a button's hover text (and its accessible name) on it.
	tip := func(b *Element, s *SignalString) *Element {
		if s == nil {
			return b
		}
		return b.BindAttr("title", s).BindAttr("aria-label", s)
	}
	tips := f.Tips
	if tips == nil {
		tips = &Tips{}
	}
	// The toggle is built per drawing: a host that cannot create shows it only while it means "leave" (↺), so it is
	// drawn and removed with Show, and an element must not be attached twice.
	newToggle := func() *Element {
		toggle := Button().Set(cls(PartAction)).
			Attr("name", f.NamePrefix+"toggle").
			BindStateFunc(widget.Open, toggleOpen).
			// Dead in normal mode when there is nothing to create: it stays as the "↺" that leaves a mode.
			BindAttrBool("disabled", DeriveBool(func() bool { return !f.CanCreate && mode() == ModeNormal && !f.Active() })).
			Child(
				plus.Ref.Render(string(f.Host.Class(PartNew))).BindStateFunc(widget.Open, toggleOpen),
				undo.Ref.Render(string(f.Host.Class(PartCancel))).BindStateFunc(widget.Open, toggleOpen),
			)
		toggle.OnClick(func(Event) {
			if mode() != ModeNormal {
				f.SetMode(ModeNormal)
			} else {
				f.Toggle()
			}
		})

		tip(toggle, tips.Toggle)
		return toggle
	}

	if f.CanDelete {
		del := Button().Set(cls(PartDelete)).
			Attr("name", f.NamePrefix+"delete").
			// Shown while deleting (the commit) or, in normal mode, when there is a record to act on: rows exist and no
			// draft is open. Composing collapses the footer to "↺".
			BindStateFunc(widget.Open, func() bool {
				if mode() == ModeDelete {
					return true
				}
				return mode() == ModeNormal && !f.Composing.Get() && f.HasRows.Get()
			}).
			BindAttrBool("disabled", DeriveBool(func() bool {
				if mode() == ModeNormal {
					// A loaded record deletes directly (the host asks to confirm); only an unsaved draft stays dead.
					return f.Composing.Get()
				}
				return !f.HasChecked.Get()
			})).
			Child(trash.Ref.Render(string(f.Host.Class(PartDeleteIcon))))
		tip(del, tips.Delete)
		del.OnClick(func(Event) {
			switch {
			case mode() == ModeDelete:
				f.BulkDelete()
			case f.Loaded() != "":
				f.DeleteLoaded(f.Loaded())
			case !f.Active():
				f.SetMode(ModeDelete)
			}
		})
		footer.Child(del)
	}

	switch {
	case f.NoNew:
		// "+" has no meaning on this screen: the button exists only to leave a mode or close the open record.
		footer.Child(Show(DeriveBool(toggleOpen), newToggle))
	case f.CanCreate || f.CanDelete || f.CanBulkEdit:
		footer.Child(newToggle())
	}

	if f.CanBulkEdit {
		edit := Button().Set(cls(PartEdit)).
			Attr("name", f.NamePrefix+"edit").
			// Shown while editing (the apply) or, in normal mode, when a bulk edit could start: two rows or more and
			// nothing loaded (entering the mode would discard the form). Gives way to ✔ while a record has changes.
			BindStateFunc(widget.Open, func() bool {
				if saving() {
					return false
				}
				return mode() == ModeEdit || (mode() == ModeNormal && !f.Active() && f.HasMultiRows.Get())
			}).
			BindAttrBool("disabled", DeriveBool(func() bool {
				if mode() == ModeNormal {
					return f.Active()
				}
				// Marked rows AND something to write: an unpressable button needs no error message.
				return !f.HasChecked.Get() || !f.HasEdits.Get()
			})).
			// Ya se pulsó ✏ y se está en el estado de cambio: el botón pasa a ser el que confirma, con ✔.
			Child(
				pencil.Ref.Render(string(f.Host.Class(PartEditIcon))).BindStateFunc(widget.Open, editing),
				check.Ref.Render(string(f.Host.Class(PartEditDone))).BindStateFunc(widget.Open, editing),
			)
		tip(edit, tips.Edit)
		edit.OnClick(func(Event) {
			switch mode() {
			case ModeNormal:
				if !f.Active() {
					f.SetMode(ModeEdit)
				}
			case ModeEdit:
				f.BulkEdit()
			}
		})
		footer.Child(edit)
	}

	if f.SaveOn != nil {
		saveDead := func() bool { return f.SaveOff != nil && f.SaveOff.Get() }
		save := Button().Set(cls(PartSave)).
			Attr("name", f.NamePrefix+"save").
			BindStateFunc(widget.Open, saving).
			BindStateFunc(widget.Disabled, saveDead).
			BindAttrBool("disabled", DeriveBool(saveDead)).
			Child(check.Ref.Render(string(f.Host.Class(PartSaveIcon))))
		tip(save, tips.Save)
		save.OnClick(func(Event) { f.Save() })
		footer.Child(save)
	}
	return footer
}
