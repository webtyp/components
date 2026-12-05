---
PLAN: "feat(photocapture): live camera with «Take photo» and «Done»; any trigger calls TakePhoto"
EXECUTOR: jules
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Finish by yourself:** when the delivery check passes, commit, push and open the pull request. Never ask whether to
> proceed or finalize — nobody answers, and a session that waits ends without your work. Commit after every stage.
> Never run `git reset`, `git restore`, `git checkout -- <file>` or `git stash` on your own work.
> Never write `go.sum`/`go.mod` lines by hand: only `go get` and `go mod tidy` write them. If a module cannot be
> fetched, stop and say so in the PR.

# Plan: `components/photocapture`

Origin: `mjosefa-cms` FICHA_CLINICA_DOCUMENTOS master, D6, D11, D16 (F1). The doctor sees the endoscope's video in the
«Visor» tab and takes photos with the «Take photo» button or with the endoscope's own button. Each photo goes to the
visit as an attachment; the screen (not this component) stores it.

**Prerequisites (published before this plan runs):** `webtyp.com/media` with `Stream.TakePhoto` (its `docs/PLAN.md`)
and `webtyp.com/icons` with the `camera` glyph (added locally 2026-12-04, unpublished).

## Tools
```bash
go install webtyp.com/devflow/cmd/gotest@latest
go install webtyp.com/lang/cmd/langc@latest
export PATH="$PATH:$(go env GOPATH)/bin"
export GOPRIVATE='webtyp.com/*' GOFLAGS=-mod=mod
go get webtyp.com/media@latest webtyp.com/icons@latest
```
After `go get`, `go doc webtyp.com/media Stream.TakePhoto` must print `func (s *Stream) TakePhoto() ([]byte, error)`
and `go doc webtyp.com/icons/camera Ref` must exist; if not, stop and say so in the PR.

## Ecosystem search
`grep -rli 'getUserMedia\|TakePhoto\|camera' ~/Dev/Project/webtyp/components ~/Dev/Project/webtyp/view ~/Dev/Project/webtyp/form --include=*.go`
→ nothing. Reuse: `media.Request`, `Stream.AttachTo`, `Stream.TakePhoto`, `Stream.Stop` (`webtyp/media`); the
glyph `icons/camera`. The component does **not** import `webtyp/gamepad`: the screen wires the trigger
(`gamepad.Watch(gamepad.Handlers{ButtonPressed: capture.TakePhoto})`), so a foot switch or a keyboard key work the same.

## Design gate
1. **Prior art.** A web camera with a shutter: MDN's still-photo pattern (video + button + canvas)
   ([MDN](https://developer.mozilla.org/en-US/docs/Web/API/Media_Capture_and_Streams_API/Taking_still_photos));
   Capacitor Camera and react-webcam expose «take photo» as one call returning the image (unverified). Same here:
   one method, `TakePhoto`, used by the button and by any other trigger.
2. **Names.** `photocapture.PhotoCapture{PhotoTaken, Done}`, `TakePhoto()`. Sibling that could coexist: `VideoCapture`.
3. **Ledger.** Concepts +1 component; ways to take a photo in a screen: 1.
4. **Where.** `webtyp/components`: a reusable piece of UI with no domain.
5. **Deletes.** Nothing in Go (new); it replaces the old `module_photo` (`take_picture.js`).

## APIs used
| symbol | signature | file |
|---|---|---|
| `media.Request` | `func Request(c Constraints) (*Stream, error)` | `media_wasm.go` |
| `media.Camera` | `func Camera() Constraints` | `constraints.go` |
| `(*media.Stream).AttachTo` | `func (s *Stream) AttachTo(el dom.Element) error` — finds the element by its id | `stream_wasm.go` |
| `(*media.Stream).TakePhoto` | `func (s *Stream) TakePhoto() ([]byte, error)` | `stream_wasm.go` |
| `(*media.Stream).Stop` | `func (s *Stream) Stop()` — safe twice | `stream_wasm.go` |
| `camera.Ref`, `camera.Def` | `const Ref = svg.Icon("camera")`; `func Def() sprite.Definition` (`!wasm`) | `icons/camera` |
| `domtest.Mount/Query/Fire` | `Mount(t, id)`, `Query(sel) (dom.Reference, bool)`, `Fire(sel, event)` | `dom/domtest/domtest.go` |

`media.Request` and `TakePhoto` wait for a browser promise: they run only inside a goroutine started by `Init` or by
a click (skill **wasm**: the browser never waits on the main path). If a signature differs, stop and name it in the PR.

## Stage 1 — the component
Create `photocapture/photocapture.go` — exactly:
```go
// Package photocapture is a live camera with its shutter: the video, a «Take photo» button and «Done».
// Each photo reaches the caller as JPEG bytes. Any other trigger (a USB foot switch, the endoscope's
// own button through webtyp.com/gamepad) calls TakePhoto, the same thing the button does.
//
//	capture := &photocapture.PhotoCapture{
//		PhotoTaken: func(photo []byte) { attachments.Add(photo) },
//		Done:       func() { tabs.Show(viewerTab) },
//	}
//	gamepad.Watch(gamepad.Handlers{ButtonPressed: capture.TakePhoto})
package photocapture

import (
	. "webtyp.com/dom"
	"webtyp.com/icons/camera"
	"webtyp.com/lang"
	"webtyp.com/media"
	"webtyp.com/widget"
)

// NamePhotoCapture is the widget name for photocapture.
const NamePhotoCapture = widget.Name("photocapture")

const (
	PartVideo  = widget.Part("video")  // the live picture
	PartBar    = widget.Part("bar")    // the row of buttons under it
	PartShoot  = widget.Part("shoot")  // «Take photo»
	PartIcon   = widget.Part("icon")   // the camera glyph inside «Take photo»
	PartDone   = widget.Part("done")   // «Done»
	PartStatus = widget.Part("status") // what happened last, read by screen readers
)

var (
	clsRoot   = NamePhotoCapture.Root()
	clsVideo  = NamePhotoCapture.Class(PartVideo)
	clsBar    = NamePhotoCapture.Class(PartBar)
	clsShoot  = NamePhotoCapture.Class(PartShoot)
	clsIcon   = NamePhotoCapture.Class(PartIcon)
	clsDone   = NamePhotoCapture.Class(PartDone)
	clsStatus = NamePhotoCapture.Class(PartStatus)
)

const (
	textTakePhoto         lang.Text = "Take photo"
	textDone              lang.Text = "Done"
	textCameraStarting    lang.Text = "Starting the camera"
	textCameraReady       lang.Text = "Camera ready"
	textPhotoTaken        lang.Text = "Photo taken"
	textCameraUnavailable lang.Text = "Camera unavailable. You can drop the photos on the attachments field."
	textPhotoFailed       lang.Text = "Could not take the photo"
)

// Video element attributes: play inline without sound, start by itself.
const (
	attrAutoplay    = "autoplay"
	attrMuted       = "muted"
	attrPlaysInline = "playsinline"
	attrOn          = ""
)

// PhotoCapture is the live camera. PhotoTaken receives each photo; Done runs when the person presses «Done».
// The camera opens when the component is drawn and closes when it leaves the screen.
type PhotoCapture struct {
	Element // value embed — NEVER pointer (TinyGo heap constraint)

	PhotoTaken func(photo []byte)
	Done       func()

	stream  *media.Stream
	videoID string
	ready   *SignalBool
	status  *SignalString
}

func (c *PhotoCapture) WidgetName() widget.Name { return NamePhotoCapture }
func (c *PhotoCapture) WidgetKind() widget.Kind { return widget.Region }

// Init asks for the camera; the browser shows its permission prompt the first time. Calling it again
// (the screen came back) asks again: the stream was stopped when the component left.
func (c *PhotoCapture) Init(ctx Ctx) {
	if c.status == nil {
		c.ready = NewBool(false)
		c.status = NewString("")
		c.videoID = NewElement("video").GetID()
	}
	c.ready.Set(false)
	c.status.Set(lang.Translate(textCameraStarting).String())
	if ctx != nil {
		ctx.OnCleanup(c.close)
	}
	go c.open()
}

// Render draws the video, the buttons and the status line.
func (c *PhotoCapture) Render() *Element {
	return NewElement("section").Set(clsRoot.AsAttr()).
		Child(
			NewElement("video").ID(c.videoID).Set(clsVideo.AsAttr()).
				Attr(attrAutoplay, attrOn).Attr(attrMuted, attrOn).Attr(attrPlaysInline, attrOn),
			NewElement("div").Set(clsBar.AsAttr()).Child(
				NewElement("button").Set(clsShoot.AsAttr()).
					Attr("type", "button").
					BindAttrFunc("aria-disabled", c.disabled).
					Child(camera.Ref.Render(string(clsIcon))).
					Text(lang.Translate(textTakePhoto).String()).
					OnClick(func(Event) { c.TakePhoto() }),
				NewElement("button").Set(clsDone.AsAttr()).
					Attr("type", "button").
					Text(lang.Translate(textDone).String()).
					OnClick(func(Event) { c.finish() }),
			),
			NewElement("p").Set(clsStatus.AsAttr()).
				Attr("role", "status").
				BindText(c.status),
		)
}

// TakePhoto takes one photo of what the video shows now and hands it to PhotoTaken. It does nothing
// while the camera is not ready, so a press before the camera opens is not an error.
func (c *PhotoCapture) TakePhoto() {
	if c.ready == nil || !c.ready.Get() {
		return
	}
	go c.shoot()
}

func (c *PhotoCapture) open() {
	stream, err := media.Request(media.Camera())
	if err != nil {
		c.status.Set(lang.Translate(textCameraUnavailable).String())
		return
	}
	if err := stream.AttachTo(*NewElement("video").ID(c.videoID)); err != nil {
		stream.Stop()
		c.status.Set(lang.Translate(textCameraUnavailable).String())
		return
	}
	c.stream = stream
	c.ready.Set(true)
	c.status.Set(lang.Translate(textCameraReady).String())
}

func (c *PhotoCapture) shoot() {
	photo, err := c.stream.TakePhoto()
	if err != nil {
		c.status.Set(lang.Translate(textPhotoFailed).String())
		return
	}
	c.status.Set(lang.Translate(textPhotoTaken).String())
	if c.PhotoTaken != nil {
		c.PhotoTaken(photo)
	}
}

func (c *PhotoCapture) finish() {
	c.close()
	if c.Done != nil {
		c.Done()
	}
}

// close stops the camera; the light on the device turns off.
func (c *PhotoCapture) close() {
	if c.stream != nil {
		c.stream.Stop()
		c.stream = nil
	}
	if c.ready != nil {
		c.ready.Set(false)
	}
}

func (c *PhotoCapture) disabled() string {
	if c.ready.Get() {
		return "false"
	}
	return "true"
}
```

Create `photocapture/svg.go` — exactly:
```go
//go:build !wasm

package photocapture

import (
	"webtyp.com/icons/camera"
	"webtyp.com/svg/sprite"
)

// IconSvg hands the camera glyph to the sprite; the browser only receives the id the button references.
func (c *PhotoCapture) IconSvg() *sprite.Sprite {
	return sprite.NewSprite(camera.Def())
}
```

Create `photocapture/css.go` — exactly:
```go
//go:build !wasm

package photocapture

import (
	"webtyp.com/css"
	"webtyp.com/widget/style"
)

// RenderCSS: the video fills the width at 4:3 (the shape of an endoscope's picture), the buttons sit under it,
// «Take photo» is the action (primary), «Done» is secondary, the status is small muted text.
func (c *PhotoCapture) RenderCSS() *css.Stylesheet {
	return style.For(c).
		Root(style.Stack(style.Space2)).
		Part(PartVideo, style.MediaBox(style.Aspect4x3), style.Round(style.RadiusMd)).
		Part(PartBar, style.Row(style.Space2)).
		Part(PartShoot, style.Button(style.Primary)).
		Part(PartIcon, style.IconBox(style.IconMd)).
		Part(PartDone, style.Button(style.Secondary)).
		Part(PartStatus, style.Glyph(style.Subtle), style.FontSize(style.TextSm)).
		Stylesheet()
}
```

Register it in `conformance_test.go` (all three places, skill **components**) — this patch:
```diff
--- a/conformance_test.go
+++ b/conformance_test.go
@@ -29,6 +29,7 @@
 	"webtyp.com/components/languagepicker"
 	"webtyp.com/components/modaldialog"
 	"webtyp.com/components/pagedots"
+	"webtyp.com/components/photocapture"
 	"webtyp.com/components/scheduleeditor"
 	"webtyp.com/components/searchbar"
 	"webtyp.com/components/segmentedcontrol"
@@ -37,9 +38,9 @@
 	"webtyp.com/components/statgrid"
 	"webtyp.com/components/stepaccordion"
 	"webtyp.com/components/stepindicator"
+	"webtyp.com/components/tapinfotip"
 	"webtyp.com/components/targethour"
 	"webtyp.com/components/targetlist"
-	"webtyp.com/components/tapinfotip"
 	"webtyp.com/components/themetoggle"
 	"webtyp.com/components/weekgrid"
 	"webtyp.com/components/yeargrid"
@@ -350,6 +351,7 @@
 		&herobanner.HeroBanner{},
 		&infobar.InfoBar{},
 		&modaldialog.ModalDialog{},
+		&photocapture.PhotoCapture{},
 		&scheduleeditor.ScheduleEditor{Zone: time.MachineZone()},
 		&searchbar.SearchBar{},
 		&selectsearch.SelectSearch{},
@@ -396,6 +398,7 @@
 		"herobanner":       &herobanner.HeroBanner{},
 		"infobar":          &infobar.InfoBar{},
 		"modaldialog":      &modaldialog.ModalDialog{},
+		"photocapture":     &photocapture.PhotoCapture{},
 		"scheduleeditor":   &scheduleeditor.ScheduleEditor{Zone: time.MachineZone()},
 		"searchbar":        &searchbar.SearchBar{},
 		"selectsearch":     &selectsearch.SelectSearch{},
```

## Stage 2 — behaviour tests
Create `photocapture/photocapture_ui_wasm_test.go` — exactly (the test page has no camera: the camera never becomes
ready, which is also what the doctor sees while the browser asks for permission or the capture card is unplugged):
```go
//go:build wasm

package photocapture_test

import (
	"testing"

	"webtyp.com/components/photocapture"
	"webtyp.com/dom"
	"webtyp.com/widget"
	"webtyp.com/dom/domtest"
)

// sel is the CSS selector of a part of the component.
func sel(p widget.Part) string {
	return "." + photocapture.NamePhotoCapture.Class(p).String()
}

// The test page has no camera, so the camera never becomes ready: this is the state the doctor
// sees while the browser asks for permission, or when the capture card is unplugged.
func TestPhotoCapture_ShutterWaitsForTheCamera(t *testing.T) {
	domtest.Mount(t, "app")
	taken := 0
	c := &photocapture.PhotoCapture{PhotoTaken: func([]byte) { taken++ }}
	if err := dom.Render("app", c); err != nil {
		t.Fatalf("Render: %v", err)
	}
	shoot, ok := domtest.Query(sel(photocapture.PartShoot))
	if !ok {
		t.Fatal("no «Take photo» button")
	}
	if got := shoot.GetAttr("aria-disabled"); got != "true" {
		t.Fatalf("«Take photo» aria-disabled = %q before the camera is ready, want \"true\"", got)
	}
	domtest.Fire(sel(photocapture.PartShoot), "click")
	c.TakePhoto() // the joystick path
	if taken != 0 {
		t.Fatalf("PhotoTaken called %d times without a camera, want 0", taken)
	}
}

func TestPhotoCapture_DoneCallsDone(t *testing.T) {
	domtest.Mount(t, "app")
	done := 0
	c := &photocapture.PhotoCapture{Done: func() { done++ }}
	if err := dom.Render("app", c); err != nil {
		t.Fatalf("Render: %v", err)
	}
	domtest.Fire(sel(photocapture.PartDone), "click")
	if done != 1 {
		t.Fatalf("Done called %d times, want 1", done)
	}
}

func TestPhotoCapture_StatusIsAnnounced(t *testing.T) {
	domtest.Mount(t, "app")
	c := &photocapture.PhotoCapture{}
	if err := dom.Render("app", c); err != nil {
		t.Fatalf("Render: %v", err)
	}
	status, ok := domtest.Query(sel(photocapture.PartStatus))
	if !ok {
		t.Fatal("no status line")
	}
	if got := status.GetAttr("role"); got != "status" {
		t.Fatalf("status role = %q, want \"status\"", got)
	}
}
```
Add to `docs/TESTS.md` (header `| Test | Rule |`):
```
| [TestPhotoCapture_ShutterWaitsForTheCamera](../photocapture/photocapture_ui_wasm_test.go) | no photo, and «Take photo» disabled, until the camera is ready |
| [TestPhotoCapture_DoneCallsDone](../photocapture/photocapture_ui_wasm_test.go) | «Done» closes the camera and tells the screen |
| [TestPhotoCapture_StatusIsAnnounced](../photocapture/photocapture_ui_wasm_test.go) | what happened is read by screen readers |
```

## Stage 3 — translations
Run `langc sync .`. The seven keys of `photocapture.go` get these values (order of `languages`: es, zh, hi, ar, pt, fr, de, ru):
```json
    "Take photo": ["Tomar foto", "拍照", "फ़ोटो लें", "التقاط صورة", "Tirar foto", "Prendre une photo", "Foto aufnehmen", "Сделать снимок"],
    "Done": ["Listo", "完成", "हो गया", "تم", "Concluído", "Terminé", "Fertig", "Готово"],
    "Starting the camera": ["Abriendo la cámara", "正在启动相机", "कैमरा शुरू हो रहा है", "جارٍ تشغيل الكاميرا", "Abrindo a câmera", "Ouverture de la caméra", "Kamera wird gestartet", "Запуск камеры"],
    "Camera ready": ["Cámara lista", "相机已就绪", "कैमरा तैयार", "الكاميرا جاهزة", "Câmera pronta", "Caméra prête", "Kamera bereit", "Камера готова"],
    "Photo taken": ["Foto tomada", "已拍照", "फ़ोटो ली गई", "تم التقاط الصورة", "Foto tirada", "Photo prise", "Foto aufgenommen", "Снимок сделан"],
    "Camera unavailable. You can drop the photos on the attachments field.": ["Cámara no disponible. Puedes soltar las fotos en el campo de adjuntos.", "相机不可用。您可以将照片拖放到附件栏。", "कैमरा उपलब्ध नहीं है। आप फ़ोटो को अनुलग्नक फ़ील्ड पर छोड़ सकते हैं।", "الكاميرا غير متاحة. يمكنك إفلات الصور في حقل المرفقات.", "Câmera indisponível. Você pode soltar as fotos no campo de anexos.", "Caméra indisponible. Vous pouvez déposer les photos dans le champ des pièces jointes.", "Kamera nicht verfügbar. Sie können die Fotos im Anhangsfeld ablegen.", "Камера недоступна. Вы можете перетащить фотографии в поле вложений."],
    "Could not take the photo": ["No se pudo tomar la foto", "无法拍照", "फ़ोटो नहीं ली जा सकी", "تعذّر التقاط الصورة", "Não foi possível tirar a foto", "Impossible de prendre la photo", "Foto konnte nicht aufgenommen werden", "Не удалось сделать снимок"],
```
`langc sync .` also reports keys of other components that were already untranslated before this plan (96 keys with an
empty value in some language, and reuse warnings in `scheduleeditor`): fill them and decompose the repeated phrases as
skill **langc** says, because this plan touches the dictionary. `langc sync .` must end with zero untranslated keys and
zero reuse warnings.

## Stage 4 — documentation
`photocapture/README.md`: what it is (one line), the example of the package comment complete, the parts table
(`video`, `bar`, `shoot`, `icon`, `done`, `status`), and «the screen wires any other trigger to `TakePhoto`».
Add the component to the components table of the root `README.md`.

## Delivery check
```bash
gotest
```
It must pass (native, browser and conformance). A PR that does not compile, or whose tests could not run, is a failed delivery.

| Stage | Files |
|---|---|
| 1 | `photocapture/photocapture.go`, `photocapture/svg.go`, `photocapture/css.go`, `conformance_test.go`, `go.mod`, `go.sum` |
| 2 | `photocapture/photocapture_ui_wasm_test.go`, `docs/TESTS.md` |
| 3 | `lang.json` |
| 4 | `photocapture/README.md`, `README.md` |
