# ThumbStrip

The files of a record as small tiles: a picture shows itself, any other file (a PDF) its name. Tapping a tile opens
it and marks it; its ✕ removes it.

## Usage

```go
s := &thumbstrip.ThumbStrip{
	OnOpen:   func(id string) { println("open", id) },
	OnRemove: func(id string) { println("remove", id) }, // nil: no ✕
}
s.SetThumbs([]thumbstrip.Thumb{{ID: "a1", Label: "foto.jpg"}, {ID: "a2", Label: "informe.pdf"}})
s.SetImage("a1", dom.FileURL(photo, "image/jpeg")) // when the picture of a1 has arrived
```

`Selected` holds the id of the open file. Source: [thumbstrip.go](thumbstrip.go).
