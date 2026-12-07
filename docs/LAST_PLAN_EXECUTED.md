# Plan F3: `webtyp/components/mediaviewer`

## Ecosystem search
- `webtyp/components` no tiene ningún visor de documentos/medios (`photocapture` captura cámara; `contentcard` muestra texto/tarjetas).
- `webtyp/icons/printer` (F1) aporta el ícono de impresora y `webtyp/print` (F2b) ejecuta la impresión directa.
- **Decisión:** nuevo subpaquete `webtyp/components/mediaviewer` (D2, D4, D5 de `VIEW_AND_PRINT_MASTER_PLAN.md`).

## Puerta de diseño (`api-design`)
1. **Prior art:** visor nativo del navegador en `<iframe>` (Chrome/Edge/Firefox/Safari escritorio), fallback nativo `target="_blank"` en Android (`navigator.pdfViewerEnabled == false`) e iOS/iPadOS (WebKit limita `<iframe>` PDF a página 1), `<img/>` y `<video controls playsinline/>`.
2. **Novice-name test:** `mediaviewer.New()`, `viewer.Show(mediaviewer.PDF(label, bytes))`, `mediaviewer.Image(label, url)`, `mediaviewer.Video(label, url)`, `viewer.Clear()`, `viewer.Print()`.
3. **Complexity ledger:** +1 componente, +0 caminos paralelos; un solo visor para imagen, PDF y video en todo módulo.
4. **Where:** `webtyp/components/mediaviewer` (registra `RenderCSS`, `IconSvg`, `RenderJS` con `BlobMedia: true`, y las 3 entradas en `components/conformance_test.go`).
5. **What it deletes:** nada (capacidad nueva del framework).

## Verificación
- `langc sync .` + `gotest` en `webtyp/components` (con `replace` locales hacia `../icons`, `../js`, `../print`).
EOF
