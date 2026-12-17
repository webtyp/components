package buildassets

import (
	"webtyp.com/components/agedate"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

func RenderCSS() *css.Stylesheet {
	s := widgetstyle.For(&agedate.AgeDate{})

	s.Root(
		widgetstyle.Row(widgetstyle.Space2),
	)

	s.Part(agedate.PartAge,
		widgetstyle.InputBox(),
		widgetstyle.PadInline(widgetstyle.Space3),
	)

	s.Part(agedate.PartDate,
		widgetstyle.InputBox(),
		widgetstyle.PadInline(widgetstyle.Space3),
		widgetstyle.Grow(),
	)

	s.Part(agedate.PartError,
		widgetstyle.Glyph(widgetstyle.Danger),
		widgetstyle.FontSize(widgetstyle.TextXs),
	)

	return s.Stylesheet()
}
