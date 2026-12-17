package buildassets

import (
	"strings"
	"testing"
)

func TestTargetList_IconSvgRegistersSelectAll(t *testing.T) {
	out := IconSvg().String()
	if !strings.Contains(out, `<symbol id="selectall"`) {
		t.Errorf("IconSvg must register the selectall symbol the header references:\n%s", out)
	}
}
