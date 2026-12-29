package herobanner

import (
	. "webtyp.com/dom"
	. "webtyp.com/html"
	"webtyp.com/image"
	"webtyp.com/widget"
)

// NameHeroBanner is the widget name for herobanner.
const NameHeroBanner = widget.Name("herobanner")

const (
	PartMedia           = widget.Part("media")
	PartScrim           = widget.Part("scrim")
	PartContent         = widget.Part("content")
	PartTitle           = widget.Part("title")
	PartSubtitle        = widget.Part("subtitle")
	PartActions         = widget.Part("actions")
	PartActionPrimary   = widget.Part("action-primary")
	PartActionSecondary = widget.Part("action-secondary")
)

var (
	clsHero            = NameHeroBanner.Root()
	clsHeroMedia       = NameHeroBanner.Class(PartMedia)
	clsHeroScrim       = NameHeroBanner.Class(PartScrim)
	clsHeroContent     = NameHeroBanner.Class(PartContent)
	clsHeroTitle       = NameHeroBanner.Class(PartTitle)
	clsHeroSubtitle    = NameHeroBanner.Class(PartSubtitle)
	clsHeroActions     = NameHeroBanner.Class(PartActions)
	clsActionPrimary   = NameHeroBanner.Class(PartActionPrimary)
	clsActionSecondary = NameHeroBanner.Class(PartActionSecondary)
)

// PrimaryAction builds the main call-to-action link styled as a primary button.
func PrimaryAction(label, href string) *Element {
	return A(href).Set(clsActionPrimary.AsAttr()).Text(label)
}

// SecondaryAction builds a secondary call-to-action link styled as a secondary button.
func SecondaryAction(label, href string) *Element {
	return A(href).Set(clsActionSecondary.AsAttr()).Text(label)
}

// loadingFor decides the loading hint per slide. Only the first layer is
// painted when the page opens — the rest are revealed by the rotation
// keyframes seconds later — so marking every one eager makes the browser
// fetch six full-size photographs before first paint, competing with the one
// slide the visitor can actually see. The first stays eager because it IS the
// largest contentful paint; the others can arrive while the first is on
// screen.
func loadingFor(layer int) string {
	if layer == 0 {
		return "eager"
	}
	return "lazy"
}

// autoRotateLayers mirrors style.AutoRotateLayers (widget/style is !wasm-only
// and Render() must compile for wasm, so it cannot import that package) —
// keep this in sync if the widget-side constant ever changes.
const autoRotateLayers = 6

// HeroBanner displays a prominent header banner with text, background image(s), and actions.
type HeroBanner struct {
	Element
	Title    string
	Subtitle string
	Images   []string
	ImageAlt string // what the photos show, read once for the whole set; empty marks them as decoration
	Actions  []Component
}

func (h *HeroBanner) WidgetName() widget.Name { return NameHeroBanner }
func (h *HeroBanner) WidgetKind() widget.Kind { return widget.Region }

func (h *HeroBanner) Render() *Element {
	banner := Section().Set(clsHero.AsAttr())

	if len(h.Images) > 0 {
		mediaLayer := Div().Set(clsHeroMedia.AsAttr())
		for i := 0; i < autoRotateLayers; i++ {
			imgSrc := h.Images[i%len(h.Images)]
			alt := ""
			if i == 0 { // the layers repeat the photos: a screen reader hears the text once
				alt = h.ImageAlt
			}
			img := image.Responsive(imgSrc, alt).
				Attr("loading", loadingFor(i)).
				AsElement()
			mediaLayer.Child(img)
		}
		banner.Child(mediaLayer)
	}

	content := Div().Set(clsHeroContent.AsAttr())

	if h.Title != "" {
		content.Child(H1().Set(clsHeroTitle.AsAttr()).Text(h.Title))
	}

	if h.Subtitle != "" {
		content.Child(P().Set(clsHeroSubtitle.AsAttr()).Text(h.Subtitle))
	}

	if len(h.Actions) > 0 {
		actionsRow := Div().Set(clsHeroActions.AsAttr())
		for _, act := range h.Actions {
			if act != nil {
				actionsRow.Child(act)
			}
		}
		content.Child(actionsRow)
	}

	scrim := Div().Set(clsHeroScrim.AsAttr()).Child(content)
	banner.Child(scrim)
	return banner
}
