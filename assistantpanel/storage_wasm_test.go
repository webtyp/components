//go:build wasm

package assistantpanel

import (
	"testing"

	"webtyp.com/dom"
)

// Re-entering the same screen restores the tools the person left enabled (D6), kept by preferences in the browser.
func TestAssistantPanel_RestoresTheScreenSetup(t *testing.T) {
	_ = dom.LocalStorageClear()
	sess := &fakeSession{screenKey: "service_catalog.specialties", tools: []ToolChoice{
		{Name: "service_catalog.specialty.create", Label: "Agregar especialidad"},
	}}
	p := New(sess)
	if err := p.Activate(); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if !New(sess).Configured() {
		t.Fatal("expected the saved per-screen setup to be restored")
	}
}
