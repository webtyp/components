package main

import (
	"strconv"
	"strings"

	"webtyp.com/components/thumbstrip"
	. "webtyp.com/dom"
	"webtyp.com/js"
)

type uploadError string

func (e uploadError) Error() string { return string(e) }

func init() {
	// The strip a screen holds. Page functions are what the screen calls on it:
	//
	//	tsSet("a1:foto.jpg,a2:informe.pdf:3")  the files (id:label[:number])
	//	tsImage("a1|blob:x")                   a picture arrives for a file
	//	tsUpload("informe.pdf")                a file starts going; answers the upload's number
	//	tsUploadDone("0|")                     the server answered upload 0 ("" = it has the file, else the error)
	//	tsSelected()                           the file marked open
	strip := func(onRemove bool, before bool) func(log func(string)) Component {
		return func(log func(string)) Component {
			s := &thumbstrip.ThumbStrip{OnOpen: func(id string) { log("open:" + id) }}
			if onRemove {
				s.OnRemove = func(id string) { log("remove:" + id) }
			}
			if before {
				s.TilesBefore = []*Element{NewElement("button").ID("ts-add").Attr("name", "ts-add")}
			}
			set := func(spec string) {
				var thumbs []thumbstrip.Thumb
				for _, part := range strings.Split(spec, ",") {
					f := strings.Split(part, ":")
					th := thumbstrip.Thumb{ID: f[0], Label: f[1]}
					if len(f) > 2 {
						th.Number = f[2]
					}
					thumbs = append(thumbs, th)
				}
				s.SetThumbs(thumbs)
			}
			set("a1:foto.jpg,a2:informe.pdf")
			var uploads []func(error)
			g := js.Global()
			g.Set("tsSet", js.FuncOf(func(this js.Value, args []js.Value) any { set(args[0].String()); return nil }))
			g.Set("tsImage", js.FuncOf(func(this js.Value, args []js.Value) any {
				id, url, _ := strings.Cut(args[0].String(), "|")
				s.SetImage(id, url)
				return nil
			}))
			g.Set("tsUpload", js.FuncOf(func(this js.Value, args []js.Value) any {
				uploads = append(uploads, s.Upload(args[0].String(), ""))
				return strconv.Itoa(len(uploads) - 1)
			}))
			g.Set("tsUploadDone", js.FuncOf(func(this js.Value, args []js.Value) any {
				n, text, _ := strings.Cut(args[0].String(), "|")
				i, _ := strconv.Atoi(n)
				if text == "" {
					uploads[i](nil)
				} else {
					uploads[i](uploadError(text))
				}
				return nil
			}))
			g.Set("tsSelected", js.FuncOf(func(this js.Value, args []js.Value) any { return s.Selected.Get() }))
			return s
		}
	}
	fixtures["thumbstrip"] = strip(true, false)
	fixtures["thumbstrip-readonly"] = strip(false, false)
	fixtures["thumbstrip-before"] = strip(true, true)
}
