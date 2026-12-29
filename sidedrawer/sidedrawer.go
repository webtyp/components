// Package sidedrawer renders a stage (live website preview, floor plan, printable document) beside a collapsible
// drawer on the inline-end edge. On a wide screen the two share the width and nothing is covered; on a phone the drawer
// covers the stage. A floating button on the stage opens it.
package sidedrawer

import (
	"webtyp.com/components/countbadge"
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
	PartTop    = widget.Part("top")
	PartBody   = widget.Part("body")
	PartFooter = widget.Part("footer")
)

var (
	clsRoot   = NameSideDrawer.Root()
	clsStage  = NameSideDrawer.Class(PartStage)
	clsToggle = NameSideDrawer.Class(PartToggle)
	clsPanel  = NameSideDrawer.Class(PartPanel)
	clsHeader = NameSideDrawer.Class(PartHeader)
	clsTitle  = NameSideDrawer.Class(PartTitle)
	clsClose  = NameSideDrawer.Class(PartClose)
	clsTop    = NameSideDrawer.Class(PartTop)
	clsBody   = NameSideDrawer.Class(PartBody)
	clsFooter = NameSideDrawer.Class(PartFooter)
)

const (
	textDefaultTab lang.Text = "Edit"
	textClose      lang.Text = "Close"
	glyphClose               = "×"
)

// SideDrawer pairs a Stage with a collapsible Drawer on the inline-end edge.
//
//	&sidedrawer.SideDrawer{Stage: preview, Drawer: editor, TabLabel: textEdit, Open: openSig}
type SideDrawer struct {
	Element
	Stage    Component
	Drawer   Component
	TabLabel lang.Text
	Open     *SignalBool
	Top      Component              // optional: what stays above Drawer while it scrolls (its tabs, the name of what is open)
	Footer   Component              // optional: actions that stay at the foot of the drawer
	Badge    *countbadge.CountBadge // optional: its count also shows on the button that opens a closed drawer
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

// Hide closes the drawer so the stage takes the whole width.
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
		Child(header)
	if c.Top != nil {
		panel.Child(Div().Set(clsTop.AsAttr()).Child(c.Top))
	}
	panel.Child(body)

	if c.Footer != nil {
		panel.Child(Div().Set(clsFooter.AsAttr()).Child(c.Footer))
	}

	// The button is on screen only while the drawer is closed: an open one has its own close button.
	closed := DeriveBool(func() bool { return !open.Get() })
	toggle := Show(closed, func() *Element {
		button := Button().Set(clsToggle.AsAttr()).
			Attr("type", "button").
			Attr("aria-controls", panel.GetID()).
			BindAttrBool("aria-expanded", open).
			Child(Span().Text(label)).
			OnClick(func(Event) { c.Show() })
		if c.Badge != nil {
			// An element has one parent: this is a second bubble over the same count.
			button.Child(&countbadge.CountBadge{Count: c.Badge.Count, Visible: c.Badge.Visible, Level: c.Badge.Level})
		}
		return button
	})

	return Div().Set(clsRoot.AsAttr()).
		BindState(widget.Open, open).
		Child(stage, toggle, panel)
}
