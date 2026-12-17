package buildassets

import "testing"

func TestSheetValidates(t *testing.T) {
	if errs := sheet().Validate(); len(errs) > 0 {
		t.Errorf("selectsearch sheet must validate, got:\n%v", errs)
	}
}
