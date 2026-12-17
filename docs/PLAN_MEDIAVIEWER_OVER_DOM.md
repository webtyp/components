# PLAN — `mediaviewer` sin su copia de `blob:`: usa `dom`

> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> Termina solo: cuando la verificación final pase, no preguntes nada; deja el resultado en tu archivo de trabajo.

Master: `webtyp/docs/CARD_SPLIT_PUBLISH_MASTER_PLAN.md` (D2, parte de F2). Ejecución local, **sin publicar**. Plan 3 de 4: antes tienen que estar hechos `webtyp/dom/docs/PLAN_PRINT_PRIMITIVES.md` y `webtyp/print/docs/PLAN_OVER_DOM.md`.

Los otros `docs/PLAN*.md` de este repo son de otras olas: no los toques. `mediaviewer/` tiene cambios sin commit de la ola «HTML con estilos bajo CSP» (`README.md`, `css.go`, `mediaviewer.go`, `mediaviewer_test.go`, `mediaviewer_wasm_test.go`, `htmlstyle.go` nuevo). **No los reviertas**: trabaja encima.

## Herramientas
```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```
`go.mod` ya tiene `replace webtyp.com/dom => ../dom` y `replace webtyp.com/print => ../print`. No lo toques.

## Por qué
`mediaviewer/blob_wasm.go` (con `syscall/js`) y `blob_nowasm.go` son una copia de `dom.FileURL`/`ReleaseFileURL` más una consulta al navegador (`supportsInlinePDF`). Hoy las tres cosas están en `dom` (plan 1), con su versión nativa. Borrar el par quita la copia y dos archivos con etiqueta.

Fuera de alcance, no los muevas aquí: `mediaviewer/css.go`, `svg.go` y `js.go` todavía llevan `//go:build !wasm`. Pasan a `buildassets/` en otra fase del master (F2).

## APIs usadas (`webtyp/dom` local; `mediaviewer.go` importa `dom` con punto)
| Símbolo | Firma | En nativo |
|---|---|---|
| `FileURL` | `func FileURL(data []byte, mime string) string` | `""` |
| `ReleaseFileURL` | `func ReleaseFileURL(url string)` | no hace nada |
| `SupportsInlinePDF` | `func SupportsInlinePDF() bool` | `true` |

Si una firma no coincide con esta tabla, detente y escribe el símbolo en tu archivo de trabajo. Nunca la adaptes adivinando.

## Etapa 1 — `mediaviewer.go` usa `dom`
- **Borra** `mediaviewer/blob_wasm.go` y `mediaviewer/blob_nowasm.go`.
- En `mediaviewer/mediaviewer.go`, agrega después del bloque `const ( PartHeader … )`:
```go
const (
	pdfMagic = "%PDF-"
	pdfMIME  = "application/pdf"
	htmlMIME = "text/html;charset=utf-8"
)

// isPDF reports whether data starts with the PDF header: anything else is never framed.
func isPDF(data []byte) bool {
	return len(data) >= len(pdfMagic) && string(data[:len(pdfMagic)]) == pdfMagic
}
```
- En `Show`, cambia el `switch` por:
```go
	switch item.kind {
	case kindPDF:
		if isPDF(item.pdf) {
			v.blobURL = FileURL(item.pdf, pdfMIME)
		}
	case kindHTML:
		var page []byte
		page, v.htmlCSS = liftStyles(item.html)
		if len(page) > 0 {
			v.blobURL = FileURL(page, htmlMIME)
		}
	}
```
- En `revokeBlob`, cambia `revokeBlobURL(v.blobURL)` por `ReleaseFileURL(v.blobURL)`.
- En `canInlinePDF`, cambia `return supportsInlinePDF()` por `return SupportsInlinePDF()`.
- En el campo `inlinePDF`, cambia el comentario a `// nil => SupportsInlinePDF() (dom)`.

Comprobar: `grep -rn "createPDFBlobURL\|createHTMLBlobURL\|revokeBlobURL\|supportsInlinePDF\|syscall/js" mediaviewer/` no da resultados. Commit.

## Etapa 2 — tests nativos
En nativo, `FileURL` da `""`, así que el `src` del iframe ya no es `blob:pdf` ni `blob:html` (eran valores inventados de `blob_nowasm.go`). En `mediaviewer/mediaviewer_test.go`:
- Cambia `if !strings.Contains(out, "<iframe") || !strings.Contains(out, "src='blob:pdf'") {` por `if !strings.Contains(out, "<iframe") {`.
- Cambia `if !strings.Contains(out, "<iframe") || !strings.Contains(out, "src='blob:html'") {` por `if !strings.Contains(out, "<iframe") {`.
- Lo demás no cambia: `v.Print()` sobre un PDF válido sigue devolviendo `nil`, porque `print.PDF` valida y `dom.PrintFile` no hace nada en nativo.

Comprobar: `grep -rn "blob:pdf\|blob:html" mediaviewer/` no da resultados. Commit.

## Etapa 3 — documentación
En `mediaviewer/README.md`, en la viñeta **Mobile without inline PDF**, agrega al final: «Which browsers can is `dom.SupportsInlinePDF()`; the `blob:` URLs come from `dom.FileURL`.» Commit.

## Verificación
- `gotest` en `webtyp/components`, en verde. El gate `sides` puede seguir fallando por los `css.go`, `svg.go` y `js.go` de otros componentes (fase F2 del master). Anota en tu archivo de trabajo la lista exacta que muestra `sides`, y confirma que **no** aparece ningún `mediaviewer/blob_*`.
- `gotest` en `webtyp/dom` y `webtyp/print`, todavía en verde.
- **No publicar.** Escribe el resultado en tu archivo de trabajo.

| Etapa | Archivos |
|---|---|
| 1 | `mediaviewer/mediaviewer.go`; se borran `mediaviewer/blob_wasm.go` y `mediaviewer/blob_nowasm.go` |
| 2 | `mediaviewer/mediaviewer_test.go` |
| 3 | `mediaviewer/README.md` |
