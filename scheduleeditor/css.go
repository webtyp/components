//go:build !wasm

package scheduleeditor

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS implements the visual contract for ScheduleEditor.
func (e *ScheduleEditor) RenderCSS() *css.Stylesheet {
	return e.sheet().Stylesheet()
}

func (e *ScheduleEditor) sheet() *widgetstyle.Sheet {
	return widgetstyle.For(e).
		// Split, no Stack: el editor tiene exactamente dos mitades — el patrón
		// semanal y las fechas específicas — y Split las pone lado a lado
		// cuando hay ancho y las apila cuando no, que es la definición de la
		// receta ("two panels that stack below their own width"). Apiladas
		// siempre, el patrón ocupaba una columna angosta y el resto del
		// desktop quedaba vacío, mientras el calendario caía tan abajo que
		// había que scrollear para saber que existía.
		//
		// TwoThirds al patrón: es el que tiene siete filas con selectores; el
		// calendario es un bloque de ancho fijo y no gana nada con más sitio.
		Root(
			widgetstyle.Split(widgetstyle.SplitTwoThirds, widgetstyle.Space3),
			widgetstyle.Fill(),
		).
		Part(PartPattern,
			widgetstyle.Stack(widgetstyle.Space2),
		).
		// La ayuda de una línea bajo cada título. Existe porque la pantalla
		// tiene que decir qué hacer sin que nadie la explique.
		Part(PartHintText,
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		// A section heading, not body text.
		Part(PartSectionTitle,
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(PartExceptions,
			widgetstyle.Stack(widgetstyle.Space2),
		).
		Part(PartSlider,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space3),
		).
		Part(PartExcForm,
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space3),
		).
		// Cada acción es un bloque que se revela solo cuando el día elegido la
		// admite. Tres bloques, de los que como mucho uno está abierto: el
		// estado del día es lo que decide, no el usuario.
		Part(PartExcAction,
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.Stack(widgetstyle.Space2),
		).
		// La línea que explica por qué se ofrece esta acción y no otra.
		Part(PartExcHint,
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(PartExcDateRow,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		// Sin RevealedBy: el bloque de acción que las contiene es quien revela.
		// El reveal que había acá venía del formulario viejo, donde la fila de
		// horas se ocultaba al elegir "Cerrado"; con las acciones contextuales
		// quedó como una segunda compuerta que nada abría, y los selectores de
		// horario eran invisibles para siempre.
		Part(PartExcHours,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		// La fecha abre la fila y es su ancla de lectura: negrita y sin
		// encogerse, para que la columna de fechas quede alineada aunque los
		// tipos y las notas tengan largos distintos.
		Part(PartExcDate,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		Part(PartExcNotes,
			widgetstyle.ControlBox(),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.As(widgetstyle.Inset),
		).
		Part(PartExcAdd,
			widgetstyle.Button(widgetstyle.Primary),
		).
		Part(PartExcList,
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(PartExcItem,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.ControlBox(),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.As(widgetstyle.Panel),
		).
		Part(PartExcHoliday,
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(PartExcRemove,
			widgetstyle.Button(widgetstyle.Danger),
		)
}
