package selectsearch

import (
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/svg"
	"webtyp.com/widget"
)

// NameSelectSearch is the widget name.
const NameSelectSearch = widget.Name("selectsearch")

// AttrPlaceholder is the attribute that names a selector by its placeholder, on its root, in every state.
const AttrPlaceholder = "data-placeholder"

// searchPlaceholder is what the OPEN panel's search field says. It is this
// library's own chrome, so it goes through lang — and it is the same key
// components/searchbar uses on purpose: two spellings of one word would make
// every consuming app register the same translation twice.
const searchPlaceholder lang.Text = "Search…"
const createAction lang.Text = "Add"

const (
	PartToggle      = widget.Part("toggle")
	PartBackdrop    = widget.Part("backdrop")
	PartDropdown    = widget.Part("dropdown")
	PartHeader      = widget.Part("header")
	PartHeaderBody  = widget.Part("header-body")
	PartClear       = widget.Part("clear")
	PartPlaceholder = widget.Part("placeholder")
	PartIcon        = widget.Part("icon")
	PartGlyph       = widget.Part("glyph")
	PartSearch      = widget.Part("search")
	PartCreate      = widget.Part("create")
	PartStatus      = widget.Part("status") // the line at the top of the open list that says what the search found
	PartOptions     = widget.Part("options")
	PartOption      = widget.Part("option")
	PartText        = widget.Part("text")
	PartLabel       = widget.Part("label")
	PartSublabel    = widget.Part("sublabel")
	PartDesc        = widget.Part("desc")
)

var (
	ClsSsBox         = NameSelectSearch.Root()
	ClsSsToggle      = NameSelectSearch.Class(PartToggle)
	ClsSsBackdrop    = NameSelectSearch.Class(PartBackdrop)
	ClsSsDropdown    = NameSelectSearch.Class(PartDropdown)
	ClsSsHeader      = NameSelectSearch.Class(PartHeader)
	ClsSsHeaderBody  = NameSelectSearch.Class(PartHeaderBody)
	ClsSsClear       = NameSelectSearch.Class(PartClear)
	ClsSsPlaceholder = NameSelectSearch.Class(PartPlaceholder)
	ClsSsIcon        = NameSelectSearch.Class(PartIcon)
	ClsSsGlyph       = NameSelectSearch.Class(PartGlyph)
	ClsSsSearch      = NameSelectSearch.Class(PartSearch)
	ClsSsCreate      = NameSelectSearch.Class(PartCreate)
	ClsSsStatus      = NameSelectSearch.Class(PartStatus)
	ClsSsOptions     = NameSelectSearch.Class(PartOptions)
	ClsSsOption      = NameSelectSearch.Class(PartOption)
	ClsSsText        = NameSelectSearch.Class(PartText)
	ClsSsLabel       = NameSelectSearch.Class(PartLabel)
	ClsSsSublabel    = NameSelectSearch.Class(PartSublabel)
	ClsSsDesc        = NameSelectSearch.Class(PartDesc)
)

// IconArrowDown is the dropdown arrow glyph; its geometry is in buildassets/svg.go.
const IconArrowDown = svg.Icon("ss-arrow-down")

// SearchMode decides whether the picker shows its search field.
//
// The field is not free: on a phone it summons the on-screen keyboard the
// instant the control opens, covering half the list the user came to read.
// That is a good trade when the list is long enough that scanning it is
// slower than typing, and a bad one when it holds five names.
type SearchMode uint8

const (
	// SearchAuto shows the field only when the list is long enough to be
	// worth filtering, or when an OnSearch source is wired — a consumer that
	// fetches results for a term has already declared the list is not
	// browsable, whatever len(Options) says at this instant.
	//
	// It is the zero value on purpose: it is the answer that is right without
	// the consumer having to think, and the one that is right for the case
	// that actually broke (a handful of patients, keyboard in the way).
	SearchAuto SearchMode = iota
	// SearchAlways keeps the field however short the list is.
	SearchAlways
	// SearchNever drops it however long the list is.
	SearchNever
)

// searchThreshold is the option count from which SearchAuto decides typing
// beats scanning. Calibrated against what the sheet can actually show: at
// Capped(ExtentMost) a phone fits roughly six rows, so a list that needs more
// than one screenful is one the user cannot take in at a glance.
const searchThreshold = 10

// SsOption represents a selectable item.
type SsOption struct {
	ID          string // unique identifier, returned in OnSelect
	Label       string // visible text
	Sublabel    string // optional second line under Label — position only, no assumed content
	Description string // optional short badge shown on the right, e.g. "Waiting"; one that does not fit is cut with «…»
	Disabled    bool   // shown dimmed and never chosen: the user sees it exists but cannot pick it
}

type SelectSearch struct {
	Element // value embed — NEVER pointer (TinyGo heap constraint)
	// English; translated in Render.
	Placeholder lang.Text                    // text shown when nothing is selected
	Options     []SsOption                   // initial static options
	Search      SearchMode                   // whether the search field appears; zero value is SearchAuto
	OnSelect    func(id, description string) // called when user picks an option (id="" when cleared)
	OnSearch    func(term string) []SsOption // called when ALL local options are filtered out
	OnCreate    func(term string)            // called when no options match term and user picks "+ Add <term>"
	MaxVisible  int                          // caps rendered option rows when > 0 (0 = show all, scrolled inside dropdown)
	StartOpen   bool                         // opens by itself the first time it has options and nothing is chosen
	Clearable   bool                         // shows a × button when an option is selected so cooperative filters can clear one slot
	SearchFirst bool                         // shows the search input directly when nothing is selected, opening the dropdown on input

	// Internal state signals
	selectedLabel *SignalString
	selectedID    *SignalString
	// The rest of the picked option, held so the collapsed header can show the
	// same three-part layout an open row does — name over id, time on the
	// right — instead of a single flattened line. Written only in selectOption,
	// alongside selectedLabel/selectedID.
	selectedSublabel *SignalString
	selectedDesc     *SignalString
	query            *SignalString
	status           *SignalString // what the last search found, shown atop the open list; "" = no line
	isOpen           *SignalBool
	rows             *SignalNodes
	searchShown      *SignalBool
	startedOpen      bool // StartOpen already fired: it opens once, never again on a later SetOptions

	activeIdx   int
	visibleOpts []SsOption
	visibleEls  []*Element
	searchEl    *Element

	onFilter func(term string) // set via OnFilterChange — satisfies widget.Filterable
}

func (c *SelectSearch) WidgetName() widget.Name { return NameSelectSearch }
func (c *SelectSearch) WidgetKind() widget.Kind { return widget.Combobox }

var _ widget.Filterable = (*SelectSearch)(nil)

// OnFilterChange implements widget.Filterable: it registers the sink called
// with the picked option's ID whenever a selection is made. This is a
// SEPARATE, additive wiring path from OnSelect — OnSelect still gets
// (id, description) for a consumer that needs both; OnFilterChange exists so
// a host that only knows the generic Filterable contract (e.g.
// webtyp/layout/crudview's Filter slot) can drop a *SelectSearch into the
// same seam a *searchbar.SearchBar fills today, with no bespoke glue.
//
// The signature is fixed by widget.Filterable — do not add a parameter, do
// not return anything, do not add a companion getter (see searchbar.go's
// OnFilterChange for the same rule stated for SearchBar).
func (c *SelectSearch) OnFilterChange(fn func(term string)) { c.onFilter = fn }

func (c *SelectSearch) Init(_ Ctx) {
	c.selectedLabel = NewString("")
	c.selectedID = NewString("")
	c.selectedSublabel = NewString("")
	c.selectedDesc = NewString("")
	c.query = NewString("")
	c.status = NewString("")
	c.isOpen = NewBool(false)
	c.activeIdx = -1
	c.rows = NewNodes(c.buildRows("")...)
	c.searchShown = NewBool(c.searchVisible())
	c.openAtStart()
}

// openAtStart opens the list the first time it has options while nothing is chosen, when StartOpen asks for it.
func (c *SelectSearch) openAtStart() {
	if !c.StartOpen || c.startedOpen || len(c.Options) == 0 || c.selectedID.Get() != "" {
		return
	}
	c.startedOpen = true
	c.isOpen.Set(true)
}

// searchVisible resolves SearchMode against the list as it stands right now.
// It is a plain function, not a derived signal: Options is an ordinary slice,
// so nothing would re-run it on a change. SetOptions pushes the result into
// searchShown instead — the two write sites are Init and SetOptions, and
// there is no third way for the option list to move.
func (c *SelectSearch) searchVisible() bool {
	switch c.Search {
	case SearchAlways:
		return true
	case SearchNever:
		return false
	default:
		return c.OnSearch != nil || len(c.Options) >= searchThreshold
	}
}

// SetOptions replaces the option list — safe to call after Init/Render,
// e.g. once options from an async source (fetch, MCP call) arrive.
// Preserves the current search query filter, if any.
func (c *SelectSearch) SetOptions(options []SsOption) {
	c.Options = options
	if !c.SearchFirst && c.query.Get() != "" {
		c.query.Set("")
	}
	rows := c.buildRows(c.query.Get())
	c.rows.Set(rows)
	// The count is what SearchAuto decides on, so a list that arrives from an
	// async source has to be able to move that decision. Without this line a
	// picker rendered empty and filled later would never grow its field.
	c.searchShown.Set(c.searchVisible())
	c.refreshChosen()
	hasContent := len(rows) > 0 || c.status.Get() != ""
	if !hasContent && c.isOpen.Get() {
		c.isOpen.Set(false)
	} else if c.SearchFirst && hasContent && c.query.Get() != "" {
		c.isOpen.Set(true)
	}
	c.openAtStart()
}

// refreshChosen rewrites the header of the chosen option with its new data: a reload that changed it (a status, a
// name) must show at once. A chosen id that is no longer among the options keeps what it showed.
func (c *SelectSearch) refreshChosen() {
	id := c.selectedID.Get()
	for _, o := range c.Options {
		if id != "" && o.ID == id {
			c.selectedLabel.Set(o.Label)
			c.selectedSublabel.Set(o.Sublabel)
			c.selectedDesc.Set(o.Description)
			return
		}
	}
}

// SetStatus writes the line at the top of the open list that says what the search found («130 pacientes», «Sin
// resultados para "ana"»); "" removes it. The host searches, so the host words the result. In SearchFirst mode a
// status with a term typed opens the list even without rows, so «no results» is seen where the results would be.
// The line goes away by itself when the term is erased, an option is picked or Clear runs: it described that search.
//
// Example: picker.SetStatus(fmt.Convert(len(found)).String() + " pacientes"); picker.SetOptions(opts)
func (c *SelectSearch) SetStatus(text string) {
	c.status.Set(text)
	if c.SearchFirst && text != "" && c.query.Get() != "" {
		c.isOpen.Set(true)
	}
}

// Open shows the list now, as if the user had pressed the control. A caller that has just narrowed the choice
// (picking an area leaves a few professionals to choose from) opens the next control for the user instead of
// asking for one more click. It does nothing while there are no options: an empty list is not worth showing.
func (c *SelectSearch) Open() {
	if len(c.Options) == 0 {
		return
	}
	c.isOpen.Set(true)
}

// Select sets the current option by ID without firing OnSelect/OnFilterChange.
// Passing "" clears the visual selection silently (useful when cooperative filters
// narrow or reset each other without re-triggering callbacks).
func (c *SelectSearch) Select(id string) {
	if id == "" {
		c.selectedLabel.Set("")
		c.selectedID.Set("")
		c.selectedSublabel.Set("")
		c.selectedDesc.Set("")
		c.isOpen.Set(false)
		return
	}
	for _, opt := range c.Options {
		if opt.ID == id {
			c.selectedLabel.Set(opt.Label)
			c.selectedID.Set(opt.ID)
			c.selectedSublabel.Set(opt.Sublabel)
			c.selectedDesc.Set(opt.Description)
			c.isOpen.Set(false)
			return
		}
	}
}

// Clear clears the current selection and notifies OnSelect("", "") and OnFilterChange("").
func (c *SelectSearch) Clear() {
	c.Select("")
	c.query.Set("")
	c.status.Set("")
	c.rows.Set(c.buildRows(""))
	if c.OnSelect != nil {
		c.OnSelect("", "")
	}
	if c.onFilter != nil {
		c.onFilter("")
	}
}

// Focus moves keyboard focus to the search input if rendered.
func (c *SelectSearch) Focus() {
	if c.searchEl != nil {
		if ref, ok := c.searchEl.Ref(); ok {
			ref.Focus()
		}
	}
}

func (c *SelectSearch) Render() *Element {
	placeholderText := c.Placeholder
	if placeholderText == "" {
		placeholderText = "Select..."
	}

	// The collapsed header shows one of two things, never both at once: the
	// placeholder while nothing is picked, or — once a choice is made — the
	// SAME name / id / trailing-datum layout an open option row uses. Both
	// subtrees are always serialized (Show toggles display), so each is gated
	// on its own condition and exactly one is visible.
	hasSelection := DeriveBool(func() bool { return c.selectedLabel.Get() != "" })
	noSelection := DeriveBool(func() bool { return c.selectedLabel.Get() == "" })
	hasSublabel := DeriveBool(func() bool { return c.selectedSublabel.Get() != "" })
	hasDesc := DeriveBool(func() bool { return c.selectedDesc.Get() != "" })

	inputPlaceholder := searchPlaceholder
	if c.SearchFirst {
		inputPlaceholder = placeholderText
	}
	searchInput := Input("search").
		Set(ClsSsSearch.AsAttr()).
		Key("search").
		Attr("placeholder", lang.Translate(inputPlaceholder).String()).
		Attr("autocomplete", "off").
		Attr("role", "combobox").
		BindAttrBool("aria-expanded", c.isOpen).
		Bind(c.query)
	c.searchEl = searchInput

	toggle := Input("checkbox").Set(ClsSsToggle.AsAttr()).
		Key("toggle").
		BindAttrBool("checked", c.isOpen).
		OnChange(func(e Event) {
			checked := e.TargetChecked()
			c.isOpen.Set(checked)
			// Focus the field only when there IS one. This is the line that
			// keeps the on-screen keyboard down on a phone: focusing a text
			// input is what summons it, and a picker showing five names has
			// nothing to type into. Guarding on searchShown rather than on
			// Ref() succeeding keeps the intent readable — a missing element
			// would be a bug, not a mode.
			if checked && c.searchShown.Get() {
				if ref, ok := searchInput.Ref(); ok {
					ref.Focus()
				}
			}
		})

	// The icon is a filled square cap around a white glyph, FIRST child —
	// searchbar's own PartIcon/PartGlyph layout (that package's Render puts
	// its cap before its input too; see its css.go for the flush-square
	// recipe PartHeader below mirrors), not a bare svg trailing the text:
	// a bare <svg> painted straight onto the header read as an unstyled
	// stray mark, disconnected from the rest of the chassis, and trailing
	// it put the cap on the wrong edge for this chassis' own convention.
	//
	// The cap sits OUTSIDE PartHeaderBody, flush to the header's edges;
	// PartHeaderBody carries the padding that keeps the text and the trailing
	// chip clear of the header's rounded clip. Every text node is its own
	// Span because BindText writes textContent and would erase siblings.
	icon := Div().Set(ClsSsIcon.AsAttr()).Child(IconArrowDown.Render(string(ClsSsGlyph)))

	// The picked-state text column: name over id — the identical PartText /
	// PartLabel / PartSublabel used inside an option row (see buildRows), so
	// the header cannot drift from the row it echoes.
	pickedText := Div().Set(ClsSsText.AsAttr()).
		Child(Span().Set(ClsSsLabel.AsAttr()).BindAttr("title", c.selectedLabel).
			BindText(c.selectedLabel)).
		Child(Show(hasSublabel, func() *Element { return Span().Set(ClsSsSublabel.AsAttr()).BindText(c.selectedSublabel) }))

	showClear := DeriveBool(func() bool { return c.Clearable && c.selectedLabel.Get() != "" })
	clearBtn := Button().Set(ClsSsClear.AsAttr()).
		Attr("type", "button").
		Attr("aria-label", "Clear").
		Text("×").
		OnClick(func(e Event) {
			e.PreventDefault()
			e.StopPropagation()
			c.Clear()
		})

	headerBody := Div().Set(ClsSsHeaderBody.AsAttr()).
		Child(Show(noSelection, func() *Element {
			return Span().Set(ClsSsPlaceholder.AsAttr()).Text(lang.Translate(placeholderText).String())
		})).
		Child(Show(hasSelection, func() *Element { return pickedText })).
		Child(Show(hasDesc, func() *Element { return Span().Set(ClsSsDesc.AsAttr()).BindText(c.selectedDesc) })).
		Child(Show(showClear, func() *Element { return clearBtn }))

	header := Label().Set(ClsSsHeader.AsAttr()).
		For(toggle).
		Child(headerBody).
		Child(icon)

	optList := Ul().Set(ClsSsOptions.AsAttr()).
		Key("options").
		Attr("role", "listbox").
		BindChildren(c.rows)

	searchInput.
		Attr("aria-controls", optList.GetID()).
		OnInput(func(e Event) {
			// query is already updated by Bind(c.query) in WASM,
			// but we need to trigger the rows update.
			term := e.TargetValue()

			if term != "" {
				allHidden := true
				for _, opt := range c.Options {
					if matchesOption(opt, term) {
						allHidden = false
						break
					}
				}
				if allHidden && c.OnSearch != nil {
					if newOpts := c.OnSearch(term); len(newOpts) > 0 {
						c.Options = append(c.Options, newOpts...)
					}
				}
			}

			c.rows.Set(c.buildRows(term))
			if term == "" {
				c.status.Set("") // the line described the search of a term that is gone
			}
			if c.SearchFirst && term == "" {
				c.isOpen.Set(false)
			}
		})
	if c.SearchFirst {
		searchInput.OnKeyDown(func(e KeyEvent) {
			if e.Key() == KeyEnter && c.activeIdx < 0 && c.onFilter != nil {
				if term := e.TargetValue(); term != "" {
					c.query.Set(term)
					c.onFilter(term)
					e.PreventDefault()
				}
			}
		})
	}

	hasStatus := DeriveBool(func() bool { return c.status.Get() != "" })
	statusLine := Show(hasStatus, func() *Element {
		return P().Set(ClsSsStatus.AsAttr()).Attr("role", "status").BindText(c.status)
	})

	var dropdown *Element
	var headerNode *Element
	if c.SearchFirst {
		dropdown = Div().Set(ClsSsDropdown.AsAttr()).Child(statusLine).Child(optList)
		searchHeader := Div().Set(ClsSsHeader.AsAttr()).
			Child(Div().Set(ClsSsIcon.AsAttr()).Child(svg.Icon("searchbar-magnifier").Render(string(ClsSsGlyph)))).
			Child(searchInput.StyleProp("flex", "1 1 0%").StyleProp("min-width", "0").StyleProp("background", "transparent").StyleProp("border", "none").StyleProp("outline", "none").StyleProp("padding-left", "0"))
		headerNode = Div().StyleProp("width", "100%").
			Child(Show(noSelection, func() *Element { return searchHeader })).
			Child(Show(hasSelection, func() *Element { return header }))
	} else {
		dropdown = Div().Set(ClsSsDropdown.AsAttr()).
			Child(Show(c.searchShown, func() *Element { return searchInput })).
			Child(statusLine).
			Child(optList)
		headerNode = header
	}

	// The backdrop is the full-viewport scrim behind an open dropdown:
	// tapping outside closes it. Setting the signal is enough to close, because
	// the toggle checkbox reads it through BindAttrBool above; there is no
	// second piece of state to keep in step.
	//
	// It must be rendered BEFORE the dropdown: Backdrop(Viewport) and Flyout
	// both resolve to the Combobox kind's dropdown layer, so the two tie on
	// z-index and DOM order is what puts the sheet on top of its own scrim.
	// usermenu orders trigger, backdrop, panel for the same reason.
	backdrop := Div().Set(ClsSsBackdrop.AsAttr()).
		OnClick(func(e Event) { c.isOpen.Set(false) })

	// BindState, not a class toggled by hand: data-open is the single value the
	// stylesheet selects on, so markup and CSS cannot disagree. It is what lets
	// the chevron turn be a CSS state rule instead of a second source of truth
	// in Go.
	return Div().Set(ClsSsBox.AsAttr()).
		// Which selector this is, whatever it shows now: the test driver (components/drive/selectsearch) finds it by
		// its placeholder, never by its order on the page.
		Attr(AttrPlaceholder, lang.Translate(placeholderText).String()).
		BindState(widget.Open, c.isOpen).
		// A press anywhere else closes the list and still reaches what was pressed, so choosing something else on
		// the page takes one click, not two. On a phone the backdrop (inside this box) closes the sheet instead.
		OnPressOutside(func(Event) {
			if c.isOpen.Get() {
				c.isOpen.Set(false)
				c.activeIdx = -1
			}
		}).
		OnKeyDown(func(e KeyEvent) {
			if c.handleKey(e.Key()) {
				e.PreventDefault()
			}
		}).
		Child(toggle).
		Child(headerNode).
		Child(Show(c.isOpen, func() *Element { return backdrop })).
		Child(Show(c.isOpen, func() *Element { return dropdown }))
}

func matchesOption(opt SsOption, term string) bool {
	return fmt.Matches(opt.Label, term) ||
		fmt.Matches(opt.Sublabel, term) ||
		fmt.Matches(opt.Description, term)
}

// handleKey implements WAI-ARIA combobox keyboard navigation (ArrowDown, ArrowUp, Enter, Escape).
// Escape closes the dropdown without clearing the current selection.
func (c *SelectSearch) handleKey(key Key) bool {
	switch key {
	case KeyEscape:
		if !c.isOpen.Get() {
			return false
		}
		c.isOpen.Set(false)
		c.activeIdx = -1
		return true
	case KeyArrowDown:
		if !c.isOpen.Get() {
			c.isOpen.Set(true)
			c.activeIdx = -1
		}
		if len(c.visibleOpts) == 0 {
			return true
		}
		if c.activeIdx < 0 || c.activeIdx+1 >= len(c.visibleOpts) {
			c.activeIdx = 0
		} else {
			c.activeIdx++
		}
		c.focusActive()
		return true
	case KeyArrowUp:
		if !c.isOpen.Get() || len(c.visibleOpts) == 0 {
			return false
		}
		if c.activeIdx <= 0 {
			c.activeIdx = -1
			if c.searchEl != nil && c.searchShown.Get() {
				if ref, ok := c.searchEl.Ref(); ok {
					ref.Focus()
				}
			}
			return true
		}
		c.activeIdx--
		c.focusActive()
		return true
	case KeyEnter:
		if c.SearchFirst && c.activeIdx < 0 {
			if term := c.query.Get(); term != "" && c.onFilter != nil {
				c.onFilter(term)
				return true
			}
		}
		if !c.isOpen.Get() {
			return false
		}
		if c.activeIdx >= 0 && c.activeIdx < len(c.visibleOpts) {
			c.selectOption(c.visibleOpts[c.activeIdx])
			return true
		}
		if len(c.visibleOpts) == 0 && c.OnCreate != nil {
			if term := c.query.Get(); term != "" {
				c.triggerCreate(term)
				return true
			}
		}
		return false
	default:
		return false
	}
}

func (c *SelectSearch) focusActive() {
	if c.activeIdx < 0 || c.activeIdx >= len(c.visibleEls) {
		return
	}
	if ref, ok := c.visibleEls[c.activeIdx].Ref(); ok {
		ref.Focus()
	}
}

func (c *SelectSearch) triggerCreate(term string) {
	c.isOpen.Set(false)
	c.activeIdx = -1
	c.query.Set("")
	c.rows.Set(c.buildRows(""))
	if c.OnCreate != nil {
		c.OnCreate(term)
	}
}

// selectOption is the single place an option becomes "chosen" — today only
// a mouse click reaches it, but every future input path (keyboard, a future
// OnSearch auto-pick) commits through here too, so OnSelect and the
// Filterable sink can never fire out of step with each other.
func (c *SelectSearch) selectOption(o SsOption) {
	c.selectedLabel.Set(o.Label)
	c.selectedID.Set(o.ID)
	c.selectedSublabel.Set(o.Sublabel)
	c.selectedDesc.Set(o.Description)
	c.isOpen.Set(false)
	c.query.Set("")
	c.status.Set("")
	c.rows.Set(c.buildRows(""))
	if c.OnSelect != nil {
		c.OnSelect(o.ID, o.Description)
	}
	if c.onFilter != nil {
		c.onFilter(o.ID)
	}
}

func (c *SelectSearch) buildRows(term string) []*Element {
	c.visibleOpts = nil
	c.visibleEls = nil
	c.activeIdx = -1

	var rows []*Element
	for _, opt := range c.Options {
		if term != "" && !matchesOption(opt, term) {
			continue
		}
		if c.MaxVisible > 0 && len(rows) >= c.MaxVisible {
			break
		}

		o := opt // capture loop variable

		// text stacks Label over the optional Sublabel — a second line under
		// the name, not a sibling beside it, which is why it is its own Grow()
		// column instead of two more spans loose in the row's own Row().
		text := Div().Set(ClsSsText.AsAttr()).
			Child(Span().Set(ClsSsLabel.AsAttr()).Attr("title", opt.Label).Text(opt.Label))
		if opt.Sublabel != "" {
			text.Child(Span().Set(ClsSsSublabel.AsAttr()).Text(opt.Sublabel))
		}

		item := Li().Set(ClsSsOption.AsAttr()).
			Key(opt.ID).
			Attr("role", "option").
			BindStateFunc(widget.Selected, func() bool { return c.selectedID.Get() == o.ID }).
			Child(text)
		if opt.Disabled {
			item.Attr("aria-disabled", "true").BindState(widget.Disabled, NewBool(true))
		} else {
			item.Attr("tabindex", "-1").OnClick(func(e Event) { c.selectOption(o) })
			c.visibleOpts = append(c.visibleOpts, o)
			c.visibleEls = append(c.visibleEls, item)
		}

		if opt.Description != "" {
			item.Child(Span().Set(ClsSsDesc.AsAttr()).Attr("title", opt.Description).Text(opt.Description))
		}
		rows = append(rows, item)
	}

	if len(rows) == 0 && term != "" && c.OnCreate != nil {
		t := term
		createRow := Li().Set(ClsSsCreate.AsAttr()).
			Key("create").
			Attr("role", "option").
			Attr("tabindex", "-1").
			Text("+ " + lang.Translate(createAction).String() + " \"" + t + "\"").
			OnClick(func(e Event) { c.triggerCreate(t) })
		rows = append(rows, createRow)
	}
	return rows
}
