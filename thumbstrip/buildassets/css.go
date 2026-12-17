package buildassets

import (
	"webtyp.com/components/thumbstrip"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS lays TilesBefore and the files as square tiles that wrap; the open one takes the accent outline, and the ✕ rides the
// tile's top corner out of the flow so the picture keeps the whole tile.
func RenderCSS() *css.Stylesheet {
	return widgetstyle.For(&thumbstrip.ThumbStrip{}).
		Root(widgetstyle.Tiles(widgetstyle.ColumnThumbnail, widgetstyle.Space2)).
		Part(thumbstrip.PartFiles,
			widgetstyle.ChildrenJoinParent(), // the files share the root's grid with TilesBefore
		).
		Part(thumbstrip.PartTile,
			widgetstyle.Anchor(),
		).
		Part(thumbstrip.PartOpen,
			widgetstyle.Button(widgetstyle.Inset),
			widgetstyle.Width(widgetstyle.Full),            // the whole tile, whatever it shows
			widgetstyle.MediaBox(widgetstyle.AspectSquare), // crops the picture to the square tile
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(thumbstrip.PartName,
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		Part(thumbstrip.PartRemove,
			widgetstyle.Button(widgetstyle.Inverse),
			widgetstyle.OnEdge(widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.SpaceNone, widgetstyle.SpaceNone),
		).
		// The file's number: a small tag inside the tile's bottom-right corner, over the picture, so it shows whatever
		// the tile holds. It hugs its digits (no ChipBox: there is no column of tags to line up).
		Part(thumbstrip.PartNumber,
			widgetstyle.As(widgetstyle.Field),
			widgetstyle.Round(widgetstyle.RadiusSm),
			widgetstyle.FontSize(widgetstyle.TextXs),
			widgetstyle.PadInline(widgetstyle.Space1),
			widgetstyle.Docked(widgetstyle.Parent, widgetstyle.EdgeBottom, widgetstyle.SideEnd, widgetstyle.Space1),
		).
		// A file on its way: the same square as a file, breathing while the server has not answered.
		Part(thumbstrip.PartUpload,
			widgetstyle.As(widgetstyle.Inset),
			widgetstyle.Width(widgetstyle.Full),
			widgetstyle.MediaBox(widgetstyle.AspectSquare),
			widgetstyle.Round(widgetstyle.RadiusMd),
		).
		Part(thumbstrip.PartStatus,
			widgetstyle.Glyph(widgetstyle.Danger),
			widgetstyle.FontSize(widgetstyle.TextSm),
		).
		When(widget.Busy, thumbstrip.PartUpload, widgetstyle.Pulse()).
		When(widget.Selected, thumbstrip.PartOpen, widgetstyle.As(widgetstyle.AccentOutline)).
		Stylesheet()
}
