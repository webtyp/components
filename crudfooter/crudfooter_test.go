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
		Mode:       NewString(crudfooter.ModeNormal),
		HasChecked: NewBool(false), HasEdits: NewBool(false), SaveOn: save,
		Active:    func() bool { return false },
		CanCreate: true, CanDelete: canDelete, CanBulkEdit: canEdit,
		SetMode: func(string) {}, Toggle: func() {},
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

func TestDeleteShowsOnlyInDeleteMode(t *testing.T) {
	// Single-record delete belongs solely in the row's ⋮ menu (components/rowmenu).
	// The footer trash button exists only to commit bulk delete (ModeDelete), never
	// alongside a loaded record in ModeNormal.
	f := footer(true, true, nil)
	f.Active = func() bool { return true }

	el := f.Render()
	normal := el.String()
	idx := strings.Index(normal, "name='t-delete'")
	if idx < 0 {
		t.Fatalf("delete button missing:\n%s", normal)
	}
	start := strings.LastIndex(normal[:idx], "<button")
	end := strings.Index(normal[idx:], ">")
	tag := normal[start : idx+end+1]
	if strings.Contains(tag, "data-open='true'") {
		t.Errorf("normal mode with a loaded record must not reveal footer delete (duplicates row ⋮): %s", tag)
	}

	f.Mode.Set(crudfooter.ModeDelete)
	del := el.String()
	idx = strings.Index(del, "name='t-delete'")
	start = strings.LastIndex(del[:idx], "<button")
	end = strings.Index(del[idx:], ">")
	tag = del[start : idx+end+1]
	if !strings.Contains(tag, "data-open='true'") {
		t.Errorf("delete mode must reveal footer delete as the bulk commit: %s", tag)
	}
}
