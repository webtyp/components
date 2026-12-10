# ThumbStrip

The files of a record as small tiles: a picture shows itself, any other file (a PDF) its name. Tapping a tile opens
it and marks it; its ✕ removes it. A file on its way is a tile too, first among the files and breathing until the
server answers.

## Usage

```go
s := &thumbstrip.ThumbStrip{
	OnOpen:   func(id string) { println("open", id) },
	OnRemove: func(id string) { println("remove", id) }, // nil: no ✕
}
s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}, {ID: "a2", Label: "PDF", Number: "2"}}) // Number: the corner tag
s.SetImage("a1", dom.FileURL(photo, "image/jpeg")) // when the picture of a1 has arrived

done := s.Upload("JPEG", dom.FileURL(photo, "image/jpeg")) // a file on its way, busy
done(nil) // the server has it: the tile leaves (its own tile comes with SetThumbs); done(err) keeps it with err and a ✕
```

`Selected` holds the id of the open file. `Thumb.Name()` («PDF 2») is how the ✕ names the file; use it in a confirmation too. Source: [thumbstrip.go](thumbstrip.go).
