// Package sidedrawer renders a full-screen stage (live website preview, floor plan, printable document)
// beside a collapsible floating drawer on the inline-end edge, toggled by a floating tab.
package sidedrawer

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// NameSideDrawer is the widget identity.
const NameSideDrawer = widget.Name("sidedrawer")

const (
	PartStage  = widget.Part("stage")
	PartToggle = widget.Part("toggle")
	PartPanel  = widget.Part("panel")
	PartHeader = widget.Part("header")
	PartTitle  = widget.Part("title")
	PartClose  = widget.Part("close")
	PartBody   = widget.Part("body")
)

var (
	clsRoot   = NameSideDrawer.Root()
	clsStage  = NameSideDrawer.Class(PartStage)
	clsToggle = NameSideDrawer.Class(PartToggle)
	clsPanel  = NameSideDrawer.Class(PartPanel)
	clsHeader = NameSideDrawer.Class(PartHeader)
	clsTitle  = NameSideDrawer.Class(PartTitle)
	clsClose  = NameSideDrawer.Class(PartClose)
	clsBody   = NameSideDrawer.Class(PartBody)
)

const (
	textDefaultTab lang.Text = "Edit"
	textClose      lang.Text = "Close"
	glyphClose               = "×"
)

// SideDrawer pairs a full-screen Stage with a floating collapsible Drawer on the inline-end edge.
//
//	&sidedrawer.SideDrawer{Stage: preview, Drawer: editor, TabLabel: textEdit, Open: openSig}
type SideDrawer struct {
	Element
	Stage    Component
	Drawer   Component
	TabLabel lang.Text
	Open     *SignalBool
}

func (c *SideDrawer) WidgetName() widget.Name { return NameSideDrawer }
func (c *SideDrawer) WidgetKind() widget.Kind { return widget.Disclosure }

func (c *SideDrawer) Init(_ Ctx) {
	c.ensureOpen()
}

func (c *SideDrawer) ensureOpen() *SignalBool {
	if c.Open == nil {
		c.Open = NewBool(false)
	}
	return c.Open
}

// Show opens the floating drawer.
func (c *SideDrawer) Show() { c.ensureOpen().Set(true) }

// Hide closes the floating drawer so the full stage is unobstructed.
func (c *SideDrawer) Hide() { c.ensureOpen().Set(false) }

// Toggle switches the floating drawer between open and closed.
func (c *SideDrawer) Toggle() { c.ensureOpen().Toggle() }

func (c *SideDrawer) Render() *Element {
	open := c.ensureOpen()
	tabKey := c.TabLabel
	if tabKey == "" {
		tabKey = textDefaultTab
	}
	label := lang.Translate(tabKey).String()
	closeLabel := lang.Translate(textClose).String()

	stage := Div().Set(clsStage.AsAttr())
	if c.Stage != nil {
		stage.Child(c.Stage)
	}

	closeBtn := Button().Set(clsClose.AsAttr()).
		Attr("type", "button").
		Attr("aria-label", closeLabel).
		Text(glyphClose).
		OnClick(func(Event) { c.Hide() })

	header := Div().Set(clsHeader.AsAttr()).
		Child(Span().Set(clsTitle.AsAttr()).Text(label), closeBtn)

	body := Div().Set(clsBody.AsAttr())
	if c.Drawer != nil {
		body.Child(c.Drawer)
	}

	panel := Aside().Set(clsPanel.AsAttr()).
		BindState(widget.Open, open).
		Attr("aria-label", label).
		Child(header, body)

	toggle := Button().Set(clsToggle.AsAttr()).
		Attr("type", "button").
		Attr("aria-controls", panel.GetID()).
		BindAttrBool("aria-expanded", open).
		Text(label).
		OnClick(func(Event) { c.Toggle() })

	return Div().Set(clsRoot.AsAttr()).
		BindState(widget.Open, open).
		Child(stage, toggle, panel)
}
