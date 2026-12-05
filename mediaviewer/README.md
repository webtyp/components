# mediaviewer

Single framework viewer for PDFs, images, and videos, with a shared header
carrying the document name and direct print action (`webtyp.com/print`).

```go
viewer := mediaviewer.New()
viewer.Show(mediaviewer.PDF("Endoscopy report", reportBytes))
viewer.Show(mediaviewer.Image("Photo 1", photoURL))
viewer.Show(mediaviewer.Video("Clip", clipURL))
```

- **Desktop:** renders multi-page PDFs inline in the browser's native viewer
  (`<iframe>`) with only the document name and print icon in the header.
- **Mobile without inline PDF** (Android Chrome, iOS/iPadOS): renders an
  «Open PDF» link (`target="_blank"`) so the user views all pages in the OS
  native PDF viewer with zero extra JS weight.
- **CSP:** declares `js.Script{BlobMedia: true}` in `js.go` so `sitec` enables
  `frame-src`/`img-src`/`media-src blob:` only for apps using it.
