//go:build wasm

package assistantpanel

import (
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/preferences"
)

// screenTools is, per screen, which tools the person left enabled in the assistant.
var screenTools = preferences.OfThePerson("assistant-tools")

func loadScreenConfig(screenKey string) ([]string, bool) {
	if screenKey == "" {
		return nil, false
	}
	raw, ok := screenTools.For(screenKey).Get()
	if !ok {
		return nil, false
	}
	if raw == "" {
		return []string{}, true
	}
	return fmt.Split(raw, ","), true
}

func saveScreenConfig(screenKey string, enabled []string) {
	if screenKey == "" {
		return
	}
	if err := screenTools.For(screenKey).Set(fmt.JoinSlice(enabled, ",")); err != nil {
		dom.Log(err)
	}
}
