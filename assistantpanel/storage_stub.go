//go:build !wasm

package assistantpanel

type screenPref struct {
	key     string
	enabled []string
}

var hostScreenPrefs []screenPref

func loadScreenConfig(screenKey string) ([]string, bool) {
	for _, p := range hostScreenPrefs {
		if p.key == screenKey {
			cp := make([]string, len(p.enabled))
			copy(cp, p.enabled)
			return cp, true
		}
	}
	return nil, false
}

func saveScreenConfig(screenKey string, enabled []string) {
	cp := make([]string, len(enabled))
	copy(cp, enabled)
	for i := range hostScreenPrefs {
		if hostScreenPrefs[i].key == screenKey {
			hostScreenPrefs[i].enabled = cp
			return
		}
	}
	hostScreenPrefs = append(hostScreenPrefs, screenPref{key: screenKey, enabled: cp})
}

func resetScreenConfig() {
	hostScreenPrefs = nil
}
