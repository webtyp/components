// Package weekgrid is a pure weekly time-band grid component: open weekdays in
// columns, establishment opening hours on the vertical axis, and direct pointer
// gestures to create, move, resize, or tap time bands.
//
// It knows nothing about router, orm, or domain modules: the host supplies Days
// and Bands, and persists changes in OnCreate, OnChange, and OnTap.
package weekgrid

import (
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/time"
	"webtyp.com/widget"
)

// NameWeekGrid is the widget identity.
const NameWeekGrid = widget.Name("weekgrid")

const (
	PartCorner   = widget.Part("corner")
	PartDays     = widget.Part("days")
	PartDayHead  = widget.Part("day-head")
	PartHours    = widget.Part("hours")
	PartHourLbl  = widget.Part("hour-lbl")
	PartCanvas   = widget.Part("canvas")
	PartCol      = widget.Part("col")
	PartClosed   = widget.Part("closed")
	PartBand     = widget.Part("band")
	PartBandBad  = widget.Part("band-bad")
	PartBandTime = widget.Part("band-time")
	PartBandName = widget.Part("band-name")
	PartHandle   = widget.Part("handle")
	PartRange    = widget.Part("range")
)

var (
	clsRoot     = NameWeekGrid.Root()
	clsCorner   = NameWeekGrid.Class(PartCorner)
	clsDays     = NameWeekGrid.Class(PartDays)
	clsDayHead  = NameWeekGrid.Class(PartDayHead)
	clsHours    = NameWeekGrid.Class(PartHours)
	clsHourLbl  = NameWeekGrid.Class(PartHourLbl)
	clsCanvas   = NameWeekGrid.Class(PartCanvas)
	// ClsCanvas is the interactive time-band canvas class for user stories and tests.
	ClsCanvas   = clsCanvas
	clsCol      = NameWeekGrid.Class(PartCol)
	clsClosed   = NameWeekGrid.Class(PartClosed)
	clsBand     = NameWeekGrid.Class(PartBand)
	// ClsBand is the scheduled band button class for user stories and tests.
	ClsBand     = clsBand
	clsBandBad  = NameWeekGrid.Class(PartBandBad)
	clsBandTime = NameWeekGrid.Class(PartBandTime)
	clsBandName = NameWeekGrid.Class(PartBandName)
	clsHandle   = NameWeekGrid.Class(PartHandle)
	clsRange    = NameWeekGrid.Class(PartRange)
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

// WeekGrid renders a weekly hour-band grid with direct drag gestures.
type WeekGrid struct {
	Element

	Days           []Day
	Bands          []Band
	StepMin        int    // snap step in minutes (defaults to 30)
	BandButtonName string // optional stable name attr on each band button for stories/tests

	OnCreate func(day, startMin, endMin int)
	OnChange func(id string, day, startMin, endMin int)
	OnTap    func(band Band)

	drag        dragState
	canvasNodes *SignalNodes
	rangeText   *SignalString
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

// Render builds the weekly grid: header row, left hour rail, and interactive day columns.
func (w *WeekGrid) Render() *Element {
	if len(w.Days) == 0 {
		return Div().Set(clsRoot.AsAttr())
	}
	minOpen, maxClose := w.windowBounds()
	totalMin := maxClose - minOpen

	w.rangeText = NewString("")
	rangeBar := Div().Set(clsRange.AsAttr()).BindText(w.rangeText)

	daysHdr := Div().Set(clsDays.AsAttr()).
		StyleProp("display", "grid").
		StyleProp("grid-template-columns", fmt.Sprintf("repeat(%d, minmax(0, 1fr))", len(w.Days)))
	for _, d := range w.Days {
		daysHdr.Child(Div().Set(clsDayHead.AsAttr()).Text(d.Label))
	}

	hoursRail := Div().Set(clsHours.AsAttr()).
		StyleProp("position", "relative").
		StyleProp("height", "380px")
	firstH := (minOpen + 59) / 60
	lastH := maxClose / 60
	for h := firstH; h <= lastH; h++ {
		m := h * 60
		if m < minOpen || m > maxClose {
			continue
		}
		pct := float64(m-minOpen) * 100.0 / float64(totalMin)
		lbl := Div().Set(clsHourLbl.AsAttr()).
			Text(time.FormatMinutes(m)).
			StyleProp("position", "absolute").
			StyleProp("left", "0").
			StyleProp("right", "4px").
			StyleProp("text-align", "right")
		switch m {
		case minOpen:
			lbl.StyleProp("top", "2px")
		case maxClose:
			lbl.StyleProp("bottom", "2px")
		default:
			lbl.StyleProp("top", fmt.Sprintf("%.2f%%", pct)).
				StyleProp("transform", "translateY(-50%)")
		}
		hoursRail.Child(lbl)
	}

	w.canvasNodes = NewNodes(w.buildColumns(minOpen, maxClose)...)
	canvas := Div().Set(clsCanvas.AsAttr()).
		StyleProp("position", "relative").
		StyleProp("height", "380px").
		StyleProp("display", "grid").
		StyleProp("grid-template-columns", fmt.Sprintf("repeat(%d, minmax(0, 1fr))", len(w.Days))).
		StyleProp("touch-action", "none").
		StyleProp("cursor", "crosshair").
		BindChildren(w.canvasNodes).
		OnPointerDown(func(e Event) { w.onCanvasDown(e, minOpen, maxClose) }).
		OnPointerMove(func(e Event) { w.onCanvasMove(e, minOpen, maxClose) }).
		OnPointerUp(func(e Event) { w.onCanvasUp(e, minOpen, maxClose) }).
		OnPointerLeave(func(e Event) {
			if w.drag.kind != dragNone {
				w.finishDrag(minOpen, maxClose)
			}
		})

	grid := Div().Set(clsRoot.AsAttr()).
		StyleProp("display", "grid").
		StyleProp("grid-template-columns", "36px minmax(0, 1fr)").
		StyleProp("grid-template-rows", "24px minmax(0, 1fr)").
		StyleProp("overflow", "hidden").
		StyleProp("user-select", "none").
		Child(
			Div().Set(clsCorner.AsAttr()),
			daysHdr,
			hoursRail,
			canvas,
		)

	return Div().Child(rangeBar, grid)
}

func (w *WeekGrid) buildColumns(minOpen, maxClose int) []*Element {
	totalMin := maxClose - minOpen
	hourPct := 60.0 * 100.0 / float64(totalMin)
	out := make([]*Element, 0, len(w.Days))

	// Build working copy of bands including any in-flight drag preview.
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

	for _, d := range w.Days {
		col := Div().Set(clsCol.AsAttr()).
			StyleProp("position", "relative").
			StyleProp("height", "100%").
			StyleProp("background-image", "linear-gradient(to bottom, var(--color-outline) 1px, transparent 1px)").
			StyleProp("background-size", fmt.Sprintf("100%% %.4f%%", hourPct))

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
		for i, b := range dayBands {
			ln := lanes[i]
			col.Child(w.renderBand(b, d, ln, minOpen, totalMin))
		}
		out = append(out, col)
	}
	return out
}

func (w *WeekGrid) renderBand(b Band, d Day, ln Lane, minOpen, totalMin int) *Element {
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

	isDraggingThis := w.drag.kind != dragNone && w.drag.moved &&
		(w.drag.bandID == band.ID || (w.drag.kind == dragCreate && band.ID == "__draft__"))

	el := Button().Set(cls.AsAttr()).
		Attr("type", "button").
		Attr("data-day", fmt.Convert(band.Day).String()).
		Attr("title", title).
		StyleProp("position", "absolute").
		StyleProp("top", fmt.Sprintf("%.2f%%", topPct)).
		StyleProp("height", fmt.Sprintf("%.2f%%", heightPct)).
		StyleProp("left", fmt.Sprintf("calc(%.2f%% + 1px)", leftPct)).
		StyleProp("width", fmt.Sprintf("calc(%.2f%% - 2px)", laneW)).
		StyleProp("display", "flex").
		StyleProp("flex-direction", "column").
		StyleProp("align-items", "center").
		StyleProp("justify-content", "center").
		StyleProp("overflow", "hidden").
		StyleProp("cursor", "grab").
		StyleProp("padding", "6px 2px").
		StyleProp("gap", "4px").
		StyleProp("z-index", "2")
	if w.BandButtonName != "" && band.ID != "__draft__" {
		el.Attr("name", w.BandButtonName)
	}

	topHandle := Div().Set(clsHandle.AsAttr()).
		StyleProp("position", "absolute").StyleProp("top", "0").StyleProp("left", "0").StyleProp("right", "0").StyleProp("height", "7px").StyleProp("cursor", "ns-resize").
		OnPointerDown(func(e Event) {
			e.StopPropagation()
			w.startBandDrag(dragResizeTop, band, band.StartMin)
		})
	botHandle := Div().Set(clsHandle.AsAttr()).
		StyleProp("position", "absolute").StyleProp("bottom", "0").StyleProp("left", "0").StyleProp("right", "0").StyleProp("height", "7px").StyleProp("cursor", "ns-resize").
		OnPointerDown(func(e Event) {
			e.StopPropagation()
			w.startBandDrag(dragResizeBottom, band, band.EndMin)
		})

	el.Child(topHandle)

	if isDraggingThis {
		el.StyleProp("justify-content", "space-between")
		el.Child(Span().Set(clsBandTime.AsAttr()).Text(time.FormatMinutes(band.StartMin)).
			StyleProp("flex", "none").StyleProp("font-size", "8px").StyleProp("line-height", "1").StyleProp("white-space", "nowrap"))
	}

	centerText := ""
	if band.Label != "" {
		// Presupuesto de caracteres proporcional al alto del bloque (380px / totalMin), con margen arriba y abajo.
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
		StyleProp("writing-mode", "vertical-rl").
		StyleProp("transform", "rotate(180deg)").
		StyleProp("white-space", "nowrap").
		StyleProp("overflow", "hidden").
		StyleProp("max-height", "100%")
	el.Child(nameLbl)

	if isDraggingThis {
		el.Child(Span().Set(clsBandTime.AsAttr()).Text(time.FormatMinutes(band.EndMin)).
			StyleProp("flex", "none").StyleProp("font-size", "8px").StyleProp("line-height", "1").StyleProp("white-space", "nowrap"))
	}

	el.Child(botHandle)

	if band.ID != "__draft__" {
		el.OnPointerDown(func(e Event) {
			e.StopPropagation()
			w.startBandDrag(dragMove, band, band.StartMin)
		}).OnClick(func(e Event) {
			e.StopPropagation()
			if !w.drag.moved && w.OnTap != nil {
				w.OnTap(band)
			}
		})
	}
	return el
}

func (w *WeekGrid) startBandDrag(kind dragKind, b Band, anchor int) {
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
	d, m, ok := w.pointerDayMin(e, minOpen, maxClose)
	if !ok || m >= d.CloseMin {
		return
	}
	st := w.step()
	end := m + st*2
	if end > d.CloseMin {
		end = d.CloseMin
	}
	if end <= m {
		return
	}
	w.drag = dragState{
		kind:      dragCreate,
		day:       d.Weekday,
		anchorMin: m,
		startMin:  m,
		endMin:    end,
		moved:     true,
	}
	w.setRangePreview(d.Label, m, end)
	w.repaint(minOpen, maxClose)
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
	switch w.drag.kind {
	case dragCreate:
		cd, ok := w.dayAt(w.drag.day)
		if !ok {
			return
		}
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
		w.drag.startMin, w.drag.endMin = a, b
		w.setRangePreview(cd.Label, a, b)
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
			w.setRangePreview(cd.Label, ns, w.drag.endMin)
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
			w.setRangePreview(cd.Label, w.drag.startMin, ne)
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
			w.setRangePreview(d.Label, ns, ne)
		}
	}
	w.repaint(minOpen, maxClose)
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
	if w.rangeText != nil {
		w.rangeText.Set("")
	}
	w.repaint(minOpen, maxClose)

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

func (w *WeekGrid) setRangePreview(dayLabel string, startMin, endMin int) {
	if w.rangeText != nil {
		w.rangeText.Set(dayLabel + " · " + time.FormatMinutes(startMin) + "–" + time.FormatMinutes(endMin))
	}
}

func (w *WeekGrid) repaint(minOpen, maxClose int) {
	if w.canvasNodes != nil {
		w.canvasNodes.Set(w.buildColumns(minOpen, maxClose))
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

// LayoutDay assigns side-by-side lanes to overlapping bands in a single day.
// Non-overlapping bands (e.g. 08:00–10:30 and 10:30–13:00) each take Count=1 (full width).
func LayoutDay(bands []Band) []Lane {
	n := len(bands)
	out := make([]Lane, n)
	if n == 0 {
		return out
	}
	// Build sorted index order by StartMin, then EndMin (insertion sort — no stdlib sort needed).
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	for i := 1; i < n; i++ {
		key := order[i]
		j := i - 1
		for j >= 0 && (bands[order[j]].StartMin > bands[key].StartMin ||
			(bands[order[j]].StartMin == bands[key].StartMin && bands[order[j]].EndMin > bands[key].EndMin)) {
			order[j+1] = order[j]
			j--
		}
		order[j+1] = key
	}

	var cluster []int
	clusterEnd := -1
	flush := func() {
		if len(cluster) == 0 {
			return
		}
		var colEnds []int
		for _, idx := range cluster {
			placed := -1
			for c := range colEnds {
				if colEnds[c] <= bands[idx].StartMin {
					placed = c
					break
				}
			}
			if placed == -1 {
				placed = len(colEnds)
				colEnds = append(colEnds, bands[idx].EndMin)
			} else {
				colEnds[placed] = bands[idx].EndMin
			}
			out[idx].Index = placed
		}
		for _, idx := range cluster {
			out[idx].Count = len(colEnds)
		}
		cluster = cluster[:0]
	}

	for _, idx := range order {
		if len(cluster) > 0 && bands[idx].StartMin >= clusterEnd {
			flush()
		}
		cluster = append(cluster, idx)
		if bands[idx].EndMin > clusterEnd {
			clusterEnd = bands[idx].EndMin
		}
	}
	flush()
	return out
}
