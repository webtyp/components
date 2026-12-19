//go:build !wasm

package crudfooter_test

import (
	"strings"
	"testing"

	"webtyp.com/components/crudfooter"
	. "webtyp.com/dom"
	"webtyp.com/widget"
)

const host widget.Name = "testscreen"

func footer(canDelete, canEdit bool, save *SignalBool) *crudfooter.CrudFooter {
	return &crudfooter.CrudFooter{
		Host: host, NamePrefix: "t-",
		Mode:      NewString(crudfooter.ModeNormal),
		Composing: NewBool(false), HasRows: NewBool(true), HasMultiRows: NewBool(true),
		HasChecked: NewBool(false), HasEdits: NewBool(false), SaveOn: save,
		Active: func() bool { return false }, Loaded: func() string { return "" },
		CanCreate: true, CanDelete: canDelete, CanBulkEdit: canEdit,
		SetMode: func(string) {}, Toggle: func() {}, DeleteLoaded: func(string) {},
		BulkDelete: func() {}, BulkEdit: func() {}, Save: func() {},
	}
}

func TestDrawsOnlyTheButtonsTheHostCanServe(t *testing.T) {
	all := footer(true, true, NewBool(false)).Render().String()
	for _, n := range []string{"name='t-toggle'", "name='t-delete'", "name='t-edit'", "name='t-save'"} {
		if !strings.Contains(all, n) {
			t.Errorf("full footer lacks %s:\n%s", n, all)
		}
	}
	bare := footer(false, false, nil).Render().String()
	for _, n := range []string{`t-delete`, `t-edit`, `t-save`} {
		if strings.Contains(bare, n) {
			t.Errorf("a host that serves none of it must not get %s:\n%s", n, bare)
		}
	}
	if !strings.Contains(bare, "name='t-toggle'") {
		t.Error("the toggle is always drawn: it is also the exit of a mode")
	}
}

func TestClassesComeFromTheHostWidget(t *testing.T) {
	out := footer(true, true, NewBool(false)).Render().String()
	for _, p := range []widget.Part{crudfooter.PartFooter, crudfooter.PartDelete, crudfooter.PartEdit, crudfooter.PartSave} {
		if !strings.Contains(out, string(host.Class(p))) {
			t.Errorf("class %s missing:\n%s", host.Class(p), out)
		}
	}
}

func TestNoNewDrawsNoToggleWhileIdle(t *testing.T) {
	f := footer(true, true, nil)
	f.NoNew, f.CanCreate = true, false
	if out := f.Render().String(); strings.Contains(out, "name='t-toggle'") {
		t.Errorf("a screen with no \"new\" must not draw the toggle while nothing is open or selected:\n%s", out)
	}
	f.Mode.Set(crudfooter.ModeEdit)
	if out := f.Render().String(); !strings.Contains(out, "name='t-toggle'") {
		t.Errorf("the toggle must appear as the way out of a mode:\n%s", out)
	}
}
