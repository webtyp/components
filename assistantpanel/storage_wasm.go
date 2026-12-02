//go:build wasm

package assistantpanel

import (
	"syscall/js"

	"webtyp.com/fmt"
)

const storageKeyPrefix = "webtyp.assistant.screen."

func loadScreenConfig(screenKey string) ([]string, bool) {
	if screenKey == "" {
		return nil, false
	}
	ls := js.Global().Get("localStorage")
	if !ls.Truthy() {
		return nil, false
	}
	val := ls.Call("getItem", storageKeyPrefix+screenKey)
	if val.IsNull() || val.IsUndefined() {
		return nil, false
	}
	raw := val.String()
	if raw == "" {
		return []string{}, true
	}
	return fmt.Split(raw, ","), true
}

func saveScreenConfig(screenKey string, enabled []string) {
	if screenKey == "" {
		return
	}
	ls := js.Global().Get("localStorage")
	if !ls.Truthy() {
		return
	}
	ls.Call("setItem", storageKeyPrefix+screenKey, joinComma(enabled))
}

func joinComma(items []string) string {
	var out string
	for i, s := range items {
		if i > 0 {
			out += ","
		}
		out += s
	}
	return out
}
