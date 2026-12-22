package modaldialog

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// NameModalDialog is the widget name for modal dialog.
const NameModalDialog = widget.Name("modaldialog")

const (
	PartPanel = widget.Part("panel")
	// PartPanelFull is the panel of a dialog that FillsScreen: most of the screen instead of its content's size.
	PartPanelFull = widget.Part("panel-full")
	PartHeader    = widget.Part("header")
	PartBody      = widget.Part("body")
	PartActions   = widget.Part("actions")
	PartClose     = widget.Part("close")
	PartTitle     = widget.Part("title")
)

var (
	clsModal          = NameModalDialog.Root()
	clsModalContent   = NameModalDialog.Class(PartPanel)
	clsModalPanelFull = NameModalDialog.Class(PartPanelFull)
	clsModalHeader    = NameModalDialog.Class(PartHeader)
	clsModalBody      = NameModalDialog.Class(PartBody)
	clsModalClose     = NameModalDialog.Class(PartClose)
	clsModalTitle     = NameModalDialog.Class(PartTitle)
)

// ModalDialog represents a modal dialog component.
type ModalDialog struct {
	Element
	Title   lang.Text // English; translated in Render.
	Content Component

	// HideClose drops the "×" from the header. Set it when the dialog's own
	// content already offers an explicit way out — a confirmation with
	// Cancel/Confirm buttons, where a third exit is one more thing to read and
	// says nothing Cancel does not. Clicking outside the panel still closes.
	HideClose bool

	// FillsScreen makes the dialog take most of the screen, for what is read from a distance or needs room (a
	// peripheral check beside a machine); without it the dialog is the size of its content.
	FillsScreen bool

	visible *SignalBool
	dialog  *Element // the <dialog> the last Render drew: Open shows it in the browser's top layer
	closing int      // our own Close calls whose close event from the browser has not arrived yet
}

func (m *ModalDialog) WidgetName() widget.Name { return NameModalDialog }
func (m *ModalDialog) WidgetKind() widget.Kind { return widget.Dialog }

func (m *ModalDialog) Init(_ Ctx) {
	m.visible = NewBool(false)
}

func (m *ModalDialog) Render() *Element {
	header := Div().Set(clsModalHeader.AsAttr()).
		Child(H2().Set(clsModalTitle.AsAttr()).Text(lang.Translate(m.Title).String()))
	if !m.HideClose {
		header.Child(Button().
			Text("×").
			Set(clsModalClose.AsAttr()).
			OnClick(func(e Event) { m.Close() }))
	}

	panel := clsModalContent
	if m.FillsScreen {
		panel = clsModalPanelFull
	}
	modalContent := Div().Set(panel.AsAttr()).
		Child(header).
		Child(
			Div().Set(clsModalBody.AsAttr()).Child(m.Content),
		)

	// The root IS the wash, and it is also the click target: a click that
	// reaches it landed outside the panel, so it closes the dialog. The panel
	// stops the click first — its whole subtree, close button included — so
	// interacting with the dialog never closes it. There is deliberately no
	// separate click-catcher element: a positioned sibling would have to
	// paint BELOW the panel, and the DSL has no level that puts an in-flow
	// element above a positioned one. The panel instead wins by being the
	// wash's own in-flow child — a child always paints above its parent's
	// background — so the click model needs no stacking at all.
	//
	// The root is a <dialog> shown with showModal (dom.Reference.Modal): the browser's top layer, above everything the
	// page draws. Mounted inside a card, a plain fixed element was clipped by the card's scroll fade (a mask) or
	// trapped by a transformed ancestor; the top layer has no ancestor that can do either, and the page behind takes
	// no clicks or focus. Esc closes it natively: OnModalClosed keeps the state in step.
	modal := NewElement("dialog").Set(clsModal.AsAttr()).
		Attr("aria-modal", "true").
		OnClick(func(e Event) { m.Close() }).
		OnModalClosed(m.browserClosed).
		Child(modalContent)
	m.dialog = modal

	modalContent.OnClick(func(e Event) { e.StopPropagation() })
	return Show(m.visible, func() *Element { return modal })
}

// Open shows the dialog above the whole page (the browser's top layer).
func (m *ModalDialog) Open() {
	m.visible.Set(true)
	if ref, ok := m.dialogRef(); ok {
		ref.Modal(true)
	}
}

// Close hides the dialog programmatically.
func (m *ModalDialog) Close() {
	if ref, ok := m.dialogRef(); ok {
		if m.visible.Get() {
			m.closing++ // the browser answers this close with a close event, a task later: it is ours, not Esc
		}
		ref.Modal(false)
	}
	m.visible.Set(false)
}

// browserClosed runs when the browser closed the dialog. The close event that answers our own Close arrives after
// Close returned: if the dialog was opened again meanwhile, that event is not a person's Esc and must not close it.
func (m *ModalDialog) browserClosed() {
	if m.closing > 0 {
		m.closing--
		return
	}
	m.visible.Set(false)
}

// dialogRef is the live <dialog>, once Render drew it and it is on the page.
func (m *ModalDialog) dialogRef() (Reference, bool) {
	if m.dialog == nil {
		return nil, false
	}
	return m.dialog.Ref()
}
