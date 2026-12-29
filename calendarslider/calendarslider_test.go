package calendarslider

import (
	"strings"
	"testing"
	"webtyp.com/time"

	. "webtyp.com/fmt"
	"webtyp.com/widget"
)

// La aritmética pura de fechas (bisiestos, días por mes, día de la semana,
// suma de meses, claves YYYY-MM) vive y se prueba en webtyp.com/date
// — reutilizable fuera de este componente. Ver TestBuildMonthPadsToSixWeeks
// más abajo para la única cobertura que sigue siendo de calendarslider: cómo
// usa esa aritmética para armar la grilla.

// TestBuildMonthAgosto2026 fija la geometría del mes de agosto 2026: comienza
// sábado (5 huecos iniciales), tiene 31 días y las celdas finales quedan en la
// última semana parcial (1 día). El mes lleva: fila de días de la semana +
// 6 semanas + fila de navegación (prev + etiqueta + next en una sola fila).
func TestBuildMonthAgosto2026(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(), today: "2026-08-11"}
	m := c.buildMonth(2026, 8, "2026-07", "2026-09")
	if m == nil {
		t.Fatal("buildMonth returned nil")
	}
	children := m.Children()
	if len(children) != 8 {
		t.Fatalf("agosto 2026 debería tener fila de navegación + fila de días + 6 semanas = 8 hijos, tiene %d", len(children))
	}
	// La navegación abre la tarjeta: la etiqueta nombra la grilla que viene
	// abajo, así que se lee antes que los días.
	if !Contains(children[0].String(), "August 2026") {
		t.Errorf("el primer hijo debería ser la fila de navegación con la etiqueta en el medio: debería decir 'August 2026', dice %s", children[0].String())
	}
	if !Contains(children[0].String(), "<button") || !Contains(children[0].String(), "data-target='2026-07'") {
		t.Errorf("el botón anterior debería llevar data-target a julio, dice %s", children[0].String())
	}
	if !Contains(children[0].String(), "<button") || !Contains(children[0].String(), "data-target='2026-09'") {
		t.Errorf("el botón siguiente debería llevar data-target a septiembre, dice %s", children[0].String())
	}
	if children[1].String() != c.buildWeekdayRow().String() {
		t.Error("el segundo hijo del mes debería ser la fila de días de la semana")
	}
}

// TestBuildMonthAlwaysHasBothLinks cubre buildMonth en sí: siempre arma los
// dos enlaces con lo que se le pasa, sin importar si el llamador (Render)
// los está usando como vecino real o como vuelta del bucle. Quien decide el
// bucle infinito es Render, no buildMonth — ver TestRenderWrapsAround.
func TestBuildMonthAlwaysHasBothLinks(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(), today: "2026-08-11"}
	m := c.buildMonth(2026, 8, "2026-07", "2026-09").String()
	if !Contains(m, "Previous month") || !Contains(m, "Next month") {
		t.Error("buildMonth debería incluir siempre ambos enlaces")
	}
}

// TestRenderWrapsAround cubre el bucle infinito: el ‹ del primer mes de la
// tira apunta al último y el › del último apunta al primero — igual que el
// deslizador original, para volver al inicio sin recorrer los N meses.
func TestRenderWrapsAround(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(), Start: "2026-08", NumMonths: 3}
	c.Init(nil)
	c.today = "2026-08-11"
	htmlOut := c.Render().String()

	if got := strings.Count(htmlOut, "calendarslider__prev"); got != 3 {
		t.Errorf("cada uno de los 3 meses debería tener un enlace 'prev', hay %d", got)
	}
	if got := strings.Count(htmlOut, "calendarslider__next"); got != 3 {
		t.Errorf("cada uno de los 3 meses debería tener un enlace 'next', hay %d", got)
	}

	// Agosto (primero) enlaza hacia atrás con octubre (último) — el bucle.
	augMonth := c.buildMonth(2026, 8, "2026-10", "2026-09").String()
	if !Contains(augMonth, "data-target='2026-10'") {
		t.Errorf("el 'prev' de agosto (primero) debería envolver a octubre (último), dice %s", augMonth)
	}
	// Octubre (último) enlaza hacia adelante con agosto (primero) — el bucle.
	octMonth := c.buildMonth(2026, 10, "2026-09", "2026-08").String()
	if !Contains(octMonth, "data-target='2026-08'") {
		t.Errorf("el 'next' de octubre (último) debería envolver a agosto (primero), dice %s", octMonth)
	}
}

// weeksPerMonth es siempre 6, ocupe o no el mes real sus 6 filas: sin este
// piso fijo, un mes de menos filas deja una tarjeta más baja y la etiqueta
// del mes (y el ‹ › que se ancla a la tarjeta) saltan verticalmente al
// deslizar entre meses. Febrero de 2021 empieza lunes y tiene 28 días — 4
// filas reales — el caso más corto posible.
func TestBuildMonthPadsToSixWeeks(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(), today: "2021-02-11"}
	m := c.buildMonth(2021, 2, "2021-01", "2021-03")
	children := m.Children()

	if len(children) != 8 {
		t.Fatalf("febrero 2021 debería tener 8 hijos (igual que cualquier mes), tiene %d", len(children))
	}

	for _, idx := range []int{6, 7} {
		week := children[idx]
		if !Contains(week.String(), "aria-hidden") {
			t.Errorf("la semana de relleno %d debería llevar aria-hidden", idx)
		}
		if Contains(week.String(), "data-date") {
			t.Errorf("la semana de relleno %d no debería contener ningún día real", idx)
		}
	}

	if !Contains(children[0].String(), "February 2021") {
		t.Errorf("la etiqueta debería abrir la tarjeta (posición 0), dice %s", children[0].String())
	}
}

// TestBuildMonthCells valida el contenido de las celdas: huecos iniciales,
// marcadores de hoy/feriado/domingo, ocupación y seleccionabilidad.
func TestBuildMonthCells(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(),
		today:      "2026-08-11",
		Holidays:   []Holiday{{Date: "2026-08-15", Name: "Asunción de la Virgen"}},
		Occupation: []OccupationDay{{Date: "2026-08-11", Percent: 60}, {Date: "2026-08-02", Percent: 30}},
	}
	firstWeek := c.buildMonth(2026, 8, "2026-07", "2026-09").Children()[2]
	cells := firstWeek.Children()
	if len(cells) != 7 {
		t.Fatalf("primera semana debería tener 7 celdas, tiene %d", len(cells))
	}
	for i := 0; i < 5; i++ {
		if !Contains(cells[i].String(), "aria-hidden") {
			t.Errorf("celda hueco %d debería ser una celda vacía aria-hidden", i)
		}
	}

	day1 := cells[5]
	if !Contains(day1.String(), "data-date='2026-08-01'") {
		t.Error("día 1 debería caer en la columna 6")
	}
	if !Contains(day1.String(), "day-off") || Contains(day1.String(), "day-red") {
		t.Error("1 de agosto (sábado) sin ocupación ni feriado debería ser un día normal (day-off), el rojo es solo domingo/feriado")
	}
	if Contains(day1.String(), "day-selectable") || Contains(day1.String(), "data-use") {
		t.Error("un sábado sin ocupación no debería ser seleccionable")
	}

	day2 := cells[6]
	if !Contains(day2.String(), "day-selectable") {
		t.Error("domingo 2 con ocupación debería ser seleccionable")
	}
	if Contains(day2.String(), "day-red") {
		t.Error("la ocupación debería ganarle al domingo")
	}
	if !Contains(day2.String(), "data-use='30'") || Contains(day2.String(), "style=") {
		t.Error("la barra de ocupación debería llevar data-use='30' y sin atributo style en línea")
	}

	day11 := c.buildDay(2026, 8, 11)
	if !Contains(day11.String(), "day-today") {
		t.Error("el día de hoy debería marcarse con day-today")
	}
	if !Contains(day11.String(), "day-selectable") {
		t.Error("el día de hoy con ocupación debería ser seleccionable")
	}
	if !Contains(day11.String(), "title='Today'") {
		t.Error("el día de hoy debería llevar title 'Today'")
	}

	day15 := c.buildDay(2026, 8, 15)
	if !Contains(day15.String(), "day-red") {
		t.Error("el feriado debería marcarse rojo")
	}
	if !Contains(day15.String(), "Asunción de la Virgen") {
		t.Error("el feriado debería llevar el nombre en el title")
	}
	if Contains(day15.String(), "day-selectable") {
		t.Error("un feriado no debería ser seleccionable")
	}

	day14 := c.buildDay(2026, 8, 14)
	if !Contains(day14.String(), "day-off") {
		t.Error("día hábil sin ocupación debería marcarse como inactivo")
	}
	if Contains(day14.String(), "day-selectable") {
		t.Error("día sin ocupación no debería ser seleccionable")
	}
}

// TestMeterKindDecidesTheColour cubre el contrato que faltaba: el mismo 100
// es rojo en un calendario de reservas (el día está lleno) y verde en uno de
// disponibilidad (el día está abierto). La agenda pintaba "trabajás ese día"
// con el rojo reservado para "no queda cupo" hasta que Meter existió.
func TestMeterKindDecidesTheColour(t *testing.T) {
	full := []OccupationDay{{Date: "2026-08-11", Percent: 100}}

	booking := &CalendarSlider{zone: time.MachineZone(), Start: "2026-08", Occupation: full}
	booking.Init(nil)
	if !Contains(booking.buildDay(2026, 8, 11).String(), "day-use-high") {
		t.Errorf("ocupación 100%% debería ser el escalón alto (rojo):\n%s", booking.buildDay(2026, 8, 11).String())
	}

	agenda := &CalendarSlider{zone: time.MachineZone(), Start: "2026-08", Occupation: full, Meter: Availability}
	agenda.Init(nil)
	got := agenda.buildDay(2026, 8, 11).String()
	// Disponibilidad no entra en la rampa: es binaria, y tres escalones de
	// color inventarían una gradación que el dato no tiene. Un solo trazo.
	if !Contains(got, "day-use-on") {
		t.Errorf("la disponibilidad debería llevar su propio trazo:\n%s", got)
	}
	for _, banned := range []string{"day-use-high", "day-use-mid", "day-use-low"} {
		if Contains(got, banned) {
			t.Errorf("la disponibilidad no debe usar la rampa de ocupación (%s):\n%s", banned, got)
		}
	}

	// El porcentaje se aplica por CSSOM (StyleProp) en el navegador y se expone
	// en data-use sin emitir atributo style= en el HTML.
	if !Contains(got, "data-use='100'") || Contains(got, "style=") {
		t.Errorf("la barra debería llevar data-use='100' sin atributo style:\n%s", got)
	}
}

func TestClampOccupation(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(), Occupation: []OccupationDay{{Date: "2026-08-11", Percent: 150}, {Date: "2026-08-12", Percent: -5}}}
	if !Contains(c.buildDay(2026, 8, 11).String(), "data-use='100'") {
		t.Error("ocupación sobre 100 debería recortarse a 100")
	}
	if !Contains(c.buildDay(2026, 8, 12).String(), "data-use='0'") {
		t.Error("ocupación negativa debería recortarse a 0")
	}
}

func TestRenderStructure(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(),
		Start:      "2026-08",
		NumMonths:  3,
		Holidays:   []Holiday{{Date: "2026-08-15", Name: "Asunción"}},
		Occupation: []OccupationDay{{Date: "2026-08-11", Percent: 60}},
	}
	c.Init(nil)
	c.today = "2026-08-11"

	htmlOut := c.Render().String()

	for _, key := range []string{"2026-08", "2026-09", "2026-10"} {
		if !strings.Contains(htmlOut, "data-month='"+key+"'") {
			t.Errorf("la tira debería incluir el mes %q, no aparece en:\n%s", key, htmlOut)
		}
	}

	if !Contains(htmlOut, "data-target='2026-09'") {
		t.Error("agosto (Start) debería apuntar a septiembre como mes siguiente")
	}

	// Claves canónicas en inglés: la librería no fija idioma, lo traduce el
	// diccionario de la app. Y el orden lo manda date.FirstWeekday, que es
	// lunes por defecto — el domingo va último, no primero.
	if !Contains(htmlOut, "Mon") || !Contains(htmlOut, "Sun") {
		t.Error("la fila de días de la semana debería estar dentro de cada mes")
	}
	if mon, sun := Index(htmlOut, "Mon"), Index(htmlOut, "Sun"); mon < 0 || sun < 0 || mon > sun {
		t.Errorf("la semana debe empezar en lunes y terminar en domingo (Mon=%d, Sun=%d)", mon, sun)
	}
	if !strings.Contains(htmlOut, "calendarslider__week-row") {
		t.Error("las semanas deberían llevar la clase de grilla de 7 columnas")
	}
	if !Contains(htmlOut, "August 2026") {
		t.Error("cada mes debería llevar su etiqueta (mes + año)")
	}

	c.Selected.Set("2026-08-11")
	htmlOut = c.Render().String()
	if !strings.Contains(htmlOut, "data-selected='true'") {
		t.Error("las celdas deberían llevar el estado data-selected")
	}
}

func TestNumMonthsClampsToMax(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(), Start: "2026-08", NumMonths: 20}
	c.Init(nil)
	htmlOut := c.Render().String()

	if got := strings.Count(htmlOut, "data-month='"); got != maxMonths {
		t.Fatalf("NumMonths=20 debería recortarse a %d meses, la tira tiene %d", maxMonths, got)
	}
	if !Contains(htmlOut, "data-month='2026-08'") {
		t.Error("el primer mes de una tira de 12 empezando en agosto 2026 debería ser agosto 2026 (Start)")
	}
	if !Contains(htmlOut, "data-month='2027-07'") {
		t.Error("el último mes de una tira de 12 empezando en agosto 2026 debería ser julio 2027")
	}
}

func TestNumMonthsDefaultsToThree(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(), Start: "2026-08"}
	c.Init(nil)
	htmlOut := c.Render().String()
	if got := strings.Count(htmlOut, "data-month='"); got != 3 {
		t.Errorf("NumMonths sin especificar debería dar 3 meses, la tira tiene %d", got)
	}
}

func TestCalendarSlider_SatisfiesFilterable(t *testing.T) {
	var c widget.Filterable = &CalendarSlider{zone: time.MachineZone()}
	got := ""
	c.OnFilterChange(func(term string) { got = term })
	if got != "" {
		t.Fatalf("sink must not fire on registration, got %q", got)
	}
}

// TestBuildMonthCells_UnnamedHolidayIsStillAHoliday: un feriado sin nombre (closure_option solo trae la fecha) se
// pinta en rojo y no se elige, igual que lo salta el teclado; antes se dibujaba como un día normal.
func TestBuildMonthCells_UnnamedHolidayIsStillAHoliday(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(),
		today:      "2026-08-11",
		Holidays:   []Holiday{{Date: "2026-08-14"}},
		Occupation: []OccupationDay{{Date: "2026-08-14", Percent: 10}},
	}
	month := c.buildMonth(2026, 8, "2026-07", "2026-09").String()
	i := strings.Index(month, "data-date='2026-08-14'")
	if i < 0 {
		t.Fatal("el 14 de agosto no está en el mes")
	}
	start := strings.LastIndex(month[:i], "<")
	cell := month[start:i]
	if !strings.Contains(cell, "day-red") || strings.Contains(cell, "day-selectable") {
		t.Fatalf("un feriado sin nombre debería ser rojo y no elegible: %s", cell)
	}
}

// TestRenderAgainKeepsTheMonth: drawn again with new data, the calendar stays on the month the person moved to; when
// that month is no longer in the strip (the page stayed open past the end of the month), it shows the first one.
func TestRenderAgainKeepsTheMonth(t *testing.T) {
	c := &CalendarSlider{zone: time.MachineZone(), Start: "2026-12", NumMonths: 3}
	c.Init(nil)
	c.Render()
	c.slideToMonth("2027-01")

	c.Occupation = []OccupationDay{{Date: "2027-01-04", Percent: 10}}
	c.Render()
	if got := c.activeMonth.Get(); got != "2027-01" {
		t.Errorf("drawn again, the calendar shows %q, want the month the person was looking at", got)
	}

	c.Start = "2027-02"
	c.Render()
	if got := c.activeMonth.Get(); got != "2027-02" {
		t.Errorf("the month on screen left the strip and the calendar shows %q, want the first month", got)
	}
}
