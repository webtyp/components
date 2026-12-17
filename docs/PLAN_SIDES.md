# PLAN — `components` sin etiquetas `wasm` (gate `sides`)

> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> Termina solo: cuando la verificación final pase, no preguntes nada; deja el resultado en tu archivo de trabajo.

Master: `webtyp/docs/CARD_SPLIT_PUBLISH_MASTER_PLAN.md` (D2, fase F2b). Ejecución local, **sin publicar**. Plan 4 de 4: antes tienen que estar hechos, en orden, `webtyp/dom/docs/PLAN_PRINT_PRIMITIVES.md`, `webtyp/print/docs/PLAN_OVER_DOM.md` y `webtyp/components/docs/PLAN_MEDIAVIEWER_OVER_DOM.md`.

Los otros `docs/PLAN*.md` de este repo son de otras olas: no los toques. Hay cambios sin commit de otras olas en este repo (`git status`): **no los reviertas**, trabaja encima. Nunca uses `git stash`, `git reset`, `git restore` ni `git checkout -- <archivo>`. Haz commit al final de cada etapa.

## Herramientas
```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```
`go.mod` ya tiene `replace` de `dom`, `print` y `widgetstyle` a las copias locales, y `webtyp.com/buildassets v0.0.1` como dependencia indirecta. Nunca escribas líneas de `go.mod` o `go.sum` a mano: solo `go mod tidy`.

## Por qué
`gotest` falla en `sides` porque archivos que no son test llevan `//go:build wasm` o `!wasm`. La regla (skill **project-layout** «Sides», skill **components**) dice dónde va cada cosa:
- Los productores de assets (`css.go`, `svg.go`, `js.go`) van a `<componente>/buildassets/`, sin etiqueta, como funciones de paquete: `func RenderCSS() *css.Stylesheet`, `func IconSvg() *sprite.Sprite`, `func RenderJS() []*js.Script`. `sitec` los encuentra por el nombre del archivo, como ya hace con `peripheralcheck`, `photocapture` y `statusbutton`. Quitar solo la etiqueta no sirve, porque importan `css`, `widgetstyle` y `js`, que son de tiempo de build, y `sitec` rechaza una página que los alcanza.
- Los pares `wasm`/`!wasm` que hablan con el navegador pasan a ser **un solo archivo sin etiqueta** sobre `dom`, que ya trae la versión nativa (plan 1). Nada va a `frontend/`.
- Los tests que solo comprueban CSS, clases o el pareo markup↔hoja se **borran**: la skill **testing** dice «Do not test: the look — CSS declarations, … class strings» y que la guarda estructural va una sola vez por repo (`conformance_test.go`). Además, un test interno de `X` no puede importar `X/buildassets`, porque sería un ciclo de imports.

## Etapa 1 — productores de assets a `buildassets/` (38 paquetes)
Para cada fila de la tabla, y para cada archivo que lista:
1. `mkdir -p <paquete>/buildassets && git mv <paquete>/<archivo> <paquete>/buildassets/<archivo>`.
2. En el archivo movido:
   - borra la línea `//go:build !wasm` y la línea en blanco que la sigue;
   - cambia `package <paquete>` por `package buildassets`;
   - agrega el import `"webtyp.com/components/<paquete>"`;
   - cambia el método por una función de paquete: `func (r *<Tipo>) RenderCSS() *css.Stylesheet {` → `func RenderCSS() *css.Stylesheet {`, y lo mismo con `IconSvg` y `RenderJS`;
   - el único uso del receptor (`widgetstyle.For(r)`) pasa a `widgetstyle.For(&<paquete>.<Tipo>{})`;
   - todo identificador **exportado** del paquete que el archivo usaba sin calificar (`PartRow`, `NameX`, `ClsSsIcon`…) pasa a `<paquete>.<Identificador>`. El compilador los lista como `undefined: X`. Si el identificador es exportado en `<paquete>`, califícalo. Si no lo es, aplica la tabla «Casos especiales».

| Paquete | Tipo | Archivos |
|---|---|---|
| `actionbutton` | `ActionButton` | `css.go` |
| `agedate` | `AgeDate` | `css.go` |
| `assistantpanel` | `AssistantPanel` | `css.go` |
| `bubblethread` | `BubbleThread` | `css.go` |
| `calendarslider` | `CalendarSlider` | `css.go`, `svg.go` |
| `cellgrid` | `CellGrid` | `css.go` |
| `chipgrid` | `ChipGrid` | `css.go` |
| `composebar` | `ComposeBar` | `css.go` |
| `contentcard` | `ContentCard` | `css.go` |
| `countbadge` | `CountBadge` | `css.go` |
| `datatable` | `DataTable` | `css.go` |
| `floatbar` | `FloatBar` | `css.go` |
| `footerbutton` | `FooterButton` | `css.go` |
| `herobanner` | `HeroBanner` | `css.go` |
| `inboxlist` | `InboxList` | `css.go` |
| `infobar` | `InfoBar` | `css.go`, `svg.go` |
| `languagepicker` | `LanguagePicker` | `css.go`, `svg.go` |
| `mediaviewer` | `MediaViewer` | `css.go`, `js.go`, `svg.go` |
| `modaldialog` | `ModalDialog` | `css.go` |
| `pagedots` | `PageDots` | `css.go` |
| `presencelist` | `PresenceList` | `css.go` |
| `scheduleeditor` | `ScheduleEditor` | `css.go`, `svg.go` |
| `searchbar` | `SearchBar` | `css.go`, `svg.go` |
| `segmentedcontrol` | `SegmentedControl` | `css.go` |
| `selectsearch` | `SelectSearch` | `css.go`, `svg.go` |
| `sitenav` | `SiteNav` | `css.go`, `js.go`, `svg.go` |
| `statgrid` | `StatGrid` | `css.go` |
| `stepaccordion` | `StepAccordion` | `css.go` |
| `stepindicator` | `StepIndicator` | `css.go` |
| `tapinfotip` | `TapInfotip` | `css.go`, `svg.go` |
| `targetdate` | `TargetDate` | `css.go`, `svg.go` |
| `targethour` | `TargetHour` | `css.go`, `svg.go` |
| `targetlist` | `TargetList` | `css.go`, `svg.go` |
| `themetoggle` | `ThemeToggle` | `css.go`, `svg.go` |
| `thumbstrip` | `ThumbStrip` | `css.go` |
| `usermenu` | `UserMenu` | `css.go` |
| `weekgrid` | `WeekGrid` | `css.go` |
| `yeargrid` | `YearGrid` | `css.go` |

**Métodos auxiliares `sheet()`** (`scheduleeditor`, `selectsearch`, `targetdate`, `targethour`, `targetlist`): `func (r *<Tipo>) sheet() *widgetstyle.Sheet` pasa a `func sheet() *widgetstyle.Sheet`, con el mismo cambio del receptor, y `RenderCSS` queda `return sheet().Stylesheet()`.

**Casos especiales** (identificadores no exportados que usa un productor):
| Archivo | Uso | Qué hacer |
|---|---|---|
| `calendarslider/svg.go` | `iconCalendar` | En `calendarslider/calendarslider.go`, renómbralo a `IconCalendar`, con el comentario `// IconCalendar is the calendar glyph; its geometry is in buildassets/svg.go.`, y actualiza todos sus usos. En `svg.go`: `calendarslider.IconCalendar`. |
| `searchbar/svg.go` | `iconMagnifier` | Igual: `IconMagnifier` en `searchbar/searchbar.go` (su comentario ya dice que lo registra `svg.go`). |
| `selectsearch/svg.go` | `iconArrowDown` | Igual: `IconArrowDown` en `selectsearch/selectsearch.go`. |
| `sitenav/svg.go` | `iconMenu`, `iconClose` | Igual: `IconMenu` e `IconClose` en `sitenav/sitenav.go`. |
| `selectsearch/css.go`, `targetdate/css.go`, `targethour/css.go`, `targetlist/css.go` | `listgap.Apply`, `listgap.MobileOpts`, `listselect.ApplyRow`, `listselect.ApplyEdgeTag`, `listselect.ApplyHeader` | Ver etapa 2. |

Comprobar: `grep -rln --include=*.go -E '^//go:build .*wasm' . | grep -v _test.go | grep -E '/(css|svg|js)\.go$'` no da resultados. Commit.

## Etapa 2 — ayudantes de estilos compartidos: `listselect` y `listgap`
**`listselect/css.go`** no es un productor: son ayudantes (`ApplyRow`, `ApplyEdgeTag`, `ApplyHeader`) que usan otros `css.go`.
1. `git mv listselect/css.go listselect/buildassets/rows.go`. El nombre no es `css.go` a propósito: `sitec` solo lee `css.go`, `svg.go` y `js.go`, y este archivo no declara `RenderCSS`.
2. En `rows.go`: borra la etiqueta, usa `package buildassets`, borra el import de `webtyp.com/css` y la línea `var _ = css.Mobile` con su comentario (la suite de conformidad solo permite `webtyp.com/css` en archivos `css.go`), y agrega el import `"webtyp.com/components/listselect"`.
3. Las 8 partes que usa pasan a exportadas en `listselect/listselect.go`. Reemplaza el bloque `const (` de la línea 209 y su comentario por:
```go
// Part names for the selection chrome. The host passes only its widget Name, and listselect derives the classes
// from it (RowOf, Header); they are exported only so listselect/buildassets styles the same parts.
const (
	PartSelHeader      = widget.Part("sel-header")
	PartSelCheck       = widget.Part("sel-check")
	PartSelCheckTrash  = widget.Part("sel-check-trash")
	PartSelCheckPencil = widget.Part("sel-check-pencil")
	PartSelAll         = widget.Part("sel-all")
	PartSelAllIcon     = widget.Part("sel-all-icon")
	PartSelCount       = widget.Part("sel-count")
	PartSelSpacer      = widget.Part("sel-spacer")
)
```
   Renombra cada uso en `listselect/` (`partHeader`→`PartSelHeader`, `partCheck`→`PartSelCheck`, `partCheckTrash`→`PartSelCheckTrash`, `partCheckPencil`→`PartSelCheckPencil`, `partAll`→`PartSelAll`, `partAllIcon`→`PartSelAllIcon`, `partAllCount`→`PartSelCount`, `partAllSpacer`→`PartSelSpacer`). En `rows.go` usa `listselect.PartSel…`. Comprobar: `grep -rn "partHeader\|partCheck\|partAll" listselect/` no da resultados.
4. En `selectsearch`, `targetdate`, `targethour` y `targetlist`, dentro de `buildassets/css.go`: el import `"webtyp.com/components/listselect"` pasa a `listselectbuildassets "webtyp.com/components/listselect/buildassets"`, y `listselect.ApplyRow`, `ApplyEdgeTag` y `ApplyHeader` pasan a `listselectbuildassets.…`.

**`listgap/listgap.go`** es una librería entera de tiempo de build: solo la usan los `css.go` de arriba. Borra su `//go:build !wasm` y la línea en blanco, y agrega después de `package listgap`:
```go
import _ "webtyp.com/buildassets" // build-time library: only buildassets/ code may import it (project-layout «Sides»)
```
Deja el import existente de `widget` y `widgetstyle` como un segundo bloque `import (…)`, o únelos en uno solo. Ejecuta `go mod tidy` (`webtyp.com/buildassets` deja de ser indirecta).

Comprobar: `grep -rn '^//go:build' listgap listselect --include=*.go | grep -v _test.go` no da resultados. Commit.

## Etapa 3 — pares de plataforma a un solo archivo
| Archivos de hoy | Qué hacer |
|---|---|
| `cellgrid/cellgrid_wasm.go` | Bórralo: `bindPointerEvents` está vacía y nadie la llama (`grep -rn bindPointerEvents .` → solo la definición). |
| `bubblethread/bubblethread_wasm.go` + `bubblethread_stub.go` | Borra `bubblethread_stub.go`. En `bubblethread_wasm.go` borra la etiqueta y la línea en blanco, y renómbralo: `git mv bubblethread/bubblethread_wasm.go bubblethread/scroll.go`. `dom.Get` y `ScrollIntoViewInstant` ya existen en nativo y no hacen nada. |
| `targetlist/scroll_wasm.go` + `scroll_stub.go` | Borra los dos. Crea `targetlist/scroll.go` con el código de abajo. `prefers-reduced-motion` ahora lo respeta `dom` (plan 1, etapa 2b). |
| `assistantpanel/storage_wasm.go` + `storage_stub.go` | Borra `storage_stub.go`. En `storage_wasm.go` borra la etiqueta y la línea en blanco, y renómbralo: `git mv assistantpanel/storage_wasm.go assistantpanel/storage.go`. `preferences` ya funciona en nativo (no guarda nada). Los tests, en la etapa 4. |
| `themetoggle/themeswitch_wasm.go` + `themeswitch_backend.go` | Borra `themeswitch_backend.go`. En `themeswitch_wasm.go` borra la etiqueta y la línea en blanco, y renómbralo: `git mv themetoggle/themeswitch_wasm.go themetoggle/themeswitch_init.go`. En el servidor da lo mismo que hoy: `SupportsLightDark()` es `true` (plan 1), `theme.Get()` no encuentra nada y `DarkSchemeActive()` es `false`, así que queda claro. |
| `languagepicker/languagepicker_wasm.go` + `languagepicker_backend.go` | Borra `languagepicker_backend.go`. En `languagepicker_wasm.go` borra la etiqueta y la línea en blanco, y renómbralo: `git mv languagepicker/languagepicker_wasm.go languagepicker/languagepicker_init.go`. Si un test nativo de `languagepicker` falla porque `p.current` no es el idioma de la app, **detente** y escribe en tu archivo de trabajo `🚫 languagepicker · <error literal>`. No lo arregles adivinando. |

`targetlist/scroll.go`:
```go
package targetlist

import "webtyp.com/dom"

// scrollRowIntoView brings the row with id elID into view (dom honours prefers-reduced-motion).
func scrollRowIntoView(elID string) {
	if elID == "" {
		return
	}
	if ref, ok := dom.Get(elID); ok && ref != nil {
		ref.ScrollIntoView()
	}
}
```
Comprobar: `grep -rln --include=*.go -E '^//go:build .*wasm' . | grep -v _test.go` no da resultados. Commit.

## Etapa 4 — tests
**4a. Borrar** (tests del look, skill **testing**). Borra estas funciones de test. Después borra los ayudantes de test que queden sin uso (`classRules`, `ruleBlock`, `ruleContaining`, `classRegex`, `htmlClassRegex`, `htmlClassRegex2`, `cssBlockSetsControlHeight`, `ancestorClasses`, `baseRuleBlock`, `declValue`, `simpleComponent`, `newBadge`…, comprobando cada uno con `grep -rn "<nombre>" <paquete>/`), los imports que el compilador marque y los archivos de test que queden vacíos.
- `actionbutton/button_test.go`: `TestPairMarkupAndStylesheet`
- `bubblethread/bubblethread_test.go`: `TestBubbleThread_RenderCSS`
- `calendarslider/calendarslider_test.go`: `TestPairMarkupAndStylesheet`, `TestNavRowAlwaysVisible`, `TestDaysFillTheirTrack`, `TestMonthNavMatchesEcosystemSize`, `TestCollapseWorksEverywhere`, `TestCollapsedChipIsTopField`
- `composebar/composebar_test.go`: `TestComposeBar_RenderCSS`
- `contentcard/card_test.go`: `TestPairMarkupAndStylesheet`
- `countbadge/countbadge_test.go`: `TestCountBadge_VisibilityIsAState`, `TestCountBadge_BadgeIsOutOfFlow`, `TestPairMarkupAndStylesheet`
- `datatable/table_test.go`: `TestPairMarkupAndStylesheet`
- `herobanner/herobanner_test.go`: `TestHeroBanner_AutoRotateAndReducedMotion`
- `inboxlist/inboxlist_test.go`: `TestInboxList_RenderCSS`
- `modaldialog/modaldialog_test.go`: `TestModal_CSSContent`, `TestPairMarkupAndStylesheet`
- `presencelist/presencelist_test.go`: `TestPresenceList_RenderCSS`
- `scheduleeditor/scheduleeditor_test.go`: `TestRevealedStatesAreWrittenByTheMarkup`
- `searchbar/css_test.go`: `TestSearchBar_RenderCSSEmitsEveryPart`
- `selectsearch/css_test.go`: todas menos `TestSheetValidates`, que se mueve en 4b
- `selectsearch/selectsearch_test.go`: `TestPairMarkupAndStylesheet`
- `sitenav/sitenav_test.go`: `TestSiteNav_MobileMenuCollapses`, `TestSiteNav_ToggleGlyphsAreSizedAndSwapped`
- `tapinfotip/css_test.go`: `TestButtonHasA24pxHitArea`
- `targetdate/dangermode_test.go`, `targethour/dangermode_test.go`, `targetlist/dangermode_test.go`: todas las funciones (borra los tres archivos)
- `targetdate/mastercheck_test.go`, `targethour/mastercheck_test.go`, `targetlist/mastercheck_test.go`: `Test*_MasterCheckHeaderReservesHeightAlways`, `Test*_MasterCheckBoxHiddenUntilSelectionMode`, `Test*_MasterCheckCountAlwaysVisible`
- `targetlist/targetlist_test.go`: `TestTargetList_CSSDoesNotContainHas`, `TestTargetList_SelectionUsesAccent`, `TestTargetList_ListGutterDoesNotClobberTheScrollSeam`, `TestTargetList_BadgeStraddlesWithoutTransform`, `TestPairMarkupAndStylesheet` (`TestSheetValidates` se mueve en 4b)
- `themetoggle/themeswitch_test.go`: `TestRenderCSS_NotEmpty`
- `usermenu/anchor_contract_test.go`: `TestPanelHangsFromTheRootAnchor`
- `tests/chipgrid_test.go`: `TestChipGrid_StylesheetMarksSelectedAndDisabled`, `TestChipGrid_RenderCSS`
- `tests/stepaccordion_test.go`: `TestStepAccordion_StylesheetRevealsByPhase`, `TestStepAccordion_RenderCSS`
- `tests/themetoggle_test.go`: `TestThemeToggleOptionsAllVisible`

**4b. Mover** (comportamiento de los assets producidos, que sigue valiendo). Cada uno va a un archivo nuevo en `<paquete>/buildassets/`, con `package buildassets` (test interno: puede llamar a `sheet()`) e importando `"webtyp.com/components/<paquete>"` si usa algo de él. Dentro del test movido: `<x>.RenderCSS()` → `RenderCSS()`, `<x>.IconSvg()` → `IconSvg()`, `<x>.RenderJS()` → `RenderJS()`, `<x>.sheet()` → `sheet()`, y borra la variable del componente que ya no se usa.
| Test de hoy | Destino | Nota |
|---|---|---|
| `selectsearch/css_test.go` `TestSheetValidates` | `selectsearch/buildassets/css_test.go` | |
| `targetlist/targetlist_test.go` `TestSheetValidates` | `targetlist/buildassets/css_test.go` | |
| `sitenav/sitenav_test.go` `TestSiteNav_RenderJSIdempotentAndSafe` | `sitenav/buildassets/js_test.go` | |
| `sitenav/sitenav_test.go` `TestSiteNav_IconIDsDoNotCollideWithElementIDs` | `sitenav/buildassets/svg_test.go` | `menuID` no es exportado: usa `const menuID = "sitenav-menu" // the id of sitenav's menu element (sitenav.go)` dentro del test. |
| `targetdate/mastercheck_test.go` `TestTargetDate_IconSvgRegistersSelectAll` | `targetdate/buildassets/svg_test.go` | |
| `targethour/mastercheck_test.go` `TestTargetHour_IconSvgRegistersSelectAll` | `targethour/buildassets/svg_test.go` | |
| `targetlist/mastercheck_test.go` `TestTargetList_IconSvgRegistersSelectAll` | `targetlist/buildassets/svg_test.go` | |
| `mediaviewer/mediaviewer_test.go`, las líneas de `IconSvg()` y `RenderJS()` dentro de `TestMediaViewerRepeatableRenderAndCapabilities` | `mediaviewer/buildassets/assets_test.go`, como `TestAssets_PrinterIconAndBlobMedia` | El resto de esa función (render dos veces) se queda donde está. |

**4c. Editar en su lugar.**
- `calendarslider/calendarslider_test.go` `TestRenderStructure`: borra el bloque que empieza en `cssOut := c.RenderCSS().String()` y sus dos `if`. El resto prueba el markup y se queda.
- `assistantpanel/assistantpanel_test.go`: borra las dos llamadas `resetScreenConfig()`. En `TestAssistantPanel_VisibilityAndPerScreenSetup`, borra el bloque final `// Re-entering the same screen restores saved local preferences (D6).` con su `p2`: fuera del navegador `preferences` no guarda nada. Pasa ese bloque a un test wasm nuevo, `assistantpanel/storage_wasm_test.go`:
```go
//go:build wasm

package assistantpanel

import (
	"testing"

	"webtyp.com/dom"
)

// Re-entering the same screen restores the tools the person left enabled (D6), kept by preferences in the browser.
func TestAssistantPanel_RestoresTheScreenSetup(t *testing.T) {
	_ = dom.LocalStorageClear()
	sess := &fakeSession{screenKey: "service_catalog.specialties", tools: []ToolChoice{
		{Name: "service_catalog.specialty.create", Label: "Agregar especialidad"},
	}}
	p := New(sess)
	if err := p.Activate(); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if !New(sess).Configured() {
		t.Fatal("expected the saved per-screen setup to be restored")
	}
}
```
  `fakeSession` (el tipo y sus 7 métodos `func (f *fakeSession) …`) está en `assistantpanel_test.go`, que lleva `//go:build !wasm`. Muévelo tal cual a un archivo nuevo **sin etiqueta**, `assistantpanel/fakesession_test.go` (`package assistantpanel`, con el import que necesite), así lo usan el test nativo y el wasm.
- `conformance_test.go` `TestEveryPackageEmits`: los tipos ya no tienen `RenderCSS`. Reemplaza toda la lista `components := […]` por una entrada `buildAssetsCSS(<paquete>buildassets.RenderCSS)` por cada paquete de la tabla de la etapa 1 (todos tienen `css.go`), más las tres que ya existen (`peripheralcheck`, `photocapture`, `statusbutton`), en orden alfabético. Agrega cada import con el alias `<paquete>buildassets "webtyp.com/components/<paquete>/buildassets"`, y borra los imports de paquetes que ya no se usen en el archivo.
- `tests/statusbutton_test.go` no se toca: ya usa `buildassets`.

Comprobar: `grep -rnE "\.(RenderCSS|IconSvg|RenderJS)\(\)" --include=*_test.go . | grep -v "buildassets\.\|/buildassets/"` no da resultados. Commit.

## Etapa 5 — documentación
- `README.md` del repo: en la sección donde se describe un componente, agrega (tal cual): «A component keeps its styles, icons and scripts in `<component>/buildassets/` (`css.go`, `svg.go`, `js.go`, package functions): `sitec` runs them while building and they never ship. No file carries a `wasm` build tag; what the browser does is reached through `dom`.»
- `docs/ARCHITECTURE.md`: la misma frase, en la sección de estructura de un componente.
- `README.md` de `listselect`, `sitenav`, `calendarslider`, `searchbar` y `selectsearch`, si nombran los identificadores renombrados: actualiza los nombres.
Commit.

## Verificación
- `gotest` en `webtyp/components`, en verde y **sin `sides ❌` ni `sides ⚠️`**.
- `grep -rln --include=*.go -E '^//go:build .*wasm' . | grep -v _test.go` no da resultados.
- `gotest` en `webtyp/dom` y `webtyp/print`, todavía en verde.
- **No publicar.** Escribe el resultado en tu archivo de trabajo: los archivos tocados por etapa y la salida de `gotest`.

| Etapa | Archivos |
|---|---|
| 1 | `<paquete>/buildassets/{css,svg,js}.go` de 38 paquetes (movidos), `calendarslider.go`, `searchbar.go`, `selectsearch.go`, `sitenav.go` (íconos exportados) |
| 2 | `listselect/buildassets/rows.go` (movido), `listselect/listselect.go`, `listgap/listgap.go`, `go.mod`/`go.sum` (`go mod tidy`) |
| 3 | `cellgrid`, `bubblethread`, `targetlist`, `assistantpanel`, `themetoggle`, `languagepicker` (ver la tabla) |
| 4 | tests listados en 4a, 4b y 4c, `assistantpanel/fakesession_test.go` y `storage_wasm_test.go` (nuevos), `conformance_test.go` |
| 5 | `README.md`, `docs/ARCHITECTURE.md`, README de los paquetes con nombres cambiados |
