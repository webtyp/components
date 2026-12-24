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

// A place known in its city by a second name ("El Hospitalito") showed only its official one: visitors who know it
// by the other did not recognise the site. The tagline is a second line under the brand.
func TestSiteNav_TaglineSitsUnderTheBrandName(t *testing.T) {
	html := (&SiteNav{LogoAlt: "Clínica San Rafael", Tagline: "El Hospitalito"}).Render().String()

	name := strings.Index(html, ">Clínica San Rafael<")
	tag := strings.Index(html, ">El Hospitalito<")
	if name < 0 || tag < name {
		t.Fatalf("expected the tagline after the brand name, got: %s", html)
	}
	if !strings.Contains(html, "sitenav__brand-tagline") {
		t.Fatalf("expected the tagline in its own part, got: %s", html)
	}
	if strings.Contains((&SiteNav{LogoAlt: "Logo"}).Render().String(), "brand-tagline") {
		t.Fatalf("no tagline given must draw no tagline part")
	}
}

// The header showed only the clinic's emblem (a compact logo): nothing said whose site it was. A compact logo is
// joined by the name as text; a wide logo, which draws the name itself, stands alone.
func TestSiteNav_CompactLogoKeepsTheNameBesideIt(t *testing.T) {
	compact := (&SiteNav{CompactLogoSrc: "/emblem.png", LogoAlt: "Clínica San Rafael"}).Render().String()
	if !strings.Contains(compact, "/emblem.png") || !strings.Contains(compact, ">Clínica San Rafael<") {
		t.Fatalf("a compact logo must keep the name beside it, got: %s", compact)
	}
	if !strings.Contains(compact, "alt=''") {
		t.Errorf("the emblem beside the written name is decorative (empty alt), got: %s", compact)
	}
	wide := (&SiteNav{WideLogoSrc: "/wordmark.svg", LogoAlt: "Acme"}).Render().String()
	if strings.Contains(wide, "brand-name") {
		t.Errorf("a wide logo already draws the name; no text name beside it, got: %s", wide)
	}
}
