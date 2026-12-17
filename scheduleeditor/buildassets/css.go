package buildassets

import (
	"webtyp.com/components/scheduleeditor"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS implements the visual contract for ScheduleEditor.
func RenderCSS() *css.Stylesheet {
	return sheet().Stylesheet()
}

func sheet() *widgetstyle.Sheet {
	return widgetstyle.For(&scheduleeditor.ScheduleEditor{}).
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
		Part(scheduleeditor.PartPattern,
			widgetstyle.Stack(widgetstyle.Space2),
		).
		// La ayuda de una línea bajo cada título. Existe porque la pantalla
		// tiene que decir qué hacer sin que nadie la explique.
		Part(scheduleeditor.PartHintText,
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		// A section heading, not body text.
		Part(scheduleeditor.PartSectionTitle,
			widgetstyle.FontSize(widgetstyle.TextLg),
			widgetstyle.FontWeight(widgetstyle.WeightBold),
		).
		Part(scheduleeditor.PartExceptions,
			widgetstyle.Stack(widgetstyle.Space2),
		).
		Part(scheduleeditor.PartSlider,
			widgetstyle.As(widgetstyle.Panel),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space3),
		).
		Part(scheduleeditor.PartExcForm,
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.Stack(widgetstyle.Space2),
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.Pad(widgetstyle.Space3),
		).
		// Cada acción es un bloque que se revela solo cuando el día elegido la
		// admite. Tres bloques, de los que como mucho uno está abierto: el
		// estado del día es lo que decide, no el usuario.
		Part(scheduleeditor.PartExcAction,
			widgetstyle.RevealedBy(widget.Open),
			widgetstyle.Stack(widgetstyle.Space2),
		).
		// La línea que explica por qué se ofrece esta acción y no otra.
		Part(scheduleeditor.PartExcHint,
			widgetstyle.As(widgetstyle.Subtle),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(scheduleeditor.PartExcDateRow,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		// Sin RevealedBy: el bloque de acción que las contiene es quien revela.
		// El reveal que había acá venía del formulario viejo, donde la fila de
		// horas se ocultaba al elegir "Cerrado"; con las acciones contextuales
		// quedó como una segunda compuerta que nada abría, y los selectores de
		// horario eran invisibles para siempre.
		Part(scheduleeditor.PartExcHours,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		// La fecha abre la fila y es su ancla de lectura: negrita y sin
		// encogerse, para que la columna de fechas quede alineada aunque los
		// tipos y las notas tengan largos distintos.
		Part(scheduleeditor.PartExcDate,
			widgetstyle.FontWeight(widgetstyle.WeightBold),
			widgetstyle.KeepSize(),
		).
		Part(scheduleeditor.PartExcNotes,
			widgetstyle.ControlBox(),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.As(widgetstyle.Inset),
		).
		Part(scheduleeditor.PartExcAdd,
			widgetstyle.Button(widgetstyle.Primary),
		).
		Part(scheduleeditor.PartExcList,
			widgetstyle.Stack(widgetstyle.Space1),
		).
		Part(scheduleeditor.PartExcItem,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.ControlBox(),
			widgetstyle.Round(widgetstyle.RadiusMd),
			widgetstyle.As(widgetstyle.Panel),
		).
		Part(scheduleeditor.PartExcHoliday,
			widgetstyle.As(widgetstyle.Subtle),
		).
		Part(scheduleeditor.PartExcRemove,
			widgetstyle.Button(widgetstyle.Danger),
		)
}
