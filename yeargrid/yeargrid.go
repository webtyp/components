// Package yeargrid is a pure annual calendar matrix component: 12 rows (months
// Jan..Dec) × 31 columns (days 1..31) in a single compact view. Non-existent
// dates (such as Feb 30 or Apr 31) render disabled; marked dates carry a typed
// MarkKind (holiday or closure) and tooltip; clicking any valid day invokes
// OnSelectDay(year, month, day).
package yeargrid

import (
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// NameYearGrid is the widget identity.
const NameYearGrid = widget.Name("yeargrid")

// Stable button names for user stories and automated tests.
const (
	ButtonPrevYear = "yg-prev-year"
	ButtonNextYear = "yg-next-year"
)

// ButtonDay returns the stable button name for one month/day cell (e.g. "yg-05-01").
func ButtonDay(month, day int) string {
	return fmt.Sprintf("yg-%02d-%02d", month, day)
}

const (
	PartHeader      = widget.Part("header")
	PartNavBtn      = widget.Part("nav-btn")
	PartYear        = widget.Part("year")
	PartScroll      = widget.Part("scroll")
	PartTable       = widget.Part("table")
	PartCorner      = widget.Part("corner")
	PartDayHead     = widget.Part("day-head")
	PartMonth       = widget.Part("month")
	PartCell        = widget.Part("cell")
	PartCellInvalid = widget.Part("cell-invalid")
	PartCellHoliday = widget.Part("cell-holiday")
	PartCellClosure = widget.Part("cell-closure")
	PartTodayDot    = widget.Part("today-dot")
)

var (
	clsRoot        = NameYearGrid.Root()
	clsHeader      = NameYearGrid.Class(PartHeader)
	clsNavBtn      = NameYearGrid.Class(PartNavBtn)
	clsYear        = NameYearGrid.Class(PartYear)
	clsScroll      = NameYearGrid.Class(PartScroll)
	clsTable       = NameYearGrid.Class(PartTable)
	clsCorner      = NameYearGrid.Class(PartCorner)
	clsDayHead     = NameYearGrid.Class(PartDayHead)
	clsMonth       = NameYearGrid.Class(PartMonth)
	clsCell        = NameYearGrid.Class(PartCell)
	clsCellInvalid = NameYearGrid.Class(PartCellInvalid)
	clsCellHoliday = NameYearGrid.Class(PartCellHoliday)
	clsCellClosure = NameYearGrid.Class(PartCellClosure)
	clsTodayDot    = NameYearGrid.Class(PartTodayDot)
)

// MarkKind distinguishes the visual role of a marked day in YearGrid.
type MarkKind uint8

const (
	KindNone MarkKind = iota
	KindHoliday
	KindClosure
)

// DayMark highlights one calendar date in the annual matrix.
type DayMark struct {
	Month int      // 1..12
	Day   int      // 1..31
	Label string   // tooltip and accessible label (e.g. "Labour Day")
	Kind  MarkKind // KindHoliday or KindClosure
}

var defaultMonthKeys = [12]string{
	"Jan", "Feb", "Mar", "Apr", "May", "Jun",
	"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
}

// YearGrid renders a 12×31 annual date matrix with year navigation and
// clickable day cells.
type YearGrid struct {
	Element

	Year         int
	TodayYear    int // optional: highlights today's cell with widget.Current outline
	TodayMonth   int // 1..12
	TodayDay     int // 1..31
	MonthLabels  []string // optional 12 short labels; defaults to translated Jan..Dec
	Marks        []DayMark
	OnSelectDay  func(year, month, day int)
	OnYearChange func(year int)
}

func (y *YearGrid) WidgetName() widget.Name { return NameYearGrid }
func (y *YearGrid) WidgetKind() widget.Kind { return widget.Grid }

func (y *YearGrid) year() int {
	if y.Year <= 0 {
		return 2026
	}
	return y.Year
}

func (y *YearGrid) monthLabel(m int) string {
	if len(y.MonthLabels) == 12 {
		return y.MonthLabels[m-1]
	}
	return lang.Translate(defaultMonthKeys[m-1]).String()
}

func (y *YearGrid) markAt(month, day int) (DayMark, bool) {
	for _, mk := range y.Marks {
		if mk.Month == month && mk.Day == day {
			return mk, true
		}
	}
	return DayMark{}, false
}

// DaysInMonth returns the number of days in month (1..12) of year, handling leap years.
func DaysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if (year%4 == 0 && year%100 != 0) || year%400 == 0 {
			return 29
		}
		return 28
	default:
		return 0
	}
}

func (y *YearGrid) Render() *Element {
	yr := y.year()

	prevBtn := Button().Set(clsNavBtn.AsAttr()).
		Attr("type", "button").
		Attr("name", ButtonPrevYear).
		Attr("aria-label", lang.Translate("Previous").String()).
		Text("‹").
		OnClick(func(e Event) {
			if y.OnYearChange != nil {
				y.OnYearChange(yr - 1)
			}
		})
	nextBtn := Button().Set(clsNavBtn.AsAttr()).
		Attr("type", "button").
		Attr("name", ButtonNextYear).
		Attr("aria-label", lang.Translate("Next").String()).
		Text("›").
		OnClick(func(e Event) {
			if y.OnYearChange != nil {
				y.OnYearChange(yr + 1)
			}
		})
	header := Div().Set(clsHeader.AsAttr()).
		Child(prevBtn, Span().Set(clsYear.AsAttr()).Text(fmt.Sprint(yr)), nextBtn)

	table := Div().Set(clsTable.AsAttr()).
		StyleProp("display", "grid").
		StyleProp("grid-template-columns", "52px repeat(31, minmax(28px, 1fr))").
		StyleProp("width", "max-content").
		StyleProp("min-width", "100%")

	table.Child(Div().Set(clsCorner.AsAttr()).
		StyleProp("position", "sticky").
		StyleProp("left", "0").
		StyleProp("z-index", "2"))
	for d := 1; d <= 31; d++ {
		dh := Div().Set(clsDayHead.AsAttr()).Text(fmt.Sprint(d))
		if yr == y.TodayYear && d == y.TodayDay {
			dh.Attr(widget.Current.Key(), widget.Current.Value())
		}
		table.Child(dh)
	}

	for m := 1; m <= 12; m++ {
		mLbl := y.monthLabel(m)
		mh := Div().Set(clsMonth.AsAttr()).
			StyleProp("position", "sticky").
			StyleProp("left", "0").
			StyleProp("z-index", "2").
			Text(mLbl)
		if yr == y.TodayYear && m == y.TodayMonth {
			mh.Attr(widget.Current.Key(), widget.Current.Value())
		}
		table.Child(mh)
		dim := DaysInMonth(yr, m)
		for d := 1; d <= 31; d++ {
			if d > dim {
				table.Child(Div().Set(clsCellInvalid.AsAttr()).Attr("aria-hidden", "true"))
				continue
			}
			monthCopy, dayCopy := m, d
			cls := clsCell.String()
			title := fmt.Sprintf("%02d %s %d", d, mLbl, yr)
			isToday := yr == y.TodayYear && m == y.TodayMonth && d == y.TodayDay
			if isToday {
				title += " · " + lang.Translate("Today").String()
			}
			if mk, ok := y.markAt(m, d); ok {
				switch mk.Kind {
				case KindHoliday:
					cls += " " + clsCellHoliday.String()
				case KindClosure:
					cls += " " + clsCellClosure.String()
				}
				if mk.Label != "" {
					title += " · " + mk.Label
				}
			}
			cell := Button().Class(cls).
				Attr("type", "button").
				Attr("name", ButtonDay(m, d)).
				Attr("title", title).
				Attr("aria-label", title).
				Text(fmt.Sprint(d)).
				OnClick(func(e Event) {
					if y.OnSelectDay != nil {
						y.OnSelectDay(yr, monthCopy, dayCopy)
					}
				})
			if isToday {
				cell.Attr(widget.Current.Key(), widget.Current.Value()).
					StyleProp("position", "relative").
					Child(Span().Set(clsTodayDot.AsAttr()).
						Attr("aria-hidden", "true").
						StyleProp("position", "absolute").
						StyleProp("bottom", "0").
						StyleProp("left", "50%").
						StyleProp("transform", "translateX(-50%)").
						StyleProp("line-height", "0.6").
						Text("•"))
			}
			table.Child(cell)
		}
	}

	scroll := Div().Set(clsScroll.AsAttr()).
		StyleProp("overflow-x", "auto").
		Child(table)

	return Div().Set(clsRoot.AsAttr()).Child(header, scroll)
}
