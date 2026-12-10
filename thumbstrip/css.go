//go:build !wasm

package thumbstrip

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS lays TilesBefore and the files as square tiles that wrap; the open one takes the accent outline, and the ✕ rides the
// tile's top corner out of the flow so the picture keeps the whole tile.
func (s *ThumbStrip) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(s).
		Root(widgetstyle.Tiles(widgetstyle.ColumnThumbnail, widgetstyle.Space2)).
		Part(PartFiles,
			widgetstyle.ChildrenJoinParent(), // the files share the root's grid with TilesBefore
		).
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
		// The file's number: a small tag inside the tile's bottom-right corner, over the picture, so it shows whatever
		// the tile holds. It hugs its digits (no ChipBox: there is no column of tags to line up).
		Part(PartNumber,
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.PadInline(widgetstyle.Space1),
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeBottom, widgetstyle.SideEnd, widgetstyle.Space1),
		).
		// A file on its way: the same square as a file, breathing while the server has not answered.
		Part(PartUpload,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.MediaBox(widgetstyle.AspectSquare),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(PartStatus,
			widgetstyle.Glyph(widgetstyle.Danger),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		When(widget.Busy, PartUpload, widgetstyle.Pulse()).
		When(widget.Selected, PartOpen, widgetstyle.As(widgetstyle.AccentOutline)).
		Stylesheet()
}
