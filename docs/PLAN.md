# PLAN — mediaviewer: el documento HTML se ve y se imprime con sus estilos bajo CSP estricta

> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> Termina solo: cuando la verificación final pase, no preguntes nada; deja el resultado en tu archivo de trabajo.

Master: `webtyp/docs/PRINTHTML_CSP_MASTER_PLAN.md` (D2, D3). Ejecución local. Antes: fases 3 (`dom`) y 4 (`print`). Los otros `docs/PLAN_*.md` de este repo son de otras olas: no los toques.

## Herramientas
```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```
`go.mod`: `replace webtyp.com/dom => ../dom` y `replace webtyp.com/print => ../print` (copias locales con `OnLoad`/`ApplyFrameStyles`/`PrintFrame` y sin `print.HTML`). Nunca escribas `go.sum` a mano: `go mod tidy`.

## Por qué
El comprobante HTML se muestra en un iframe `blob:` que hereda `style-src 'self'`: su `<style>` no se aplica y se ve en Times, sin negrita ni centrado. `dom` ahora lo aplica por CSSOM (`Reference.ApplyFrameStyles`) y lo imprime así (`Reference.PrintFrame`).

## APIs usadas (de la copia local de `webtyp.com/dom`)
| Símbolo | Firma |
|---|---|
| `(*Element) OnLoad` | `func (b *Element) OnLoad(h func(Event)) *Element` |
| `(*Element) Ref` | `func (b *Element) Ref() (Reference, bool)` |
| `Reference.ApplyFrameStyles` | `ApplyFrameStyles()` |
| `Reference.PrintFrame` | `PrintFrame()` |
Si una firma difiere, detente y anótalo; no adaptes adivinando.

## Etapa 1 — `mediaviewer/mediaviewer.go`
1. En `type MediaViewer struct`, después de `blobURL string`, agrega:
```go
	htmlFrame *Element // the iframe showing the current HTML document; nil when none is on screen
```
2. En `renderBody`, reemplaza el `case kindHTML:` por:
```go
	case kindHTML:
		frame := NewElement("iframe").
			Set(clsFrame.AsAttr()).
			Attr("title", v.title.Get()).
			Attr("src", v.blobURL)
		// The document arrives in a blob: frame that inherits the app's style-src 'self':
		// its <style> only applies through CSSOM, each time it loads.
		frame.OnLoad(func(Event) {
			if ref, ok := frame.Ref(); ok {
				ref.ApplyFrameStyles()
			}
		})
		v.htmlFrame = frame
		return frame
```
3. En `Show`, al principio (antes de crear el nuevo blob), agrega `v.htmlFrame = nil`.
4. En `Print`, reemplaza `case kindHTML: return print.HTML(v.current.html)` por:
```go
	case kindHTML:
		if v.htmlFrame == nil {
			return errHTMLNotShown
		}
		ref, ok := v.htmlFrame.Ref()
		if !ok {
			return errHTMLNotShown
		}
		ref.PrintFrame()
		return nil
```
y declara, junto a las demás variables del paquete:
```go
// errHTMLNotShown: Print was asked for an HTML document whose frame is not on the page.
var errHTMLNotShown = fmt.Err("document", "not", "shown")
```
5. El campo `html []byte` de `Item` sigue (lo usa `createHTMLBlobURL`). Comentario de `Print`: «Print sends the shown PDF or image to webtyp.com/print, and prints the shown HTML document from its own frame.»

Comprobar: `grep -rn "print.HTML" .` → vacío.

## Etapa 2 — tests en `mediaviewer/mediaviewer_wasm_test.go` (agregar al final)
```go
// An HTML document's <style> is applied through CSSOM when its frame loads, so a strict CSP does
// not leave it unstyled.
func TestMediaViewerHTMLFrameAppliesItsStylesOnLoad(t *testing.T) {
	doc := js.Global().Get("document")
	mount := doc.Call("createElement", "div")
	mount.Set("id", "mv-html")
	doc.Get("body").Call("appendChild", mount)
	t.Cleanup(func() { mount.Call("remove") })

	v := New()
	v.Show(HTML("", []byte("<!doctype html><html><head><style>p{margin:0}</style></head><body><p>ok</p></body></html>")))
	if err := dom.Render("mv-html", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	frame := mount.Call("querySelector", "."+string(clsFrame))
	inner := frame.Get("contentDocument")
	style := inner.Call("createElement", "style")
	style.Set("textContent", "p{margin:0}")
	inner.Get("head").Call("appendChild", style)

	frame.Call("dispatchEvent", js.Global().Get("Event").New("load"))

	if inner.Get("adoptedStyleSheets").Length() != 1 {
		t.Fatal("the frame's <style> is adopted when it loads")
	}
}

// «Print» on an HTML document prints the frame that shows it, once.
func TestMediaViewerPrintsTheShownHTMLFrame(t *testing.T) {
	doc := js.Global().Get("document")
	mount := doc.Call("createElement", "div")
	mount.Set("id", "mv-html-print")
	doc.Get("body").Call("appendChild", mount)
	t.Cleanup(func() { mount.Call("remove") })

	v := New()
	v.Show(HTML("", []byte("<!doctype html><html><body>ok</body></html>")))
	if err := dom.Render("mv-html-print", v); err != nil {
		t.Fatalf("Render: %v", err)
	}
	frame := mount.Call("querySelector", "."+string(clsFrame))
	printed := 0
	frame.Get("contentWindow").Set("print", js.FuncOf(func(js.Value, []js.Value) any { printed++; return nil }))

	if err := v.Print(); err != nil {
		t.Fatalf("Print: %v", err)
	}
	if printed != 1 {
		t.Fatalf("print called %d times, want 1", printed)
	}
}
```
En `mediaviewer_test.go` (no wasm) agrega:
```go
func TestMediaViewerPrintOfHTMLNotOnScreenFails(t *testing.T) {
	v := New()
	v.Show(HTML("", []byte("<!doctype html><html><body>ok</body></html>")))
	if err := v.Print(); err == nil {
		t.Fatal("printing an HTML document whose frame is not on the page reports an error")
	}
}
```
(fuera del navegador `Ref()` devuelve `ok == false` o `htmlFrame` es nil: ambos caminos devuelven `errHTMLNotShown`). Revisa el `package` de `mediaviewer_test.go` y usa el mismo.

## Etapa 3 — traducciones
`fmt.Err("document", "not", "shown")` usa palabras del diccionario: corre `langc sync .` (instala `go install webtyp.com/lang/cmd/langc@latest`) y llena toda columna vacía que reporte; cero claves sin traducir y cero avisos de reutilización.

## Etapa 4 — documentación
`mediaviewer/README.md` (inglés): «An HTML item is shown in a `blob:` frame; its `<style>` is applied through CSSOM on load (`dom` `Reference.ApplyFrameStyles`) and Print prints that same frame (`PrintFrame`), so it keeps its look under `style-src 'self'`.» Comentario del paquete: «print button whenever the shown item is printable (PDF, HTML or image)».

## Verificación
`gotest` verde en `webtyp/components`. No publicar.

| Etapa | Archivos |
|---|---|
| 1 | `go.mod`, `mediaviewer/mediaviewer.go` |
| 2 | `mediaviewer/mediaviewer_wasm_test.go`, `mediaviewer/mediaviewer_test.go` |
| 3 | `lang.json` |
| 4 | `mediaviewer/README.md` |
