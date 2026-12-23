package targetlist

import (
	"strings"
	"testing"

	"webtyp.com/components/rowmenu"
)

var ()

func TestTargetList_RowHasLabelBadgeAndCheck(t *testing.T) {
	tl := &TargetList{}
	tl.Init(nil)

	html := tl.buildRow(Item{ID: "7", Label: "Alpha", Description: "192.168.0.7"}).String()

	for _, want := range []string{"targetlist__row", "Alpha", "targetlist__badge", "192.168.0.7", "targetlist__sel-check"} {
		if !strings.Contains(html, want) {
			t.Errorf("buildRow output missing %q\ngot: %s", want, html)
		}
	}
	for _, unwanted := range []string{"targetlist__button", "targetlist__options", "Eliminar", "Editar"} {
		if strings.Contains(html, unwanted) {
			t.Errorf("buildRow must not render per-row menu artifact %q\ngot: %s", unwanted, html)
		}
	}
}

func TestTargetList_SetItemsPopulatesRows(t *testing.T) {
	tl := &TargetList{}
	tl.Init(nil)
	tl.SetItems([]Item{{ID: "1", Label: "One"}, {ID: "2", Label: "Two"}})

	if got := len(tl.rows.Get()); got != 2 {
		t.Fatalf("expected 2 rows, got %d", got)
	}
}

// A host that sets Menu gets the ⋮ on every row; without it the row draws none.
func TestTargetList_MenuDrawsTheRowMenu(t *testing.T) {
	tl := &TargetList{Menu: func(it Item) *rowmenu.RowMenu {
		return &rowmenu.RowMenu{Delete: func() {}}
	}}
	tl.Init(nil)

	with := tl.buildRow(Item{ID: "7", Label: "Alpha"}).String()
	if !strings.Contains(with, "rowmenu__trigger") || !strings.Contains(with, "targetlist__row-menu") {
		t.Errorf("a row with Menu set must carry the ⋮\ngot: %s", with)
	}

	plain := &TargetList{}
	plain.Init(nil)
	if without := plain.buildRow(Item{ID: "7", Label: "Alpha"}).String(); strings.Contains(without, "rowmenu") {
		t.Errorf("a row without Menu must not carry the ⋮\ngot: %s", without)
	}
}
