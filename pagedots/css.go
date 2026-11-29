//go:build !wasm

package pagedots

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widget/style"
)

func (p *PageDots) RenderCSS() *css.Stylesheet {
	return style.For(p).
		Root(
			style.Row(style.Space2),
			style.CenterContent(),
			style.Pad(style.Space1),
		).
		Part(PartDot,
			style.IconBox(style.IconSm),
			style.Round(style.RadiusFull),
			style.As(style.Inset),
			style.Interactive(style.Inset),
		).
		When(widget.Selected, PartDot,
			style.As(style.AccentInverse),
		).
		Stylesheet()
}
