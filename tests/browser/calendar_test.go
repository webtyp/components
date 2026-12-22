package browser_test

import (
	"testing"
	"time"

	"webtyp.com/apptest"
	"webtyp.com/components/calendarslider"
	"webtyp.com/components/scheduleeditor"
	"webtyp.com/widget"
)

func calendarPart(page *apptest.Session, p widget.Part) *apptest.Element {
	return page.Find(calendarslider.NameCalendarSlider.Class(p))
}

func month(page *apptest.Session, m string) *apptest.Element {
	return calendarPart(page, calendarslider.PartMonth).WithAttr("data-month", m)
}

func day(page *apptest.Session, date string) *apptest.Element {
	return calendarPart(page, calendarslider.PartDay).WithAttr("data-date", date)
}

func dayButton(page *apptest.Session, date string) *apptest.Element {
	return day(page, date).Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartDayButton))
}

// onlyCurrent says that, among the month cards of root, only want carries the current state: the one month on screen.
func onlyCurrent(page *apptest.Session, want string, all ...string) {
	for _, m := range all {
		if m == want {
			month(page, m).ExpectState(widget.Current)
		} else {
			month(page, m).ExpectNotState(widget.Current)
		}
	}
}

func TestCalendarSlider(t *testing.T) {
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-CALENDAR-01", Says: "pressing a bookable day selects it and tells select and filter; a day without occupation has no button",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "calendarslider")
				if got := page.CallPageFunction("meterFill", "2026-08-11"); got != "60%" {
					t.Fatalf("--meter-fill = %q, want 60%%", got)
				}
				dayButton(page, "2026-08-11").Click()
				expectTold(t, page, "select:2026-08-11", "filter:2026-08-11")
				if got := page.CallPageFunction("calSelected", ""); got != "2026-08-11" {
					t.Fatalf("Selected = %q", got)
				}
				day(page, "2026-08-11").ExpectState(widget.Selected)
				dayButton(page, "2026-08-01").ExpectCount(0) // a Saturday without occupation offers nothing to press
				day(page, "2026-08-01").Click()
				expectTold(t, page)
			},
		},
		apptest.SiteStory{
			ID: "H-CALENDAR-02", Says: "every month is on the page and named, none is unmounted",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "calendarslider-empty")
				for _, m := range []string{"2026-08", "2026-09", "2026-10"} {
					month(page, m).ExpectCount(1)
				}
				month(page, "2026-08").Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartMonthName)).WithText("August 2026").ExpectCount(1)
				month(page, "2026-10").Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartMonthName)).WithText("October 2026").ExpectCount(1)
			},
		},
		apptest.SiteStory{
			ID: "H-CALENDAR-03", Says: "the arrows are buttons, the first and last month wrap, and navigating never touches the page's hash",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "calendarslider-empty")
				before := page.CallPageFunction("hash", "")
				for _, m := range []string{"2026-08", "2026-09", "2026-10"} {
					month(page, m).Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartPrev)).ExpectCount(1)
					month(page, m).Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartNext)).ExpectCount(1)
				}
				month(page, "2026-08").Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartNext)).Click()
				if after := page.CallPageFunction("hash", ""); after != before {
					t.Fatalf("navigating changed location.hash from %q to %q", before, after)
				}
				for _, m := range []string{"2026-08", "2026-09", "2026-10"} {
					month(page, m).ExpectCount(1)
				}
			},
		},
		apptest.SiteStory{
			ID: "H-CALENDAR-04", Says: "a selection written from outside paints the day and survives navigating",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "calendarslider")
				page.CallPageFunction("calSelect", "2026-08-11")
				day(page, "2026-08-11").ExpectState(widget.Selected)
				calendarPart(page, calendarslider.PartNext).Nth(0).Click()
				day(page, "2026-08-11").ExpectState(widget.Selected)
			},
		},
		apptest.SiteStory{
			ID: "H-CALENDAR-05", Says: "only the neighbour month shows when navigating, and the ends wrap to each other",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "calendarslider-empty")
				all := []string{"2026-08", "2026-09", "2026-10"}
				onlyCurrent(page, "2026-08", all...)
				month(page, "2026-08").Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartPrev)).Click()
				onlyCurrent(page, "2026-10", all...) // wrap: August ‹ → October
				month(page, "2026-10").Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartNext)).Click()
				onlyCurrent(page, "2026-08", all...) // wrap: October › → August
				month(page, "2026-08").Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartNext)).Click()
				onlyCurrent(page, "2026-09", all...) // neighbour
			},
		},
		apptest.SiteStory{
			ID: "H-CALENDAR-06", Says: "the chip folds and unfolds the strip, expanded or not",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "calendarslider-empty")
				calendarPart(page, calendarslider.PartStrip).ExpectAttr("data-current", "true")
				calendarPart(page, calendarslider.PartCollapsed).Click()
				calendarPart(page, calendarslider.PartStrip).ExpectNotState(widget.Current)
				calendarPart(page, calendarslider.PartCollapsed).Click()
				calendarPart(page, calendarslider.PartStrip).ExpectState(widget.Current)
			},
		},
		apptest.SiteStory{
			ID: "H-CALENDAR-07", Says: "folding with no day chosen selects today, as pressing today does, and hides the strip",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "calendarslider")
				today := page.CallPageFunction("today", "")
				calendarPart(page, calendarslider.PartCollapsed).Click()
				expectTold(t, page, "select:"+today, "filter:"+today)
				if got := page.CallPageFunction("calSelected", ""); got != today {
					t.Fatalf("Selected = %q, want today %s", got, today)
				}
				calendarPart(page, calendarslider.PartStrip).ExpectNotState(widget.Current)
			},
		},
		apptest.SiteStory{
			ID: "H-CALENDAR-08", Says: "two calendars share a page and each arrow moves its own strip",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "calendarslider-two")
				page.Find(calendarslider.NameCalendarSlider.Root()).ExpectCount(2)
				month(page, "2026-08").ExpectCount(2)
				first := page.Find(calendarslider.NameCalendarSlider.Root()).Nth(0)
				second := page.Find(calendarslider.NameCalendarSlider.Root()).Nth(1)
				first.Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartMonth)).WithAttr("data-month", "2026-08").
					Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartPrev)).Click()
				first.Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartMonth)).WithAttr("data-month", "2026-10").ExpectState(widget.Current)
				second.Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartMonth)).WithAttr("data-month", "2026-08").ExpectState(widget.Current)
			},
		},
		apptest.SiteStory{
			ID: "H-CALENDAR-09", Says: "the arrow keys move the focus day by day inside the week, Home and End go to its ends and there is one tab stop per month",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "calendarslider")
				tabStops := calendarPart(page, calendarslider.PartMonth).WithAttr("data-month", "2026-08").
					Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartDayButton)).WithAttr("tabindex", "0")
				tabStops.ExpectCount(1)
				dayButton(page, "2026-08-11").ExpectAttr("tabindex", "0")
				dayButton(page, "2026-08-11").Press("ArrowRight")
				dayButton(page, "2026-08-12").ExpectFocused()
				tabStops.ExpectCount(1)
				dayButton(page, "2026-08-12").ExpectAttr("tabindex", "0")
				dayButton(page, "2026-08-12").Press("Home")
				dayButton(page, "2026-08-11").ExpectFocused()
				dayButton(page, "2026-08-11").Press("End")
				dayButton(page, "2026-08-13").ExpectFocused()
				dayButton(page, "2026-08-13").Press("ArrowRight") // past the last selectable day: nowhere, never wraps the strip
				dayButton(page, "2026-08-13").ExpectFocused()
			},
		},
	)
}

// firstThursdayOfNextMonth gives a Thursday-to-Friday pair inside the editor's horizon: the calendar shows months from
// the current one on, so a fixed date silently falls out of the rendered range and a «not selectable» assertion
// would pass without a day to check.
func nextMonthThursdayAndFriday(now time.Time) (string, string) {
	d := time.Date(now.Year(), now.Month()+1, 1, 12, 0, 0, 0, time.Local)
	for d.Weekday() != time.Thursday {
		d = d.AddDate(0, 0, 1)
	}
	return d.Format("2006-01-02"), d.AddDate(0, 0, 1).Format("2006-01-02")
}

func TestScheduleEditor(t *testing.T) {
	thu, fri := nextMonthThursdayAndFriday(time.Now())
	openEditor := func(site *apptest.RunningSite, component string) *apptest.Session {
		return openWith(t, site, component, [2]string{"scheduleDates", thu + "|" + fri})
	}
	action := func(page *apptest.Session) *apptest.Element {
		return page.Find(scheduleeditor.NameScheduleEditor.Class(scheduleeditor.PartExcAction)).WithAttr("data-open", "true")
	}
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-SCHEDULE-01", Says: "the state of the day chooses the action: a working day offers closing it, a day with an exception offers undoing it",
			Run: func(site *apptest.RunningSite) {
				page := openEditor(site, "scheduleeditor")
				// the days sit in next month: the person moves to it with the arrow of the month on screen
				month(page, time.Now().Format("2006-01")).Child(calendarslider.NameCalendarSlider.Class(calendarslider.PartNext)).Click()
				dayButton(page, thu).Click()
				action(page).ExpectCount(1)
				action(page).Child(scheduleeditor.NameScheduleEditor.Class(scheduleeditor.PartExcAdd)).Click()
				expectTold(t, page, "add:"+thu+":"+scheduleeditor.ExcHoliday)
				dayButton(page, fri).Click()
				action(page).ExpectCount(1)
				action(page).Child(scheduleeditor.NameScheduleEditor.Class(scheduleeditor.PartExcAdd)).Click()
				expectTold(t, page, "remove:x1")
			},
		},
		apptest.SiteStory{
			ID: "H-SCHEDULE-02", Says: "two schedule editors share a page",
			Run: func(site *apptest.RunningSite) {
				page := openEditor(site, "scheduleeditor-two")
				page.Find(scheduleeditor.NameScheduleEditor.Root()).ExpectCount(2)
			},
		},
	)
}
