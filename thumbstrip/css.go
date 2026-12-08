//go:build !wasm

package thumbstrip

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS lays the files as square tiles that wrap; the open one takes the accent outline, and the ✕ rides the
// tile's top corner out of the flow so the picture keeps the whole tile.
func (s *ThumbStrip) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(s).
		Root(widgetstyle.Tiles(widgetstyle.ColumnThumbnail, widgetstyle.Space2)).
		Part(PartTile,
			widgetstyle.Anchor(),
		).
		Part(PartOpen,
			widgetstyle.Button(widgetstyle.Inset),
			widgetstyle.Width(widgetstyle.Full),            // the whole tile, whatever it shows
			widgetstyle.MediaBox(widgetstyle.AspectSquare), // crops the picture to the square tile
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(PartName,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(PartRemove,
			widgetstyle.Button(widgetstyle.Inverse),
			widgetstyle.OnEdge(widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.SpaceNone, widgetstyle.SpaceNone),
		).
		When(widget.Selected, PartOpen, widgetstyle.As(widgetstyle.AccentOutline)).
		Stylesheet()
}
