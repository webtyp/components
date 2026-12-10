---
PLAN: "feat!: notification bubbles in three levels — Notice, Warning, Error (countbadge.Level replaces Danger)"
EXECUTOR: jules
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Finish by yourself:** when the delivery check passes, commit, push and open the pull request. Never ask whether to
> proceed or finalize — nobody answers, and a session that waits ends without your work.

# Notification bubbles in three levels (offline-first F3, part A)

Master: `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md` (D9). This plan spans four `webtyp` repos in
cascade order (`css` → `widgetstyle` → `components` → `layout`) and two `veltylabs` modules; it runs **locally**: the
repos sit side by side under one folder and each `go.mod` already carries `replace` lines to its siblings
(`replace webtyp.com/css => ../css`, …). Run each stage inside the repo it names.

## Why

Today a bubble is amber (`AccentInverse`) or red (`Danger bool`). The owner chose three levels so a person tells at a
glance whether a bubble asks for attention now (decided over mockups, 2026-12-09):

| Level | Bubble | Says | Example |
|---|---|---|---|
| `Notice` (zero value) | white, amber figure | something new, look when you can | unread messages |
| `Warning` | amber `#d97706`, white figure | safe, but look | changes kept only on this device while offline |
| `Error` | red (`css.ColorDanger`), white figure | look now | a change the server refused |

No ring, no shadow. A bubble inside the current nav item (which paints its text white with
`-webkit-text-fill-color`, an inherited property) lost its figure: every surface now fixes its own fill.

## Tools

```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

Environment: `GOPRIVATE=webtyp.com/*,github.com/veltylabs/*`, `GOFLAGS=-mod=mod`. Never write a `go.sum` line by
hand. Each repo may carry uncommitted lines of other waves when you start (`css/catalog.go`, `widgetstyle/*`,
`layout/*`): keep them; apply only the hunks below.

## Ecosystem search

- `widgetstyle` has no warning surface and `css` no warning colour (`grep -rn Warning widgetstyle/surface.go
  css/catalog.go` → empty). **Extend** both: a new colour pair and two surfaces.
- `msgtype.Type` has `Warning`/`Error`, but also `Success`/`Info`, which are no bubble. **Rejected**: a closed type
  in `countbadge` makes an impossible level fail to compile.
- `dom.Element.BindClassFunc` re-runs when any signal the function reads changes (tracked binding): a bubble can
  change level without re-rendering. **Reuse.**

## Design gate

1. **Prior art:** Material 3 badges and Apple's notification badges keep one shape and vary colour by meaning; GOV.UK
   pairs every colour with text (WCAG 1.4.1).
2. **Novice-name test:** `countbadge.Notice`, `countbadge.Warning`, `countbadge.Error`, `countbadge.Fixed(...)`.
3. **Complexity ledger:** +1 type with 3 values, +1 helper, +1 method (`CurrentLevel`); −1 field (`Danger`), −1 part
   (`PartDanger`); +2 colour tokens, +2 surfaces.
4. **Where it belongs:** the colours in `css`, the surfaces in `widgetstyle`, the level in `countbadge`, the sum in
   `layout`.
5. **What it deletes:** `CountBadge.Danger`, `countbadge.PartDanger`, the class `countbadge__danger`.

## APIs used

| Symbol | Signature | Where |
|---|---|---|
| `dom.Element.BindClassFunc` | `func (b *Element) BindClassFunc(class string, fn func() bool) *Element` | `webtyp/dom/element.go` |
| `dom.DeriveString` / `dom.DeriveBool` | `func DeriveString(fn func() string) *SignalString` / `func DeriveBool(fn func() bool) *SignalBool` | `webtyp/dom` |
| `css.Token` | `Token{Name: "--x", Dark: "#hex"}` (a plain hex derives its light value) | `webtyp/css/catalog.go` |

If a signature in your checkout differs from this table, stop and name the symbol in the PR; never adapt it by guessing.

## Stages 1–4 — apply this change (one stage per repo, in this order)

Stage 1 is `css/`, stage 2 `widgetstyle/`, stage 3 `components/` (only `countbadge/`), stage 4 `layout/`. After each
stage run `gotest` in that repo before the next. Paths below are relative to the folder that holds the four repos.

```diff
--- a/css/catalog.go
+++ b/css/catalog.go
@@ -10,6 +10,11 @@
 	ColorAccent    = Token{Name: "--color-accent", Dark: "#e8a33d"}
 	ColorOnAccent  = Token{Name: "--color-on-accent", Dark: "#1C1C1E"}
 
+	// ColorWarning is the amber of "safe, but look": a deeper amber than ColorAccent, so a white figure on it stays
+	// readable in bold (3.2:1) and it never reads as the accent of a selection. ColorOnWarning is its figure.
+	ColorWarning   = Token{Name: "--color-warning", Dark: "#d97706"}
+	ColorOnWarning = Token{Name: "--color-on-warning", Dark: "#FFFFFF"}
+
 	// ColorPrimaryGradient is the second stop ColorPrimary fades into by
 	// default — see brandRoot(). An app that wants a flat solid primary
 	// calls Theme(ClearGradient(ColorPrimary)); an app that wants a
--- a/css/css.brand.go
+++ b/css/css.brand.go
@@ -16,6 +16,8 @@
 		declare(ColorOnDanger),
 		declare(ColorAccent),
 		declare(ColorOnAccent),
+		declare(ColorWarning),
+		declare(ColorOnWarning),
 		declare(ColorPrimaryGradient),
 	}
 	decls = append(decls, defaultGradient(ColorPrimary, "135deg", ColorPrimary, ColorPrimaryGradient)...)
--- a/css/tokens.go
+++ b/css/tokens.go
@@ -159,7 +159,7 @@
 	Min  float64
 }
 
-// AllPairs returns the 6 active functional design decision pairs for automated contrast auditing.
+// AllPairs returns the 7 active functional design decision pairs for automated contrast auditing.
 // SurfaceSunken, SurfaceSelected and SurfaceDangerWash are excluded (remaining 3 of the 9 total pairs):
 // their values are color-mix() expressions that resolveColor() cannot evaluate.
 // Evaluating color-mix(in oklab, ...) is a known gap, pending resolution in
@@ -172,5 +172,7 @@
 		{"SurfaceDanger", ColorDanger, ColorOnDanger, 4.5},
 		{"SurfaceSuccess", ColorSuccess, ColorOnSuccess, 4.5},
 		{"SurfaceAccent", ColorAccent, ColorOnAccent, 4.5},
+		// A warning carries a short bold figure (a count), never running text: the 3:1 floor of WCAG 1.4.11.
+		{"SurfaceWarning", ColorWarning, ColorOnWarning, 3},
 	}
 }
--- a/css/css_test.go
+++ b/css/css_test.go
@@ -325,7 +325,7 @@
 	knownTokens := map[string]bool{}
 	allTokens := []ValueGetter{
 		ColorPrimary, ColorOnPrimary, ColorSuccess, ColorOnSuccess, ColorDanger, ColorOnDanger,
-		ColorAccent, ColorOnAccent, ColorPrimaryGradient,
+		ColorAccent, ColorOnAccent, ColorWarning, ColorOnWarning, ColorPrimaryGradient,
 		ColorBackground, ColorOnBackground, ColorSurface, ColorOnSurface, ColorOutline, ColorMuted,
 		ColorSurfaceSunken, ColorSelection, ColorOnSelection,
 		ColorAccentWash, ColorAccentHover, ColorDangerWash,
--- a/widgetstyle/surface.go
+++ b/widgetstyle/surface.go
@@ -26,6 +26,11 @@
 	AccentOutline
 	Inverse
 	PrimaryInset
+	// Warning is "safe, but look": the deep amber of css.ColorWarning with its white figure (an offline count).
+	Warning
+	// Notice is Warning inverted, the calmest of the three notification levels: a white bubble with an amber figure
+	// ("something new, look when you can").
+	Notice
 )
 
 func (s Surface) String() string {
@@ -70,6 +75,10 @@
 		return "Inverse"
 	case PrimaryInset:
 		return "PrimaryInset"
+	case Warning:
+		return "Warning"
+	case Notice:
+		return "Notice"
 	default:
 		return "Unknown"
 	}
@@ -197,6 +206,16 @@
 			bg: css.ColorSuccess.EnhancedVar(), text: css.ColorOnSuccess.EnhancedVar(),
 			bgStatic: css.ColorSuccess.LightValue(), textStatic: css.ColorOnSuccess.LightValue(),
 		}
+	case Warning:
+		return triplet{
+			bg: css.ColorWarning.EnhancedVar(), text: css.ColorOnWarning.EnhancedVar(),
+			bgStatic: css.ColorWarning.LightValue(), textStatic: css.ColorOnWarning.LightValue(),
+		}
+	case Notice:
+		return triplet{
+			bg: css.ColorOnWarning.EnhancedVar(), text: css.ColorWarning.EnhancedVar(),
+			bgStatic: css.ColorOnWarning.LightValue(), textStatic: css.ColorWarning.LightValue(),
+		}
 	case Danger:
 		return triplet{
 			bg: css.ColorDanger.EnhancedVar(), text: css.ColorOnDanger.EnhancedVar(),
--- a/widgetstyle/emit_values.go
+++ b/widgetstyle/emit_values.go
@@ -285,6 +285,8 @@
 		return css.ColorSuccess
 	case Danger:
 		return css.ColorDanger
+	case Warning:
+		return css.ColorWarning
 	case Subtle:
 		// Subtle is a resting treatment — transparent background, muted
 		// text — with no background of its own. Its interaction states
--- a/widgetstyle/emit_surface.go
+++ b/widgetstyle/emit_surface.go
@@ -71,20 +71,17 @@
 				decls = append(decls, "color: "+t.textStatic+";")
 			}
 			decls = append(decls, "color: "+t.text+";")
-			// Safari paints a :disabled control's text with its own
-			// -webkit-text-fill-color, which WINS over color — a read-only
-			// field styled for legibility still came out washed grey on iOS
-			// while every other browser honoured the color above. Only state
-			// rules pay for the extra pair: disabled/locked is a state, and a
-			// surface's promise to resolve text together with its background
-			// is not kept on the one platform where the text half is silently
-			// overridden.
-			if r.overlay {
-				if t.textStatic != "" {
-					decls = append(decls, "-webkit-text-fill-color: "+t.textStatic+";")
-				}
-				decls = append(decls, "-webkit-text-fill-color: "+t.text+";")
+			// -webkit-text-fill-color WINS over color and is inherited. Safari
+			// paints a :disabled control's text with its own fill (a read-only
+			// field came out washed grey on iOS), and a state rule's fill — the
+			// white of a current nav item — reaches every descendant: a
+			// notification bubble inside it painted its amber figure white on
+			// white. A surface promises to resolve its text together with its
+			// background, so every surface, not only state rules, emits the pair.
+			if t.textStatic != "" {
+				decls = append(decls, "-webkit-text-fill-color: "+t.textStatic+";")
 			}
+			decls = append(decls, "-webkit-text-fill-color: "+t.text+";")
 		}
 		if t.border != "" && !r.overlay {
 			// A state rule repaints its border as a shadow ring through
--- a/components/countbadge/countbadge.go
+++ b/components/countbadge/countbadge.go
@@ -14,16 +14,38 @@
 	// corner (see css.go); the host must be an Anchor — position: relative —
 	// so the bubble resolves against the button, not the page.
 	PartBadge = widget.Part("badge")
-	// PartDanger is the alert/error surface variant for PartBadge (red Danger
-	// fill instead of AccentInverse amber).
-	PartDanger = widget.Part("danger")
+	// PartWarning paints PartBadge at the Warning level.
+	PartWarning = widget.Part("warning")
+	// PartError paints PartBadge at the Error level.
+	PartError = widget.Part("error")
 )
 
 var (
-	clsBadge  = NameCountBadge.Class(PartBadge)
-	clsDanger = NameCountBadge.Class(PartDanger)
+	clsBadge   = NameCountBadge.Class(PartBadge)
+	clsWarning = NameCountBadge.Class(PartWarning)
+	clsError   = NameCountBadge.Class(PartError)
 )
 
+// Level says how much a bubble asks for attention. No bubble means all is well; the three levels go from the
+// calmest to the most urgent, and when one bubble stands for several things the most urgent wins.
+type Level uint8
+
+const (
+	// Notice: something new, look when you can (unread messages, a new appointment). White bubble, amber figure.
+	Notice Level = iota
+	// Warning: safe, but look (changes kept only on this device while offline). Amber bubble, white figure.
+	Warning
+	// Error: look now (an action failed, a change the server refused). Red bubble, white figure.
+	Error
+)
+
+// Fixed is the Level of a bubble that never changes level.
+//
+// Example: &countbadge.CountBadge{Count: n, Visible: clash, Level: countbadge.Fixed(countbadge.Error)}
+func Fixed(l Level) func() Level {
+	return func() Level { return l }
+}
+
 // CountBadge is a notification bubble: a count riding the top-end corner of
 // the button that owns it. Out of the flow by construction (OnEdge), so the
 // host keeps its box whether the bubble shows "1", "99" or nothing at all.
@@ -38,21 +60,26 @@
 	Element
 	Count   *SignalString
 	Visible *SignalBool
-	// Danger marks the bubble as an alert/error count (red Danger surface
-	// instead of AccentInverse amber), so it reads as a problem and keeps
-	// contrast even over an active AccentInverse nav item.
-	Danger bool
+	// Level is the bubble's level now; nil is Notice. A function, not a value, so one bubble follows its module from
+	// one level to another (offline, then a refused change): the signals it reads repaint the bubble.
+	Level func() Level
+}
+
+// CurrentLevel is the level the bubble shows now.
+func (b *CountBadge) CurrentLevel() Level {
+	if b.Level == nil {
+		return Notice
+	}
+	return b.Level()
 }
 
 func (b *CountBadge) WidgetName() widget.Name { return NameCountBadge }
 func (b *CountBadge) WidgetKind() widget.Kind { return widget.Region }
 
 func (b *CountBadge) Render() *Element {
-	cls := clsBadge.String()
-	if b.Danger {
-		cls += " " + clsDanger.String()
-	}
-	return Span().Class(cls).
+	return Span().Class(clsBadge.String()).
+		BindClassFunc(clsWarning.String(), func() bool { return b.CurrentLevel() == Warning }).
+		BindClassFunc(clsError.String(), func() bool { return b.CurrentLevel() == Error }).
 		BindText(b.Count).
 		BindStateFunc(widget.Open, func() bool { return b.Visible.Get() })
 }
--- a/components/countbadge/css.go
+++ b/components/countbadge/css.go
@@ -16,15 +16,16 @@
 // the whole point of this component (an in-flow counter stretches its
 // button the moment it appears).
 //
-// As(AccentInverse): amber on a Primary button, the same language the
-// toggle button speaks while open. No ChipBox: a bubble shrink-wraps its
+// As(Notice) by default, As(Warning) and As(Danger) for the other two levels
+// (see Level). Every surface fixes its own figure colour, so a bubble inside a
+// current nav item (which paints its text white) keeps its figure. No ChipBox: a bubble shrink-wraps its
 // own figure — "7" is round, "128" is a pill — instead of lining up with a
 // column that does not exist here.
 func (b *CountBadge) RenderCSS() *css.Stylesheet {
 	return widgetstyle.For(b).
 		Part(PartBadge,
 			widgetstyle.OnEdge(widgetstyle.EdgeTop, widgetstyle.SideEnd, widgetstyle.SpaceNone, widgetstyle.SpaceNone),
-			widgetstyle.As(widgetstyle.AccentInverse),
+			widgetstyle.As(widgetstyle.Notice),
 			widgetstyle.Round(widgetstyle.RadiusFull),
 			widgetstyle.FontSize(widgetstyle.TextXs),
 			widgetstyle.FontWeight(widgetstyle.WeightBold),
@@ -32,7 +33,10 @@
 			widgetstyle.CenterContent(),
 			widgetstyle.RevealedBy(widget.Open),
 		).
-		Part(PartDanger,
+		Part(PartWarning,
+			widgetstyle.As(widgetstyle.Warning),
+		).
+		Part(PartError,
 			widgetstyle.As(widgetstyle.Danger),
 		).
 		Stylesheet()
--- a/components/countbadge/countbadge_test.go
+++ b/components/countbadge/countbadge_test.go
@@ -43,8 +43,10 @@
 	if !strings.Contains(cssStr, `.countbadge__badge[data-open="true"]`) {
 		t.Error("expected the stylesheet to reveal the badge on data-open, got:\n" + cssStr)
 	}
-	if !strings.Contains(cssStr, `.countbadge__danger`) {
-		t.Error("expected the stylesheet to style danger badges with .countbadge__danger, got:\n" + cssStr)
+	for _, cls := range []string{`.countbadge__warning`, `.countbadge__error`} {
+		if !strings.Contains(cssStr, cls) {
+			t.Error("expected the stylesheet to style " + cls + ", got:\n" + cssStr)
+		}
 	}
 }
 
@@ -82,3 +84,32 @@
 		t.Error("stylesheet contains forbidden !important directive")
 	}
 }
+
+// TestCountBadge_LevelPicksTheClass: nil is Notice (no level class), Warning and Error add their own class, and a
+// level function is read again on every render, so the bubble follows its module.
+func TestCountBadge_LevelPicksTheClass(t *testing.T) {
+	level := Notice
+	b := newBadge("2", true)
+	b.Level = func() Level { return level }
+	cases := []struct {
+		level      Level
+		want, gone string
+	}{
+		{Notice, "", "countbadge__warning"},
+		{Warning, "countbadge__warning", "countbadge__error"},
+		{Error, "countbadge__error", "countbadge__warning"},
+	}
+	for _, c := range cases {
+		level = c.level
+		html := b.Render().String()
+		if c.want != "" && !strings.Contains(html, c.want) {
+			t.Errorf("level %d: want class %s, got %s", c.level, c.want, html)
+		}
+		if strings.Contains(html, c.gone) {
+			t.Errorf("level %d: class %s must not be there, got %s", c.level, c.gone, html)
+		}
+	}
+	if (&CountBadge{}).CurrentLevel() != Notice {
+		t.Error("a bubble without Level must be a Notice")
+	}
+}
--- a/layout/factory.go
+++ b/layout/factory.go
@@ -102,35 +102,45 @@
 }
 
 // SumBadges combines the CountBadges of every Badged module in modules into a
-// single reactive badge (sum of visible positive counts; Danger if any child
-// badge is Danger). Returns nil when no module exposes a badge.
+// single reactive badge: it shows the most urgent level among the visible
+// child badges (countbadge.Level: Error over Warning over Notice) and the sum
+// of the counts at that level. Returns nil when no module exposes a badge.
 func SumBadges(modules []UIModule) *countbadge.CountBadge {
 	var childBadges []*countbadge.CountBadge
-	anyDanger := false
 	for _, ch := range modules {
 		if b, ok := ch.(Badged); ok {
 			if cb := b.Badge(); cb != nil {
 				childBadges = append(childBadges, cb)
-				if cb.Danger {
-					anyDanger = true
-				}
 			}
 		}
 	}
 	if len(childBadges) == 0 {
 		return nil
 	}
-	total := func() int {
-		sum := 0
+	count := func(cb *countbadge.CountBadge) int {
+		if cb.Visible != nil && !cb.Visible.Get() || cb.Count == nil {
+			return 0
+		}
+		n, err := fmt.Convert(cb.Count.Get()).Int()
+		if err != nil || n < 0 {
+			return 0
+		}
+		return n
+	}
+	level := func() countbadge.Level {
+		top := countbadge.Notice
 		for _, cb := range childBadges {
-			if cb.Visible != nil && !cb.Visible.Get() {
-				continue
+			if count(cb) > 0 && cb.CurrentLevel() > top {
+				top = cb.CurrentLevel()
 			}
-			if cb.Count != nil {
-				n, err := fmt.Convert(cb.Count.Get()).Int()
-				if err == nil && n > 0 {
-					sum += n
-				}
+		}
+		return top
+	}
+	total := func() int {
+		sum, top := 0, level()
+		for _, cb := range childBadges {
+			if cb.CurrentLevel() == top {
+				sum += count(cb)
 			}
 		}
 		return sum
@@ -138,7 +148,7 @@
 	return &countbadge.CountBadge{
 		Count:   dom.DeriveString(func() string { return fmt.Sprint(total()) }),
 		Visible: dom.DeriveBool(func() bool { return total() > 0 }),
-		Danger:  anyDanger,
+		Level:   level,
 	}
 }
 
```

Stage 4 also adds `layout/sumbadges_test.go` (no build tag: a test file never carries one), exactly:

```go
package layout

import (
	"testing"

	"webtyp.com/components/countbadge"
	. "webtyp.com/dom"
	"webtyp.com/svg"
)

// badgedModule is a nav entry with a bubble: all SumBadges reads.
type badgedModule struct{ badge *countbadge.CountBadge }

func (m badgedModule) ModelName() string             { return "m" }
func (m badgedModule) Label() string                 { return "m" }
func (m badgedModule) Icon() svg.Icon                { return "" }
func (m badgedModule) Cards() Cards                  { return Cards{} }
func (m badgedModule) Activate()                     {}
func (m badgedModule) Badge() *countbadge.CountBadge { return m.badge }

func bubble(count string, level countbadge.Level) badgedModule {
	return badgedModule{&countbadge.CountBadge{Count: NewString(count), Visible: NewBool(count != "0"), Level: countbadge.Fixed(level)}}
}

func TestSumBadges_ShowsTheMostUrgentLevelAndOnlyItsCount(t *testing.T) {
	sum := SumBadges([]UIModule{bubble("3", countbadge.Notice), bubble("2", countbadge.Warning), bubble("4", countbadge.Warning)})
	if sum.CurrentLevel() != countbadge.Warning || sum.Count.Get() != "6" {
		t.Fatalf("want Warning 6 (the two warnings, not the 3 notices), got level %d count %s", sum.CurrentLevel(), sum.Count.Get())
	}
}

func TestSumBadges_AHiddenBubbleNeitherCountsNorRaisesTheLevel(t *testing.T) {
	sum := SumBadges([]UIModule{bubble("3", countbadge.Notice), bubble("0", countbadge.Error)})
	if sum.CurrentLevel() != countbadge.Notice || sum.Count.Get() != "3" || !sum.Visible.Get() {
		t.Fatalf("want a visible Notice 3, got level %d count %s visible %v", sum.CurrentLevel(), sum.Count.Get(), sum.Visible.Get())
	}
}

func TestSumBadges_FollowsAChildThatChangesLevel(t *testing.T) {
	level := countbadge.Warning
	child := badgedModule{&countbadge.CountBadge{Count: NewString("1"), Visible: NewBool(true), Level: func() countbadge.Level { return level }}}
	sum := SumBadges([]UIModule{bubble("5", countbadge.Notice), child})
	if sum.CurrentLevel() != countbadge.Warning {
		t.Fatalf("want Warning, got %d", sum.CurrentLevel())
	}
	level = countbadge.Error // a pending change was refused
	if sum.CurrentLevel() != countbadge.Error || sum.Count.Get() != "1" {
		t.Fatalf("want Error 1, got level %d count %s", sum.CurrentLevel(), sum.Count.Get())
	}
}
```

## Stage 5 — consumers

- `components/inboxlist/inboxlist.go` builds `countbadge.CountBadge{Count, Visible}`: no change (it is a Notice).
- `grep -rn "Danger: true\|PartDanger" --include=*.go` over `veltylabs/modules` finds four sites; change them:

| File | From | To |
|---|---|---|
| `business_calendar/ui/calendar_view.go:142` | `Danger: true` | `Level: countbadge.Fixed(countbadge.Error)` |
| `room_layout/ui/rootview.go:234` | `Danger: true` | `Level: countbadge.Fixed(countbadge.Error)` |
| `business_calendar/stories/h_calendar_02_live_hours_update.go:43` | `countbadge.PartDanger` | `countbadge.PartError` |
| `room_layout/stories/h_room_01_overlap_alert.go:48` | `countbadge.PartDanger` | `countbadge.PartError` |

Rename the local variable `clsDangerBadge` to `clsErrorBadge` in both stories. `room_layout/ui` has its own unrelated
`PartDanger` (a button): do NOT touch it. Run `gotest` in both modules.

## Stage 6 — documentation

- `components/countbadge/README.md`: add `Level` to «Properties» (`Level` (`func() countbadge.Level`): nil is
  `Notice`; `countbadge.Fixed(countbadge.Error)` for a bubble that never changes level; a function reading signals
  for one that follows its module) and a `## Levels` section with the table of «Why» and the rule «when one bubble
  stands for several things the most urgent level wins (`layout.SumBadges`)».
- `components/docs/TESTS.md`: row `| [TestCountBadge_LevelPicksTheClass](../countbadge/countbadge_test.go) | nil is Notice; Warning and Error add their class; the level follows its function |`.
- `layout/docs/TESTS.md` (create with header `| Test | Rule |` if missing): one row per `TestSumBadges_*`, linking
  `../sumbadges_test.go`.
- `widgetstyle/docs/SPECS.md`: in the surface list add `Warning` and `Notice` with their one-line comments, and note
  that every surface emits `-webkit-text-fill-color` with its text colour.

## Delivery check

1. `gotest` passes in `css`, `widgetstyle`, `components`, `layout`, `veltylabs/modules/business_calendar`,
   `veltylabs/modules/room_layout`. A PR that does not compile, or whose tests could not run, is a failed delivery.
2. `grep -rn "PartDanger\|\.Danger\b\|Danger:" --include=*.go components/countbadge layout` → empty
   (`widgetstyle.Danger` the surface stays and is used by `countbadge/css.go`).
3. `grep -rn "countbadge.PartDanger\|countbadge.CountBadge{[^}]*Danger" --include=*.go ../veltylabs/modules` → empty.

Commit after every stage; never run `git reset`, `git restore`, `git checkout -- <file>` or `git stash`. Stuck for 30
minutes: open the PR anyway, listing what fails.

## Stages

| Stage | Repo | Done when |
|---|---|---|
| 1 | `css` | `gotest` passes (the contrast audit includes `SurfaceWarning` at 3:1) |
| 2 | `widgetstyle` | `gotest` passes |
| 3 | `components` | `TestCountBadge_LevelPicksTheClass` passes |
| 4 | `layout` | the three `TestSumBadges_*` pass |
| 5 | `business_calendar`, `room_layout` | `gotest` passes in both |
| 6 | docs | delivery check passes |
