//go:build !wasm

package scheduleeditor

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widget/style"
)

// RenderCSS implements the visual contract for ScheduleEditor.
func (e *ScheduleEditor) RenderCSS() *css.Stylesheet {
	return e.sheet().Stylesheet()
}

func (e *ScheduleEditor) sheet() *style.Sheet {
	return style.For(e).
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
			style.Split(style.SplitTwoThirds, style.Space3),
			style.Fill(),
		).
		Part(PartPattern,
			style.Stack(style.Space2),
		).
		// La ayuda de una línea bajo cada título. Existe porque la pantalla
		// tiene que decir qué hacer sin que nadie la explique.
		Part(PartHintText,
			style.As(style.Subtle),
			style.FontSize(style.TextSm),
		).
		// A section heading, not body text.
		Part(PartSectionTitle,
			style.FontSize(style.TextLg),
			style.FontWeight(style.WeightBold),
		).
		Part(PartExceptions,
			style.Stack(style.Space2),
		).
		Part(PartSlider,
			style.As(style.Panel),
			style.Round(style.RadiusMd),
			style.Pad(style.Space3),
		).
		Part(PartExcForm,
			style.RevealedBy(widget.Open),
			style.Stack(style.Space2),
			style.As(style.Inset),
			style.Round(style.RadiusMd),
			style.Pad(style.Space3),
		).
		// Cada acción es un bloque que se revela solo cuando el día elegido la
		// admite. Tres bloques, de los que como mucho uno está abierto: el
		// estado del día es lo que decide, no el usuario.
		Part(PartExcAction,
			style.RevealedBy(widget.Open),
			style.Stack(style.Space2),
		).
		// La línea que explica por qué se ofrece esta acción y no otra.
		Part(PartExcHint,
			style.As(style.Subtle),
			style.FontSize(style.TextSm),
		).
		Part(PartExcDateRow,
			style.Row(style.Space2),
			style.CenterContent(),
		).
		// Sin RevealedBy: el bloque de acción que las contiene es quien revela.
		// El reveal que había acá venía del formulario viejo, donde la fila de
		// horas se ocultaba al elegir "Cerrado"; con las acciones contextuales
		// quedó como una segunda compuerta que nada abría, y los selectores de
		// horario eran invisibles para siempre.
		Part(PartExcHours,
			style.Row(style.Space2),
			style.CenterContent(),
		).
		// La fecha abre la fila y es su ancla de lectura: negrita y sin
		// encogerse, para que la columna de fechas quede alineada aunque los
		// tipos y las notas tengan largos distintos.
		Part(PartExcDate,
			style.FontWeight(style.WeightBold),
			style.KeepSize(),
		).
		Part(PartExcNotes,
			style.ControlBox(),
			style.Round(style.RadiusSm),
			style.As(style.Inset),
		).
		Part(PartExcAdd,
			style.Button(style.Primary),
		).
		Part(PartExcList,
			style.Stack(style.Space1),
		).
		Part(PartExcItem,
			style.Row(style.Space2),
			style.ControlBox(),
			style.Round(style.RadiusMd),
			style.As(style.Panel),
		).
		Part(PartExcHoliday,
			style.As(style.Subtle),
		).
		Part(PartExcRemove,
			style.Button(style.Danger),
		)
}
