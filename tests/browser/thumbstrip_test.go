package browser_test

import (
	"testing"

	"webtyp.com/apptest"
	"webtyp.com/components/thumbstrip"
	"webtyp.com/widget"
)

func TestThumbStrip(t *testing.T) {
	part := func(page *apptest.Session, p widget.Part) *apptest.Element {
		return page.Find(thumbstrip.NameThumbStrip.Class(p))
	}
	apptest.RunStaticSite(t, ".",
		apptest.SiteStory{
			ID: "H-THUMBSTRIP-01", Says: "tapping a tile opens and marks it and only it is announced selected; its ✕ removes it",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "thumbstrip")
				page.FindRole("option").Nth(1).ExpectAttr("aria-selected", "false")
				part(page, thumbstrip.PartOpen).Nth(1).Click()
				expectTold(t, page, "open:a2")
				if got := page.CallPageFunction("tsSelected", ""); got != "a2" {
					t.Fatalf("the open file is %q, want a2", got)
				}
				page.FindRole("option").Nth(1).ExpectAttr("aria-selected", "true")
				page.FindRole("option").Nth(0).ExpectAttr("aria-selected", "false")
				part(page, thumbstrip.PartOpen).Nth(1).ExpectState(widget.Selected)
				part(page, thumbstrip.PartRemove).Nth(0).Click()
				expectTold(t, page, "remove:a1")
			},
		},
		apptest.SiteStory{
			ID: "H-THUMBSTRIP-02", Says: "a strip that cannot remove draws no ✕",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "thumbstrip-readonly")
				part(page, thumbstrip.PartTile).ExpectCount(2)
				part(page, thumbstrip.PartRemove).ExpectCount(0)
			},
		},
		apptest.SiteStory{
			ID: "H-THUMBSTRIP-03", Says: "a tile shows the file's name until its picture arrives, and keeps the picture when the same files are set again",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "thumbstrip")
				part(page, thumbstrip.PartImage).Nth(0).ExpectAttr("hidden", "")
				part(page, thumbstrip.PartName).Nth(0).ExpectNoAttr("hidden")
				page.CallPageFunction("tsImage", "a1|blob:x")
				part(page, thumbstrip.PartImage).Nth(0).ExpectNoAttr("hidden")
				part(page, thumbstrip.PartImage).Nth(0).ExpectAttr("src", "blob:x")
				part(page, thumbstrip.PartName).Nth(0).ExpectAttr("hidden", "")
				page.CallPageFunction("tsImage", "zz|blob:y") // a file no longer shown: ignored
				page.CallPageFunction("tsSet", "a1:foto.jpg,a2:informe.pdf,a3:otro.pdf")
				page.CallPageFunction("tsImage", "a1|blob:z") // the owner frees the old URL and gives a new one
				part(page, thumbstrip.PartImage).Nth(0).ExpectAttr("src", "blob:z")
			},
		},
		apptest.SiteStory{
			ID: "H-THUMBSTRIP-04", Says: "the tiles before the files lead the strip and stay out of the list of files",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "thumbstrip-before")
				page.FindButton("ts-add").ExpectVisible()
				page.FindRole("option").ExpectCount(2)
			},
		},
		apptest.SiteStory{
			ID: "H-THUMBSTRIP-05", Says: "a file on its way is a busy tile until the server answers; a failed one keeps its tile, says why and its ✕ takes it away",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "thumbstrip")
				sent := page.CallPageFunction("tsUpload", "informe.pdf")
				failed := page.CallPageFunction("tsUpload", "scan.pdf")
				part(page, thumbstrip.PartUpload).ExpectCount(2)
				part(page, thumbstrip.PartTile).Nth(0).Child(thumbstrip.NameThumbStrip.Class(thumbstrip.PartUpload)).ExpectCount(1)
				part(page, thumbstrip.PartUpload).Nth(0).ExpectState(widget.Busy)
				page.CallPageFunction("tsUploadDone", sent+"|")
				part(page, thumbstrip.PartUpload).ExpectCount(1)
				page.CallPageFunction("tsUploadDone", failed+"|the server refused it")
				part(page, thumbstrip.PartUpload).Nth(0).ExpectNotState(widget.Busy)
				part(page, thumbstrip.PartStatus).WithText("the server refused it").ExpectVisible()
				told(page)
				part(page, thumbstrip.PartRemove).Nth(0).Click()
				part(page, thumbstrip.PartUpload).ExpectCount(0)
			},
		},
		apptest.SiteStory{
			ID: "H-THUMBSTRIP-06", Says: "a numbered file carries its number on the tile and its ✕ names it by label and number",
			Run: func(site *apptest.RunningSite) {
				page := open(t, site, "thumbstrip")
				page.CallPageFunction("tsSet", "1765000000:PDF:3,a2:foto.jpg")
				part(page, thumbstrip.PartNumber).ExpectCount(1)
				part(page, thumbstrip.PartNumber).WithText("3").ExpectVisible()
				part(page, thumbstrip.PartRemove).Nth(0).ExpectAttr("aria-label", "Remove PDF 3")
			},
		},
	)
}
