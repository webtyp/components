// Package weekgrid is a pure weekly time-band grid component: open weekdays in
// columns, establishment opening hours on the vertical axis, click on an empty
// day to create a default 3-hour band, and tap a band to reveal top/bottom
// resize handles plus a floating contextual FloatBar (Move, Repeat, Edit, Delete).
//
// It knows nothing about router, orm, or domain modules: the host supplies Days
// and Bands, and persists changes in OnCreate, OnChange, OnRepeat, OnEdit, and OnDelete.
package weekgrid

import (
	"webtyp.com/components/floatbar"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/icons/pencil"
	"webtyp.com/icons/trash"
	"webtyp.com/lang"
	"webtyp.com/svg"
	"webtyp.com/time"
	"webtyp.com/widget"
)

// NameWeekGrid is the widget identity.
const NameWeekGrid = widget.Name("weekgrid")

// Stable button names for user stories and automated tests.
const (
	ButtonMove        = "wg-move"
	ButtonRepeat      = "wg-repeat"
	ButtonRepeatApply = "wg-repeat-apply"
	ButtonEdit        = "wg-edit"
	ButtonDelete      = "wg-delete"
)

// ButtonRepeatDay returns the stable button name for a weekday toggle in the Repeat bar.
func ButtonRepeatDay(weekday int) string {
	return "wg-repeat-day-" + fmt.Convert(weekday).String()
}

const (
	PartCorner      = widget.Part("corner")
	PartDays        = widget.Part("days")
	PartDayHead     = widget.Part("day-head")
	PartHours       = widget.Part("hours")
	PartHourLbl     = widget.Part("hour-lbl")
	PartCanvas      = widget.Part("canvas")
	PartCol         = widget.Part("col")
	PartGuide       = widget.Part("guide")
	PartClosed      = widget.Part("closed")
	PartBandWrap    = widget.Part("band-wrap")
	PartBand        = widget.Part("band")
	PartBandBad     = widget.Part("band-bad")
	PartBandName    = widget.Part("band-name")
	PartHandle      = widget.Part("handle")
	PartRepeatPanel = widget.Part("repeat-panel")
	PartRepeatDay   = widget.Part("repeat-day")
	PartRepeatDayOn = widget.Part("repeat-day-on")
	PartRepeatApply = widget.Part("repeat-apply")
)

var (
	clsRoot    = NameWeekGrid.Root()
	clsCorner  = NameWeekGrid.Class(PartCorner)
	clsDays    = NameWeekGrid.Class(PartDays)
	clsDayHead = NameWeekGrid.Class(PartDayHead)
	clsHours   = NameWeekGrid.Class(PartHours)
	clsHourLbl = NameWeekGrid.Class(PartHourLbl)
	clsCanvas  = NameWeekGrid.Class(PartCanvas)
	// ClsCanvas is the interactive time-band canvas class for user stories and tests.
	ClsCanvas   = clsCanvas
	ClsCol      = clsCol // one column per day, data-day = its weekday (0 = Sunday)
	clsCol      = NameWeekGrid.Class(PartCol)
	clsGuide    = NameWeekGrid.Class(PartGuide)
	clsClosed   = NameWeekGrid.Class(PartClosed)
	clsBandWrap = NameWeekGrid.Class(PartBandWrap)
	clsBand     = NameWeekGrid.Class(PartBand)
	// ClsBand is the scheduled band button class for user stories and tests.
	ClsBand        = clsBand
	clsBandBad     = NameWeekGrid.Class(PartBandBad)
	clsBandName    = NameWeekGrid.Class(PartBandName)
	clsHandle      = NameWeekGrid.Class(PartHandle)
	clsRepeatPanel = NameWeekGrid.Class(PartRepeatPanel)
	clsRepeatDay   = NameWeekGrid.Class(PartRepeatDay)
	clsRepeatDayOn = NameWeekGrid.Class(PartRepeatDayOn)
	clsRepeatApply = NameWeekGrid.Class(PartRepeatApply)
)

// Day describes one open weekday column of the grid.
type Day struct {
	Weekday  int    // 0=Sunday … 6=Saturday
	Label    string // short translated header ("Lun", "Mar", …)
	OpenMin  int    // opening minute from midnight (e.g. 480 = 08:00)
	CloseMin int    // closing minute from midnight (e.g. 1080 = 18:00)
}

// Band is one scheduled time range within a weekday column.
type Band struct {
	ID       string
	Day      int
	StartMin int
	EndMin   int
	Label    string // optional label shown rotated 90° in the center (e.g. professional name)
	Conflict bool   // true when overlapping another band in the same column
}

type dragKind uint8

const (
	dragNone dragKind = iota
	dragCreate
	dragMove
	dragResizeTop
	dragResizeBottom
)

type dragState struct {
	kind      dragKind
	bandID    string
	day       int
	anchorMin int
	origDay   int
	origStart int
	origEnd   int
	startMin  int
	endMin    int
	moved     bool
}

// WeekGrid renders a weekly hour-band grid with click-to-create (3h default),
// tap-to-select resize handles, and a floating contextual FloatBar.
type WeekGrid struct {
	Element

	Days               []Day
	Bands              []Band
	StepMin            int      // snap step in minutes (defaults to 30)
	DefaultDurationMin int      // default duration for click-to-create (defaults to 180 = 3h)
	HorizontalLabels   bool     // when true, band labels render horizontally instead of rotated 90°
	BandButtonName     string   // optional stable name attr on each band button for stories/tests
	DeleteButtonName   string   // optional stable name attr on FloatBar's delete button (defaults to ButtonDelete)
	MoveIcon           svg.Icon // optional icon for Move action in FloatBar

	OnCreate func(day, startMin, endMin int)
	OnChange func(id string, day, startMin, endMin int)
	OnRepeat func(band Band, targetDays []int)
	OnEdit   func(band Band)
	OnDelete func(band Band)

	selectedID string
	moveMode   bool
	repeatOpen bool
	repeatDays []int // slice, never map (TinyGo/WASM rule)

	drag        dragState
	hoursNodes  *SignalNodes
	canvasNodes *SignalNodes
	floatNodes  *SignalNodes
}

func (w *WeekGrid) WidgetName() widget.Name { return NameWeekGrid }
func (w *WeekGrid) WidgetKind() widget.Kind { return widget.Grid }

func (w *WeekGrid) Init(_ Ctx) {}

func (w *WeekGrid) step() int {
	if w.StepMin <= 0 {
		return 30
	}
	return w.StepMin
}

func (w *WeekGrid) defaultDuration() int {
	if w.DefaultDurationMin <= 0 {
		return 180
	}
	return w.DefaultDurationMin
}

func (w *WeekGrid) windowBounds() (minOpen, maxClose int) {
	if len(w.Days) == 0 {
		return 8 * 60, 18 * 60
	}
	minOpen, maxClose = w.Days[0].OpenMin, w.Days[0].CloseMin
	for _, d := range w.Days[1:] {
		if d.OpenMin < minOpen {
			minOpen = d.OpenMin
		}
		if d.CloseMin > maxClose {
			maxClose = d.CloseMin
		}
	}
	for _, b := range w.Bands {
		if b.StartMin < minOpen {
			minOpen = b.StartMin
		}
		if b.EndMin > maxClose {
			maxClose = b.EndMin
		}
	}
	if maxClose <= minOpen {
		return 8 * 60, 18 * 60
	}
	return minOpen, maxClose
}

func (w *WeekGrid) dayAt(weekday int) (Day, bool) {
	for _, d := range w.Days {
		if d.Weekday == weekday {
			return d, true
		}
	}
	return Day{}, false
}

func (w *WeekGrid) bandByID(id string) (Band, bool) {
	for _, b := range w.Bands {
		if b.ID == id {
			return b, true
		}
	}
	return Band{}, false
}

func (w *WeekGrid) hasRepeatDay(weekday int) bool {
	for _, d := range w.repeatDays {
		if d == weekday {
			return true
		}
	}
	return false
}

func (w *WeekGrid) toggleRepeatDay(weekday int) {
	for i, d := range w.repeatDays {
		if d == weekday {
			w.repeatDays = append(w.repeatDays[:i], w.repeatDays[i+1:]...)
			return
		}
	}
	w.repeatDays = append(w.repeatDays, weekday)
}

// Render builds the weekly grid: header row, left hour rail, interactive day columns,
// and the contextual FloatBar overlay.
func (w *WeekGrid) Render() *Element {
	if len(w.Days) == 0 {
		return Div().Set(clsRoot.AsAttr())
	}
	minOpen, maxClose := w.windowBounds()

	daysHdr := Div().Set(clsDays.AsAttr()).
		StyleProp("display", "grid").
		StyleProp("grid-template-columns", fmt.Sprintf("repeat(%d, minmax(0, 1fr))", len(w.Days)))
	for _, d := range w.Days {
		daysHdr.Child(Div().Set(clsDayHead.AsAttr()).
			StyleProp("letter-spacing", "0.04em").
			StyleProp("text-transform", "uppercase").
			Text(d.Label))
	}

	w.hoursNodes = NewNodes(w.buildHourLabels(minOpen, maxClose)...)
	hoursTrack := Div().
		StyleProp("position", "relative").
		StyleProp("height", "380px").
		BindChildren(w.hoursNodes)
	hoursRail := Div().Set(clsHours.AsAttr()).
		StyleProp("padding", "10px 0").
		Child(hoursTrack)

	w.canvasNodes = NewNodes(w.buildColumns(minOpen, maxClose)...)
	w.floatNodes = NewNodes(w.buildFloatOverlay(minOpen, maxClose)...)

	canvas := Div().Set(clsCanvas.AsAttr()).
		StyleProp("position", "relative").
		StyleProp("height", "380px").
		StyleProp("display", "grid").
		StyleProp("grid-template-columns", fmt.Sprintf("repeat(%d, minmax(0, 1fr))", len(w.Days))).
		StyleProp("touch-action", "none").
		StyleProp("cursor", "pointer").
		BindChildren(w.canvasNodes).
		OnPointerDown(func(e Event) { w.onCanvasDown(e, minOpen, maxClose) }).
		OnPointerMove(func(e Event) { w.onCanvasMove(e, minOpen, maxClose) }).
		OnPointerUp(func(e Event) { w.onCanvasUp(e, minOpen, maxClose) }).
		OnPointerLeave(func(e Event) {
			if w.drag.kind != dragNone {
				w.finishDrag(minOpen, maxClose)
			}
		})
	canvasWrap := Div().
		StyleProp("padding", "10px 0").
		Child(canvas)

	grid := Div().Set(clsRoot.AsAttr()).
		StyleProp("display", "grid").
		StyleProp("grid-template-columns", "48px minmax(0, 1fr)").
		StyleProp("grid-template-rows", "36px minmax(0, 1fr)").
		StyleProp("overflow", "hidden").
		StyleProp("user-select", "none").
		Child(
			Div().Set(clsCorner.AsAttr()),
			daysHdr,
			hoursRail,
			canvasWrap,
		)

	floatLayer := Div().
		StyleProp("position", "absolute").
		StyleProp("inset", "0").
		StyleProp("pointer-events", "none").
		StyleProp("z-index", "10").
		BindChildren(w.floatNodes)

	return Div().
		StyleProp("position", "relative").
		Child(grid, floatLayer)
}

func (w *WeekGrid) buildFloatOverlay(minOpen, maxClose int) []*Element {
	totalMin := maxClose - minOpen
	if totalMin <= 0 {
		return nil
	}

	// Active drag (create, resize, or move): show dynamic single status pill right above the band.
	if w.drag.kind != dragNone {
		d, ok := w.dayAt(w.drag.day)
		if !ok {
			return nil
		}
		status := d.Label + " · " + time.FormatMinutes(w.drag.startMin) + "–" + time.FormatMinutes(w.drag.endMin)
		topPx := w.floatTopPx(w.drag.startMin, minOpen, totalMin)
		return []*Element{
			Div().
				StyleProp("position", "absolute").
				StyleProp("top", fmt.Sprintf("%dpx", topPx)).
				StyleProp("left", "50%").
				StyleProp("transform", "translateX(-50%)").
				StyleProp("pointer-events", "none").
				Child((&floatbar.FloatBar{Status: status}).Render()),
		}
	}

	// Rest state: show contextual FloatBar above the selected band.
	if w.selectedID == "" {
		return nil
	}
	band, ok := w.bandByID(w.selectedID)
	if !ok {
		return nil
	}
	topPx := w.floatTopPx(band.StartMin, minOpen, totalMin)

	delName := w.DeleteButtonName
	if delName == "" {
		delName = ButtonDelete
	}

	var actions []floatbar.Action
	actions = append(actions, floatbar.Action{
		Name:   ButtonMove,
		Label:  lang.Translate("Move").String(),
		Icon:   w.MoveIcon,
		Active: w.moveMode,
		OnClick: func() {
			w.moveMode = !w.moveMode
			w.repeatOpen = false
			w.repaintAll(minOpen, maxClose)
		},
	})
	if w.OnRepeat != nil && len(w.Days) > 1 {
		actions = append(actions, floatbar.Action{
			Name:   ButtonRepeat,
			Label:  lang.Translate("Repeat").String(),
			Active: w.repeatOpen,
			OnClick: func() {
				w.repeatOpen = !w.repeatOpen
				w.moveMode = false
				if !w.repeatOpen {
					w.repeatDays = nil
				}
				w.repaintAll(minOpen, maxClose)
			},
		})
	}
	if w.OnEdit != nil {
		bCopy := band
		actions = append(actions, floatbar.Action{
			Name:  ButtonEdit,
			Label: lang.Translate("Edit").String(),
			Icon:  pencil.Ref,
			OnClick: func() {
				w.selectedID = ""
				w.moveMode = false
				w.repeatOpen = false
				w.repaintAll(minOpen, maxClose)
				w.OnEdit(bCopy)
			},
		})
	}
	if w.OnDelete != nil {
		bCopy := band
		actions = append(actions, floatbar.Action{
			Name:  delName,
			Label: lang.Translate("Delete").String(),
			Icon:  trash.Ref,
			OnClick: func() {
				w.selectedID = ""
				w.moveMode = false
				w.repeatOpen = false
				w.repaintAll(minOpen, maxClose)
				w.OnDelete(bCopy)
			},
		})
	}

	info := time.FormatMinutes(band.StartMin) + "–" + time.FormatMinutes(band.EndMin)
	if d, ok := w.dayAt(band.Day); ok && d.Label != "" {
		info = d.Label + " · " + info
	}

	wrap := Div().
		StyleProp("position", "absolute").
		StyleProp("top", fmt.Sprintf("%dpx", topPx)).
		StyleProp("left", "50%").
		StyleProp("transform", "translateX(-50%)").
		StyleProp("display", "flex").
		StyleProp("flex-direction", "column").
		StyleProp("align-items", "center").
		StyleProp("gap", "4px").
		StyleProp("pointer-events", "auto").
		Child((&floatbar.FloatBar{Info: info, Actions: actions}).Render())

	if w.repeatOpen {
		panel := Div().Set(clsRepeatPanel.AsAttr())
		for _, day := range w.Days {
			if day.Weekday == band.Day {
				continue
			}
			wd := day.Weekday
			cls := clsRepeatDay.String()
			if w.hasRepeatDay(wd) {
				cls += " " + clsRepeatDayOn.String()
			}
			panel.Child(Button().Class(cls).
				Attr("type", "button").
				Attr("name", ButtonRepeatDay(wd)).
				Text(day.Label).
				OnClick(func(e Event) {
					e.StopPropagation()
					w.toggleRepeatDay(wd)
					w.repaintFloat(minOpen, maxClose)
				}))
		}
		bCopy := band
		panel.Child(Button().Set(clsRepeatApply.AsAttr()).
			Attr("type", "button").
			Attr("name", ButtonRepeatApply).
			Text(lang.Translate("Apply").String()).
			OnClick(func(e Event) {
				e.StopPropagation()
				if len(w.repeatDays) == 0 {
					return
				}
				daysCopy := make([]int, len(w.repeatDays))
				copy(daysCopy, w.repeatDays)
				w.repeatOpen = false
				w.repeatDays = nil
				w.selectedID = ""
				w.repaintAll(minOpen, maxClose)
				w.OnRepeat(bCopy, daysCopy)
			}))
		wrap.Child(panel)
	}

	return []*Element{wrap}
}

func (w *WeekGrid) floatTopPx(startMin, minOpen, totalMin int) int {
	bandTopPx := 36 + 10 + (startMin-minOpen)*380/totalMin
	top := bandTopPx - 42
	if top < 2 {
		top = 2
	}
	return top
}

func (w *WeekGrid) workingBands() []Band {
	bands := make([]Band, len(w.Bands))
	copy(bands, w.Bands)
	if w.drag.kind == dragCreate {
		bands = append(bands, Band{ID: "__draft__", Day: w.drag.day, StartMin: w.drag.startMin, EndMin: w.drag.endMin})
	} else if w.drag.kind != dragNone && w.drag.moved {
		for i := range bands {
			if bands[i].ID == w.drag.bandID {
				bands[i].Day = w.drag.day
				bands[i].StartMin = w.drag.startMin
				bands[i].EndMin = w.drag.endMin
				break
			}
		}
	}
	return bands
}

func appendUniqueMin(mins []int, m int) []int {
	for _, existing := range mins {
		if existing == m {
			return mins
		}
	}
	return append(mins, m)
}

// guideMinutes returns the sorted distinct minutes where bands start or end
// (within [minOpen, maxClose]). When the week has no bands yet, it falls back
// to whole hours plus bounds so an empty canvas still shows a clear reference.
func (w *WeekGrid) guideMinutes(minOpen, maxClose int) []int {
	var mins []int
	for _, b := range w.workingBands() {
		if b.StartMin >= minOpen && b.StartMin <= maxClose {
			mins = appendUniqueMin(mins, b.StartMin)
		}
		if b.EndMin >= minOpen && b.EndMin <= maxClose {
			mins = appendUniqueMin(mins, b.EndMin)
		}
	}
	if len(mins) == 0 {
		firstH := (minOpen + 59) / 60
		lastH := maxClose / 60
		for h := firstH; h <= lastH; h++ {
			m := h * 60
			if m >= minOpen && m <= maxClose {
				mins = appendUniqueMin(mins, m)
			}
		}
		mins = appendUniqueMin(mins, minOpen)
		mins = appendUniqueMin(mins, maxClose)
	}
	// Insertion sort ascending (no stdlib sort / no map for TinyGo/WASM).
	for i := 1; i < len(mins); i++ {
		for j := i; j > 0 && mins[j-1] > mins[j]; j-- {
			mins[j-1], mins[j] = mins[j], mins[j-1]
		}
	}
	return mins
}

func (w *WeekGrid) buildHourLabels(minOpen, maxClose int) []*Element {
	totalMin := maxClose - minOpen
	if totalMin <= 0 {
		return nil
	}
	mins := w.guideMinutes(minOpen, maxClose)
	mins = appendUniqueMin(mins, minOpen)
	mins = appendUniqueMin(mins, maxClose)
	for i := 1; i < len(mins); i++ {
		for j := i; j > 0 && mins[j-1] > mins[j]; j-- {
			mins[j-1], mins[j] = mins[j], mins[j-1]
		}
	}
	out := make([]*Element, 0, len(mins))
	for _, m := range mins {
		pct := float64(m-minOpen) * 100.0 / float64(totalMin)
		lbl := Div().Set(clsHourLbl.AsAttr()).
			Text(time.FormatMinutes(m)).
			StyleProp("position", "absolute").
			StyleProp("left", "0").
			StyleProp("right", "8px").
			StyleProp("text-align", "right").
			StyleProp("font-variant-numeric", "tabular-nums").
			StyleProp("line-height", "1").
			StyleProp("top", fmt.Sprintf("%.2f%%", pct)).
			StyleProp("transform", "translateY(-50%)")
		out = append(out, lbl)
	}
	return out
}

func (w *WeekGrid) buildColumns(minOpen, maxClose int) []*Element {
	totalMin := maxClose - minOpen
	guides := w.guideMinutes(minOpen, maxClose)
	out := make([]*Element, 0, len(w.Days)+len(guides))

	// Build working copy of bands including any in-flight drag preview.
	bands := w.workingBands()

	for i, d := range w.Days {
		col := Div().Set(clsCol.AsAttr()).
			Attr("data-day", fmt.Convert(d.Weekday).String()). // the test driver draws on a day by its weekday
			StyleProp("position", "relative").
			StyleProp("height", "100%")
		if i == 0 {
			col.StyleProp("border-inline-start", "none")
		}

		if d.CloseMin < maxClose {
			topPct := float64(d.CloseMin-minOpen) * 100.0 / float64(totalMin)
			col.Child(Div().Set(clsClosed.AsAttr()).
				StyleProp("position", "absolute").
				StyleProp("left", "0").
				StyleProp("right", "0").
				StyleProp("top", fmt.Sprintf("%.2f%%", topPct)).
				StyleProp("bottom", "0").
				StyleProp("pointer-events", "none"))
		}

		var dayBands []Band
		for _, b := range bands {
			if b.Day == d.Weekday {
				dayBands = append(dayBands, b)
			}
		}
		lanes := LayoutDay(dayBands)
		for idx, b := range dayBands {
			ln := lanes[idx]
			col.Child(w.renderBand(b, d, ln, minOpen, maxClose, totalMin))
		}
		out = append(out, col)
	}

	// Horizontal guide lines spanning the entire week ONLY at band start/end hours
	// (including non-exact minutes like 08:30 or 17:30), sitting behind opaque bands.
	for _, m := range guides {
		pct := float64(m-minOpen) * 100.0 / float64(totalMin)
		out = append(out, Div().Set(clsGuide.AsAttr()).
			Attr("data-guide-min", fmt.Convert(m).String()).
			StyleProp("position", "absolute").
			StyleProp("left", "0").
			StyleProp("right", "0").
			StyleProp("top", fmt.Sprintf("%.2f%%", pct)).
			StyleProp("height", "0").
			StyleProp("pointer-events", "none").
			StyleProp("z-index", "1"))
	}
	return out
}

func (w *WeekGrid) renderBand(b Band, d Day, ln Lane, minOpen, maxClose, totalMin int) *Element {
	band := b
	topPct := float64(band.StartMin-minOpen) * 100.0 / float64(totalMin)
	heightPct := float64(band.EndMin-band.StartMin) * 100.0 / float64(totalMin)
	if heightPct < 2 {
		heightPct = 2
	}
	laneW := 100.0 / float64(ln.Count)
	leftPct := float64(ln.Index) * laneW

	cls := clsBand
	if band.Conflict {
		cls = clsBandBad
	}
	title := d.Label + " " + time.FormatMinutes(band.StartMin) + "–" + time.FormatMinutes(band.EndMin)
	if band.Label != "" {
		title = band.Label + " · " + title
	}

	isSelected := band.ID != "__draft__" && band.ID == w.selectedID
	cursor := "pointer"
	if isSelected && w.moveMode {
		cursor = "grab"
	}

	wrap := Div().Set(clsBandWrap.AsAttr()).
		StyleProp("position", "absolute").
		StyleProp("top", fmt.Sprintf("%.2f%%", topPct)).
		StyleProp("height", fmt.Sprintf("%.2f%%", heightPct)).
		StyleProp("left", fmt.Sprintf("calc(%.2f%% + 2px)", leftPct)).
		StyleProp("width", fmt.Sprintf("calc(%.2f%% - 4px)", laneW)).
		StyleProp("z-index", "2")
	if isSelected {
		wrap.StyleProp("z-index", "3")
	}

	el := Button().Set(cls.AsAttr()).
		Attr("type", "button").
		Attr("data-day", fmt.Convert(band.Day).String()).
		Attr("title", title).
		StyleProp("position", "relative").
		StyleProp("width", "100%").
		StyleProp("height", "100%").
		StyleProp("display", "flex").
		StyleProp("flex-direction", "column").
		StyleProp("align-items", "center").
		StyleProp("justify-content", "center").
		StyleProp("overflow", "visible").
		StyleProp("cursor", cursor).
		StyleProp("padding", "6px 4px").
		StyleProp("gap", "4px")
	if isSelected {
		el.Attr(widget.Selected.Key(), widget.Selected.Value())
	}
	if w.BandButtonName != "" && band.ID != "__draft__" {
		el.Attr("name", w.BandButtonName)
	}

	if isSelected {
		topHandle := Div().Set(clsHandle.AsAttr()).
			StyleProp("position", "absolute").
			StyleProp("top", "-4px").
			StyleProp("left", "20%").
			StyleProp("right", "20%").
			StyleProp("height", "8px").
			StyleProp("cursor", "ns-resize").
			StyleProp("z-index", "4").
			OnPointerDown(func(e Event) {
				e.StopPropagation()
				w.startBandDrag(dragResizeTop, band, band.StartMin, minOpen, maxClose)
			})
		botHandle := Div().Set(clsHandle.AsAttr()).
			StyleProp("position", "absolute").
			StyleProp("bottom", "-4px").
			StyleProp("left", "20%").
			StyleProp("right", "20%").
			StyleProp("height", "8px").
			StyleProp("cursor", "ns-resize").
			StyleProp("z-index", "4").
			OnPointerDown(func(e Event) {
				e.StopPropagation()
				w.startBandDrag(dragResizeBottom, band, band.EndMin, minOpen, maxClose)
			})
		el.Child(topHandle, botHandle)
	}

	centerText := ""
	if band.Label != "" {
		pxH := (band.EndMin - band.StartMin) * 380 / totalMin
		maxChars := (pxH - 16) / 7
		if maxChars < 6 {
			maxChars = 6
		}
		centerText = fmt.Convert(band.Label).Truncate(maxChars).String()
	} else {
		centerText = time.FormatMinutes(band.StartMin) + "–" + time.FormatMinutes(band.EndMin)
	}

	nameLbl := Span().Set(clsBandName.AsAttr()).Text(centerText).
		StyleProp("flex", "1").
		StyleProp("min-height", "0").
		StyleProp("display", "flex").
		StyleProp("align-items", "center").
		StyleProp("justify-content", "center").
		StyleProp("white-space", "nowrap").
		StyleProp("overflow", "hidden").
		StyleProp("max-height", "100%").
		StyleProp("max-width", "100%")
	if w.HorizontalLabels {
		nameLbl.Attr("data-orient", "horizontal").
			StyleProp("font-variant-numeric", "tabular-nums")
	} else {
		nameLbl.Attr("data-orient", "vertical").
			StyleProp("writing-mode", "vertical-rl").
			StyleProp("transform", "rotate(180deg)")
	}
	el.Child(nameLbl)

	if band.ID != "__draft__" {
		el.OnPointerDown(func(e Event) {
			e.StopPropagation()
			if isSelected && w.moveMode {
				w.startBandDrag(dragMove, band, band.StartMin, minOpen, maxClose)
			}
		}).OnClick(func(e Event) {
			e.StopPropagation()
			if w.drag.moved {
				return
			}
			if w.selectedID == band.ID {
				w.selectedID = ""
				w.moveMode = false
				w.repeatOpen = false
				w.repeatDays = nil
			} else {
				w.selectedID = band.ID
				w.moveMode = false
				w.repeatOpen = false
				w.repeatDays = nil
			}
			w.repaintAll(minOpen, maxClose)
		})
	}
	return wrap.Child(el)
}

func (w *WeekGrid) startBandDrag(kind dragKind, b Band, anchor, minOpen, maxClose int) {
	w.drag = dragState{
		kind:      kind,
		bandID:    b.ID,
		day:       b.Day,
		anchorMin: anchor,
		origDay:   b.Day,
		origStart: b.StartMin,
		origEnd:   b.EndMin,
		startMin:  b.StartMin,
		endMin:    b.EndMin,
	}
	w.repaintFloat(minOpen, maxClose)
}

func (w *WeekGrid) pointerDayMin(e Event, minOpen, maxClose int) (Day, int, bool) {
	if len(w.Days) == 0 {
		return Day{}, 0, false
	}
	rx, ry := e.RelativePosition()
	if rx < 0 || ry < 0 || rx >= 1 || ry > 1 {
		return Day{}, 0, false
	}
	idx := int(rx * float64(len(w.Days)))
	if idx >= len(w.Days) {
		idx = len(w.Days) - 1
	}
	d := w.Days[idx]
	raw := minOpen + int(ry*float64(maxClose-minOpen))
	m := SnapMin(raw, w.step())
	if m < d.OpenMin {
		m = d.OpenMin
	}
	if m > d.CloseMin {
		m = d.CloseMin
	}
	return d, m, true
}

func (w *WeekGrid) onCanvasDown(e Event, minOpen, maxClose int) {
	if w.drag.kind != dragNone {
		return
	}
	// Clicking empty space while a band is selected dismisses the selection cleanly.
	if w.selectedID != "" {
		w.selectedID = ""
		w.moveMode = false
		w.repeatOpen = false
		w.repeatDays = nil
		w.repaintAll(minOpen, maxClose)
		return
	}
	d, m, ok := w.pointerDayMin(e, minOpen, maxClose)
	if !ok || m >= d.CloseMin {
		return
	}
	dur := w.defaultDuration()
	start := m
	end := start + dur
	if end > d.CloseMin {
		end = d.CloseMin
		start = end - dur
		if start < d.OpenMin {
			start = d.OpenMin
		}
	}
	if end <= start {
		return
	}
	w.drag = dragState{
		kind:      dragCreate,
		day:       d.Weekday,
		anchorMin: m,
		startMin:  start,
		endMin:    end,
	}
	w.repaintAll(minOpen, maxClose)
}

func (w *WeekGrid) onCanvasMove(e Event, minOpen, maxClose int) {
	if w.drag.kind == dragNone {
		return
	}
	d, m, ok := w.pointerDayMin(e, minOpen, maxClose)
	if !ok {
		return
	}
	st := w.step()
	changed := false
	switch w.drag.kind {
	case dragCreate:
		cd, ok := w.dayAt(w.drag.day)
		if !ok {
			return
		}
		if m != w.drag.anchorMin {
			a, b := w.drag.anchorMin, m
			if a > b {
				a, b = b, a
			}
			if b <= a {
				b = a + st
			}
			if b > cd.CloseMin {
				b = cd.CloseMin
			}
			if a >= b {
				a = b - st
			}
			if a != w.drag.startMin || b != w.drag.endMin {
				w.drag.moved = true
				w.drag.startMin, w.drag.endMin = a, b
				changed = true
			}
		}
	case dragResizeTop:
		cd, ok := w.dayAt(w.drag.day)
		if !ok {
			return
		}
		ns := m
		if ns < cd.OpenMin {
			ns = cd.OpenMin
		}
		if ns > w.drag.endMin-st {
			ns = w.drag.endMin - st
		}
		if ns != w.drag.startMin {
			w.drag.moved = true
			w.drag.startMin = ns
			changed = true
		}
	case dragResizeBottom:
		cd, ok := w.dayAt(w.drag.day)
		if !ok {
			return
		}
		ne := m
		if ne > cd.CloseMin {
			ne = cd.CloseMin
		}
		if ne < w.drag.startMin+st {
			ne = w.drag.startMin + st
		}
		if ne != w.drag.endMin {
			w.drag.moved = true
			w.drag.endMin = ne
			changed = true
		}
	case dragMove:
		dur := w.drag.origEnd - w.drag.origStart
		ns := m
		if ns+dur > d.CloseMin {
			ns = d.CloseMin - dur
		}
		if ns < d.OpenMin {
			ns = d.OpenMin
		}
		ne := ns + dur
		if ne > d.CloseMin {
			ne = d.CloseMin
		}
		if d.Weekday != w.drag.day || ns != w.drag.startMin {
			w.drag.moved = true
			w.drag.day = d.Weekday
			w.drag.startMin = ns
			w.drag.endMin = ne
			changed = true
		}
	}
	// Only repaint when a 30-min snapped step actually changed — zero per-pixel DOM thrashing.
	if changed {
		w.repaintAll(minOpen, maxClose)
	}
}

func (w *WeekGrid) onCanvasUp(_ Event, minOpen, maxClose int) {
	if w.drag.kind == dragNone {
		return
	}
	w.finishDrag(minOpen, maxClose)
}

func (w *WeekGrid) finishDrag(minOpen, maxClose int) {
	d := w.drag
	w.drag = dragState{}
	w.moveMode = false
	w.repaintAll(minOpen, maxClose)

	switch d.kind {
	case dragCreate:
		if w.OnCreate != nil && d.endMin > d.startMin {
			w.OnCreate(d.day, d.startMin, d.endMin)
		}
	case dragMove, dragResizeTop, dragResizeBottom:
		if d.moved && w.OnChange != nil && (d.day != d.origDay || d.startMin != d.origStart || d.endMin != d.origEnd) {
			w.OnChange(d.bandID, d.day, d.startMin, d.endMin)
		}
	}
}

func (w *WeekGrid) repaintAll(minOpen, maxClose int) {
	if w.hoursNodes != nil {
		w.hoursNodes.Set(w.buildHourLabels(minOpen, maxClose))
	}
	if w.canvasNodes != nil {
		w.canvasNodes.Set(w.buildColumns(minOpen, maxClose))
	}
	w.repaintFloat(minOpen, maxClose)
}

func (w *WeekGrid) repaintFloat(minOpen, maxClose int) {
	if w.floatNodes != nil {
		w.floatNodes.Set(w.buildFloatOverlay(minOpen, maxClose))
	}
}

// SnapMin snaps minutes to the nearest multiple of step.
func SnapMin(min, step int) int {
	if step <= 0 {
		step = 30
	}
	rem := min % step
	if rem*2 >= step {
		return min + (step - rem)
	}
	return min - rem
}

// Lane is the horizontal slot (Index of Count) assigned to a band within its day column.
type Lane struct {
	Index int
	Count int
}

// LayoutDay assigns side-by-side lanes to overlapping bands in one day column.
// Non-overlapping bands get Count=1 (full column width); overlapping bands split
// the column into equal lanes so every band remains visible and clickable.
func LayoutDay(bands []Band) []Lane {
	n := len(bands)
	out := make([]Lane, n)
	if n == 0 {
		return out
	}
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	for i := 1; i < n; i++ {
		for j := i; j > 0; j-- {
			a, b := bands[order[j-1]], bands[order[j]]
			if a.StartMin > b.StartMin || (a.StartMin == b.StartMin && a.EndMin < b.EndMin) {
				order[j-1], order[j] = order[j], order[j-1]
			} else {
				break
			}
		}
	}
	for start := 0; start < n; {
		clusterEnd := bands[order[start]].EndMin
		end := start + 1
		for end < n && bands[order[end]].StartMin < clusterEnd {
			if bands[order[end]].EndMin > clusterEnd {
				clusterEnd = bands[order[end]].EndMin
			}
			end++
		}
		var laneEnds []int
		for k := start; k < end; k++ {
			b := bands[order[k]]
			slot := -1
			for l, le := range laneEnds {
				if le <= b.StartMin {
					slot = l
					laneEnds[l] = b.EndMin
					break
				}
			}
			if slot == -1 {
				slot = len(laneEnds)
				laneEnds = append(laneEnds, b.EndMin)
			}
			out[order[k]].Index = slot
		}
		for k := start; k < end; k++ {
			out[order[k]].Count = len(laneEnds)
		}
		start = end
	}
	return out
}
