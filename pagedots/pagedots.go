package pagedots

import (
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/widget"
)

const NamePageDots = widget.Name("pagedots")

const PartDot = widget.Part("dot")

var (
	clsRoot = NamePageDots.Root()
	clsDot  = NamePageDots.Class(PartDot)
)

// PageDots renders compact position dots for a paged horizontal strip when it
// holds two or more pages (UI_CONSISTENCY D26). With 0 or 1 page it renders
// nothing so single-page strips stay clean.
//
// Example:
//
//	&pagedots.PageDots{Pages: []string{"Floor 1", "Floor 2"}, Active: 0, OnSelect: jumpToFloor}
type PageDots struct {
	Element
	Pages    []string
	Active   int
	OnSelect func(index int)
}

func (p *PageDots) WidgetName() widget.Name { return NamePageDots }
func (p *PageDots) WidgetKind() widget.Kind { return widget.Tabs }

func (p *PageDots) Render() *Element {
	if len(p.Pages) <= 1 {
		return nil
	}
	root := Nav().Set(clsRoot.AsAttr()).Attr("aria-label", "Pages")
	for i, label := range p.Pages {
		idx := i
		name := label
		if name == "" {
			name = fmt.Sprintf("Page %d", idx+1)
		}
		btn := Button().
			Set(clsDot.AsAttr()).
			Attr("type", "button").
			Attr("aria-label", name)
		if idx == p.Active {
			btn.SetState(widget.Selected).Attr("aria-current", "true")
		}
		if p.OnSelect != nil {
			btn.OnClick(func(Event) { p.OnSelect(idx) })
		}
		root.Child(btn)
	}
	return root
}
