//go:build !wasm

package countbadge

import (
	"strings"
	"testing"

	. "webtyp.com/dom"
)

func newBadge(n string, visible bool) *CountBadge {
	count := NewString(n)
	show := NewBool(visible)
	return &CountBadge{Count: count, Visible: show}
}

func TestCountBadge_Render(t *testing.T) {
	b := newBadge("3", true)

	html := b.Render().String()

	if !strings.HasPrefix(html, "<span") {
		t.Error("expected span tag, got: " + html)
	}
	if !strings.Contains(html, "countbadge__badge") {
		t.Error("expected countbadge__badge class, got: " + html)
	}
	if !strings.Contains(html, ">3<") {
		t.Error("expected the count as text, got: " + html)
	}
}

// TestCountBadge_LevelPicksTheClass: nil is Notice (no level class), Warning and Error add their own class, and a
// level function is read again on every render, so the bubble follows its module.
func TestCountBadge_LevelPicksTheClass(t *testing.T) {
	level := Notice
	b := newBadge("2", true)
	b.Level = func() Level { return level }
	cases := []struct {
		level      Level
		want, gone string
	}{
		{Notice, "", "countbadge__warning"},
		{Warning, "countbadge__warning", "countbadge__error"},
		{Error, "countbadge__error", "countbadge__warning"},
	}
	for _, c := range cases {
		level = c.level
		html := b.Render().String()
		if c.want != "" && !strings.Contains(html, c.want) {
			t.Errorf("level %d: want class %s, got %s", c.level, c.want, html)
		}
		if strings.Contains(html, c.gone) {
			t.Errorf("level %d: class %s must not be there, got %s", c.level, c.gone, html)
		}
	}
	if (&CountBadge{}).CurrentLevel() != Notice {
		t.Error("a bubble without Level must be a Notice")
	}
}

func TestCountBadge_EmptyCountStaysClosed(t *testing.T) {
	b := newBadge("", true)
	html := b.Render().String()
	if strings.Contains(html, "data-open") {
		t.Errorf("empty count should not render open, got: %s", html)
	}
}
