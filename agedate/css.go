//go:build !wasm

package agedate

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

func (a *AgeDate) RenderCSS() *css.Stylesheet {
	s := widgetstyle.For(a)

	s.Root(
		widgetstyle.Row(widgetstyle.Space2),
	)

	s.Part(PartAge,
		widgetstyle.ControlBox(),
		widgetstyle.As(widgetstyle.Field),
		widgetstyle.Round(widgetstyle.RadiusMd),
		widgetstyle.PadInline(widgetstyle.Space4),
	)

	s.Part(PartDate,
		widgetstyle.ControlBox(),
		widgetstyle.As(widgetstyle.Field),
		widgetstyle.Round(widgetstyle.RadiusMd),
		widgetstyle.PadInline(widgetstyle.Space4),
		widgetstyle.Grow(),
	)

	s.Part(PartError,
		widgetstyle.Glyph(widgetstyle.Danger),
		widgetstyle.FontSize(widgetstyle.TextXs),
	)

	return s.Stylesheet()
}
