//go:build !wasm

package sitenav

import (
	"strings"
	"testing"
)

func TestSiteNav_AccessibilityAttributes(t *testing.T) {
	sn := &SiteNav{
		WideLogoSrc:    "/logo.png",
		CompactLogoSrc: "/logo-sm.png",
		LogoAlt:        "Logo",
		Links: []NavItem{
			{Label: "Home", Href: "/"},
		},
	}

	html := sn.Render().String()

	if !strings.Contains(html, `aria-controls='sitenav-menu'`) {
		t.Errorf("expected aria-controls='sitenav-menu' in markup, got: %s", html)
	}

	if !strings.Contains(html, `aria-expanded='false'`) {
		t.Errorf("expected aria-expanded='false' in markup, got: %s", html)
	}

}
