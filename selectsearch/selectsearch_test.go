package selectsearch

import (
	"strings"
	"testing"

	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/widget"
)

var ()

func TestSelectSearch_Render(t *testing.T) {
	c := &SelectSearch{
		Placeholder: "Choose category",
		Options: []SsOption{
			{ID: "1", Label: "Automobiles", Description: "auto"},
			{ID: "2", Label: "Film & Animation", Description: "anime"},
		},
	}
	c.Init(nil)

	html := c.Render().String()

	if !fmt.Contains(html, "selectsearch") {
		t.Error("expected selectsearch class")
	}
	if !fmt.Contains(html, "selectsearch__toggle") {
		t.Error("expected selectsearch__toggle checkbox")
	}
	if !fmt.Contains(html, "Choose category") {
		t.Error("expected placeholder text")
	}
	// With build-once Show, the dropdown is always serialized; the container carries
	// display:none when isOpen is false so options are present in the SSR HTML.
}

func manyOptions(n int) []SsOption {
	opts := make([]SsOption, n)
	for i := range opts {
		opts[i] = SsOption{ID: fmt.Sprintf("id-%d", i), Label: fmt.Sprintf("Option %d", i)}
	}
	return opts
}

func TestSearchAutoHidesTheFieldOnAShortList(t *testing.T) {
	// The field is what summons the phone's on-screen keyboard the moment the
	// picker opens. On a list of five names there is nothing to type into and
	// the keyboard covers the very rows the user came to read.
	c := &SelectSearch{Options: manyOptions(5)}
	c.Init(nil)

	if c.searchVisible() {
		t.Errorf("SearchAuto must hide the field for %d options (threshold %d)", 5, searchThreshold)
	}
	if c.searchShown.Get() {
		t.Error("searchShown signal must agree with searchVisible at Init")
	}
}

func TestSearchAutoShowsTheFieldOnALongList(t *testing.T) {
	c := &SelectSearch{Options: manyOptions(searchThreshold)}
	c.Init(nil)

	if !c.searchVisible() {
		t.Errorf("SearchAuto must show the field at %d options", searchThreshold)
	}
}

func TestSearchAutoShowsTheFieldWhenARemoteSourceIsWired(t *testing.T) {
	// A consumer that fetches results for a term has already declared the list
	// is not browsable, whatever len(Options) says at this instant.
	c := &SelectSearch{
		Options:  manyOptions(2),
		OnSearch: func(string) []SsOption { return nil },
	}
	c.Init(nil)

	if !c.searchVisible() {
		t.Error("SearchAuto must show the field when OnSearch is wired, however short the list")
	}
}

func TestSearchModeOverridesTheCount(t *testing.T) {
	always := &SelectSearch{Options: manyOptions(1), Search: SearchAlways}
	always.Init(nil)
	if !always.searchVisible() {
		t.Error("SearchAlways must show the field on a one-item list")
	}

	never := &SelectSearch{Options: manyOptions(500), Search: SearchNever}
	never.Init(nil)
	if never.searchVisible() {
		t.Error("SearchNever must hide the field however long the list")
	}
}

func TestSetOptionsMovesTheSearchDecision(t *testing.T) {
	// A picker rendered empty and filled from an async source must be able to
	// grow its field: the count is what SearchAuto decides on.
	c := &SelectSearch{}
	c.Init(nil)
	if c.searchShown.Get() {
		t.Error("an empty picker must start without a field")
	}

	c.SetOptions(manyOptions(searchThreshold + 5))

	if !c.searchShown.Get() {
		t.Error("SetOptions must re-decide searchShown, or a late-arriving list never gains its field")
	}
}

func TestSelectSearch_SelectedValue(t *testing.T) {
	c := &SelectSearch{
		Placeholder: "Choose category",
	}
	c.Init(nil)
	c.selectedLabel.Set("Automobiles")

	html := c.Render().String()
	if !fmt.Contains(html, "Automobiles") {
		t.Error("expected selected label")
	}
}

func TestHeaderEchoesThePickedRow(t *testing.T) {
	// The collapsed header must carry the whole picked option — name, second
	// line and trailing datum — using the same PartText/PartLabel/PartSublabel
	// /PartDesc an open row uses, so the two never drift.
	c := &SelectSearch{
		Placeholder: "Seleccione un paciente...",
		Options: []SsOption{
			{ID: "p3", Label: "Diego Rojas, 58 años", Sublabel: "9.876.543-2", Description: "10:15"},
		},
	}
	c.Init(nil)

	// Before any choice: the placeholder line, nothing else.
	empty := c.Render().String()
	if !fmt.Contains(empty, "Seleccione un paciente...") {
		t.Error("empty header must show the placeholder")
	}
	if !fmt.Contains(empty, string(ClsSsPlaceholder)) {
		t.Errorf("empty header must render the %s part", ClsSsPlaceholder)
	}

	c.selectOption(c.Options[0])
	picked := c.Render().String()

	for _, want := range []string{"Diego Rojas, 58 años", "9.876.543-2", "10:15"} {
		if !fmt.Contains(picked, want) {
			t.Errorf("picked header missing %q", want)
		}
	}
	// The header body must use the shared option parts, not header-only ones.
	for _, cls := range []string{string(ClsSsHeaderBody), string(ClsSsText), string(ClsSsLabel), string(ClsSsSublabel), string(ClsSsDesc)} {
		if !fmt.Contains(picked, cls) {
			t.Errorf("picked header missing shared part class %q", cls)
		}
	}
}

func TestSelectSearch_OpenState_RendersChecked(t *testing.T) {
	c := &SelectSearch{
		Options: []SsOption{
			{ID: "1", Label: "Apple"},
		},
	}
	c.Init(nil)
	c.isOpen.Set(true)

	el := c.Render()
	html := el.String()
	if !fmt.Contains(html, "checked") {
		t.Error("expected 'checked' attribute on toggle when isOpen=true")
	}
}

func TestSelectSearch_Filtering(t *testing.T) {
	c := &SelectSearch{
		Options: []SsOption{
			{ID: "1", Label: "Automobiles"},
			{ID: "2", Label: "Film & Animation"},
		},
	}
	c.Init(nil)
	c.isOpen.Set(true)
	c.query.Set("Film")
	// query.Set doesn't trigger OnChange in standard tests unless manually called or using gotest/WASM
	c.rows.Set(c.buildRows("Film"))

	el := c.Render()
	html := el.String()
	if fmt.Contains(html, "Automobiles") {
		t.Error("expected Automobiles to be filtered out")
	}
}

func TestTwoPickersDoNotShareIDs(t *testing.T) {
	a, b := &SelectSearch{}, &SelectSearch{}
	a.Init(nil)
	b.Init(nil)
	ha, hb := a.Render().String(), b.Render().String()
	if strings.Contains(ha, "ss-toggle") || strings.Contains(hb, "ss-toggle") {
		t.Error("ids must be per-instance, not the fixed ss-* literals")
	}
	if ha == hb {
		t.Error("two pickers rendered identical markup — their ids collide")
	}
}

func TestSelectSearch_SatisfiesFilterable(t *testing.T) {
	var _ widget.Filterable = (*SelectSearch)(nil)
}

func TestSelectSearch_OnFilterChange_FiresOnSelection(t *testing.T) {
	c := &SelectSearch{Options: []SsOption{
		{ID: "p1", Label: "Juan Pérez", Description: "09:00"},
	}}
	c.Init(nil)

	var got string
	fired := 0
	c.OnFilterChange(func(term string) {
		got = term
		fired++
	})

	c.selectOption(c.Options[0])

	if fired != 1 {
		t.Fatalf("expected OnFilterChange to fire exactly once, got %d", fired)
	}
	if got != "p1" {
		t.Fatalf("expected OnFilterChange term %q, got %q", "p1", got)
	}
}

func TestSelectSearch_OnSelect_StillFiresAlongsideFilterable(t *testing.T) {
	c := &SelectSearch{Options: []SsOption{
		{ID: "p1", Label: "Juan Pérez", Description: "09:00"},
	}}
	c.Init(nil)

	var gotID, gotDesc string
	c.OnSelect = func(id, description string) {
		gotID, gotDesc = id, description
	}
	c.OnFilterChange(func(string) {}) // both sinks registered — neither must suppress the other

	c.selectOption(c.Options[0])

	if gotID != "p1" || gotDesc != "09:00" {
		t.Fatalf("expected OnSelect(%q, %q), got (%q, %q)", "p1", "09:00", gotID, gotDesc)
	}
}

// TestDisabledOptionIsShownButNotChosen: the doctor's agenda lists a pending
// reservation so the doctor knows it exists, but only a confirmed one opens a
// record — a disabled row renders and carries the disabled state (buildRows
// attaches no click to it).
func TestDisabledOptionIsShownButNotChosen(t *testing.T) {
	c := &SelectSearch{Options: []SsOption{
		{ID: "r1", Label: "Ana Pérez, 40 años", Description: "09:15 · Pendiente", Disabled: true},
		{ID: "r2", Label: "Luis Soto, 52 años", Description: "09:30 · Confirmada"},
	}}
	c.Init(nil)

	rows := c.buildRows("")
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2 (a disabled option is still listed)", len(rows))
	}
	disabled, enabled := rows[0].String(), rows[1].String()
	if !fmt.Contains(disabled, "Ana Pérez") || !fmt.Contains(disabled, `aria-disabled`) {
		t.Errorf("disabled row must render with aria-disabled: %s", disabled)
	}
	if fmt.Contains(enabled, `aria-disabled`) {
		t.Errorf("enabled row must not be disabled: %s", enabled)
	}
}

// A reload that changes the chosen option (a patient's status) shows in the collapsed header too.
func TestSetOptionsRefreshesTheChosenHeader(t *testing.T) {
	c := &SelectSearch{Options: []SsOption{{ID: "r1", Label: "Ana Pérez", Description: "Waiting"}}}
	c.Init(nil)
	c.selectOption(c.Options[0])
	c.SetOptions([]SsOption{{ID: "r1", Label: "Ana Pérez", Description: "In care"}})
	if got := c.selectedDesc.Get(); got != "In care" {
		t.Errorf("chosen badge = %q, want %q", got, "In care")
	}
}

// The badge is cut with «…» when it does not fit (a long one used to push the patient's name out of the row), so its
// whole text must stay reachable.
func TestLongBadgeKeepsItsWholeTextAsTitle(t *testing.T) {
	long := "10:30 · Pending · confirm it at reception to attend"
	c := &SelectSearch{Options: []SsOption{{ID: "r1", Label: "Ana Pérez", Description: long}}}
	c.Init(nil)
	if row := c.buildRows("")[0].String(); !fmt.Contains(row, "title='"+long+"'") {
		t.Errorf("the badge must carry its whole text as title: %s", row)
	}
}

// StartOpen: a picker that scopes a list is the only thing to do on an empty screen, so it opens by itself when
// its options first arrive and nothing is chosen. It never reopens later (a refresh of the options) or after a pick.
func TestStartOpenOpensOnceWhenOptionsFirstArrive(t *testing.T) {
	c := &SelectSearch{StartOpen: true}
	c.Init(nil)
	if c.isOpen.Get() {
		t.Fatal("no options yet: must stay closed")
	}
	c.SetOptions([]SsOption{{ID: "1", Label: "Apple"}})
	if !c.isOpen.Get() {
		t.Fatal("first options arrived with nothing chosen: must open")
	}
	c.selectOption(c.Options[0])
	c.SetOptions([]SsOption{{ID: "1", Label: "Apple"}, {ID: "2", Label: "Pear"}})
	if c.isOpen.Get() {
		t.Fatal("options refreshed after a pick: must not reopen")
	}

	static := &SelectSearch{StartOpen: true, Options: []SsOption{{ID: "1", Label: "Apple"}}}
	static.Init(nil)
	if !static.isOpen.Get() {
		t.Fatal("static options with StartOpen: must start open")
	}
}

func TestSelectSearch_KeyboardNavigationAndEscapePreservesSelection(t *testing.T) {
	var picked string
	c := &SelectSearch{
		Options: []SsOption{
			{ID: "1", Label: "Apple"},
			{ID: "2", Label: "Banana", Disabled: true},
			{ID: "3", Label: "Cherry"},
		},
		OnSelect: func(id, _ string) { picked = id },
	}
	c.Init(nil)
	c.Select("1")

	// ArrowDown opens without clearing the current selection and moves to first enabled option.
	if !c.handleKey(dom.KeyArrowDown) {
		t.Fatal("ArrowDown must be handled")
	}
	if !c.isOpen.Get() {
		t.Fatal("ArrowDown on closed combobox must open it")
	}
	if c.selectedID.Get() != "1" {
		t.Fatalf("opening must preserve selection, got %q", c.selectedID.Get())
	}
	// Advance past disabled option to "3" (Cherry).
	c.handleKey(dom.KeyArrowDown)
	// Escape closes and preserves selection "1".
	if !c.handleKey(dom.KeyEscape) {
		t.Fatal("Escape must be handled while open")
	}
	if c.isOpen.Get() {
		t.Fatal("Escape must close the dropdown")
	}
	if c.selectedID.Get() != "1" {
		t.Fatalf("Escape must preserve selection, got %q", c.selectedID.Get())
	}

	// Open again, move to Cherry, press Enter to select.
	c.handleKey(dom.KeyArrowDown) // index 0 (Apple)
	c.handleKey(dom.KeyArrowDown) // index 1 (Cherry, Banana skipped because disabled)
	if !c.handleKey(dom.KeyEnter) {
		t.Fatal("Enter on active option must be handled")
	}
	if picked != "3" || c.selectedID.Get() != "3" {
		t.Fatalf("expected Cherry (3) selected, got picked=%q selectedID=%q", picked, c.selectedID.Get())
	}
	if c.isOpen.Get() {
		t.Fatal("Enter selection must close dropdown")
	}
}

func TestSelectSearch_MaxVisibleAndOnCreate(t *testing.T) {
	var created string
	c := &SelectSearch{
		Options:    manyOptions(15),
		MaxVisible: 8,
		OnCreate:   func(term string) { created = term },
	}
	c.Init(nil)

	rows := c.buildRows("")
	if len(rows) != 8 {
		t.Fatalf("MaxVisible=8 must cap rendered rows to 8, got %d", len(rows))
	}

	// Unmatched term shows "+ Add <term>" row and Enter invokes OnCreate.
	c.isOpen.Set(true)
	c.query.Set("12.345.678-9")
	emptyRows := c.buildRows("12.345.678-9")
	if len(emptyRows) != 1 || !strings.Contains(emptyRows[0].String(), "12.345.678-9") {
		t.Fatalf("expected OnCreate row for unmatched term, got %d rows", len(emptyRows))
	}
	if !c.handleKey(dom.KeyEnter) {
		t.Fatal("Enter with empty matches and OnCreate must be handled")
	}
	if created != "12.345.678-9" {
		t.Fatalf("expected OnCreate(%q), got %q", "12.345.678-9", created)
	}
	if c.isOpen.Get() {
		t.Fatal("OnCreate must close dropdown")
	}
}

// Open shows the list for a caller that has just narrowed the choice; with nothing to show it stays closed.
func TestOpenShowsTheListOnlyWhenThereAreOptions(t *testing.T) {
	c := &SelectSearch{}
	c.Init(nil)
	c.Open()
	if c.isOpen.Get() {
		t.Fatal("no options: must stay closed")
	}
	c.SetOptions([]SsOption{{ID: "1", Label: "Apple"}})
	c.Open()
	if !c.isOpen.Get() {
		t.Fatal("with options: must open")
	}
}

func TestSetOptionsClearsStaleQueryAndClosesWhenEmpty(t *testing.T) {
	c := &SelectSearch{Options: []SsOption{{ID: "1", Label: "Jeronimo"}}}
	c.Init(nil)
	c.query.Set("je")
	c.Open()

	// Replacing options (e.g. cooperative filter change) must clear the stale query
	// so the new list is not filtered out, and keep all new rows visible.
	c.SetOptions([]SsOption{{ID: "2", Label: "Ana"}, {ID: "3", Label: "Luis"}})
	if c.query.Get() != "" {
		t.Fatalf("expected query cleared after SetOptions, got %q", c.query.Get())
	}
	if got := len(c.rows.Get()); got != 2 {
		t.Fatalf("expected 2 rows after SetOptions, got %d", got)
	}

	// Clearing options while open must close the dropdown instead of showing an empty pill.
	c.SetOptions(nil)
	if c.isOpen.Get() {
		t.Fatal("empty options: must close dropdown")
	}
}

func TestSearchFirstEnterTriggersFilterAndSetOptionsOpens(t *testing.T) {
	c := &SelectSearch{SearchFirst: true, Clearable: true}
	c.Init(nil)
	var gotTerm string
	c.OnFilterChange(func(term string) { gotTerm = term })

	c.query.Set("carla")
	if !c.handleKey(dom.KeyEnter) {
		t.Fatal("Enter in SearchFirst with query must be handled")
	}
	if gotTerm != "carla" {
		t.Fatalf("expected filter term %q, got %q", "carla", gotTerm)
	}
	c.SetOptions([]SsOption{{ID: "p1", Label: "Carla Andrea"}})
	if !c.isOpen.Get() {
		t.Fatal("SetOptions with results in SearchFirst must open dropdown")
	}
}

func TestStatusShowsNoResultsWhereTheResultsWouldBe(t *testing.T) {
	// «Sin resultados para …» must be seen inside the open list: a search that
	// finds nothing and closes the list looks like a search that never ran.
	c := &SelectSearch{SearchFirst: true}
	c.Init(nil)
	c.query.Set("zzz")
	c.SetStatus("No results for zzz")
	c.SetOptions(nil)
	if !c.isOpen.Get() {
		t.Fatal("a status with a term typed must keep the list open with no rows")
	}
	if html := c.Render().String(); !strings.Contains(html, "No results for zzz") || !strings.Contains(html, string(ClsSsStatus)) {
		t.Fatalf("status line not rendered: %s", html)
	}
}

func TestStatusGoesAwayWithItsSearch(t *testing.T) {
	c := &SelectSearch{SearchFirst: true, Clearable: true}
	c.Init(nil)
	c.query.Set("ana")
	c.SetStatus("2 patients")
	c.SetOptions([]SsOption{{ID: "p1", Label: "Ana"}, {ID: "p2", Label: "Anabel"}})
	c.selectOption(c.Options[0])
	if c.status.Get() != "" {
		t.Fatal("picking an option must remove the status of the search")
	}
	c.query.Set("ana")
	c.SetStatus("2 patients")
	c.Clear()
	if c.status.Get() != "" {
		t.Fatal("Clear must remove the status")
	}
}
