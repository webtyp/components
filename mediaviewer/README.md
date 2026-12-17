# mediaviewer

Single framework viewer for PDFs, images, and videos, with one thin header: the
document name, then its tools as bare glyphs — zoom −/+ (pictures), print
(`webtyp.com/print`), full screen, and ✕ when `Close` is set. In full screen a
picture shows whole, as large as the screen allows; Esc gives the screen back.

An HTML item is shown in a `blob:` frame that inherits the app's `style-src 'self'`:
its `<style>` is applied through CSSOM on load (`dom` `Reference.FitFrame`)
and Print prints that same frame (`PrintFrame`), so it keeps its look.

```go
viewer := mediaviewer.New()
viewer.Show(mediaviewer.PDF("Endoscopy report", reportBytes))
viewer.Show(mediaviewer.Image("Photo 1", photoURL))
viewer.Show(mediaviewer.Video("Clip", clipURL))
```

- **Desktop:** renders multi-page PDFs inline in the browser's native viewer
  (`<iframe>`) under the same header.
- **Mobile without inline PDF** (Android Chrome, iOS/iPadOS): renders an
  «Open PDF» link (`target="_blank"`) so the user views all pages in the OS
  native PDF viewer with zero extra JS weight. Which browsers can is `dom.SupportsInlinePDF()`; the `blob:` URLs come from `dom.FileURL`.
- **CSP:** declares `js.Script{BlobMedia: true}` in `js.go` so `sitec` enables
  `frame-src`/`img-src`/`media-src blob:` only for apps using it.
