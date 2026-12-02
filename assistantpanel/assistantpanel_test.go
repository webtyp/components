//go:build !wasm

package assistantpanel

import (
	"testing"
)

type fakeSession struct {
	screenKey    string
	tools        []ToolChoice
	onChange     func()
	sentText     string
	sentEnabled  []string
	nextResult   TurnResult
	confirmed    bool
	declined     bool
	modelLoaded  bool
}

func (f *fakeSession) ScreenKey() string            { return f.screenKey }
func (f *fakeSession) AvailableTools() []ToolChoice { return f.tools }
func (f *fakeSession) OnToolsChanged(fn func())     { f.onChange = fn }
func (f *fakeSession) EnsureModelReady(onProgress func(loaded, total int64)) error {
	if onProgress != nil {
		onProgress(50, 100)
		onProgress(100, 100)
	}
	f.modelLoaded = true
	return nil
}
func (f *fakeSession) SendMessage(text string, enabledTools []string, done func(TurnResult, error)) {
	f.sentText = text
	f.sentEnabled = enabledTools
	done(f.nextResult, nil)
}
func (f *fakeSession) ConfirmPending(done func(TurnResult, error)) {
	f.confirmed = true
	done(TurnResult{Text: "Borrado."}, nil)
}
func (f *fakeSession) DeclinePending(done func(TurnResult, error)) {
	f.declined = true
	done(TurnResult{Text: "Cancelado."}, nil)
}

func TestAssistantPanel_VisibilityAndPerScreenSetup(t *testing.T) {
	resetScreenConfig()

	sess := &fakeSession{screenKey: "service_catalog.specialties"}
	p := New(sess)
	if p.HasTools() {
		t.Fatal("trigger must stay hidden when screen has 0 tools")
	}

	sess.tools = []ToolChoice{
		{Name: "service_catalog.specialty.create", Label: "Agregar especialidad", AskFirst: false},
		{Name: "service_catalog.specialty.update", Label: "Cambiar especialidad", AskFirst: false},
		{Name: "service_catalog.specialty.delete", Label: "Borrar especialidad", AskFirst: true},
	}
	sess.onChange()

	if !p.HasTools() {
		t.Fatal("trigger must be visible when screen has tools")
	}
	if p.Configured() {
		t.Fatal("first time on screen must show setup step")
	}
	// AskFirst tool must be unchecked by default.
	if len(p.EnabledTools()) != 2 {
		t.Fatalf("expected 2 non-AskFirst tools enabled by default, got %v", p.EnabledTools())
	}

	if err := p.Activate(); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if !p.Configured() || !sess.modelLoaded {
		t.Fatal("expected panel configured and model ready after Activate")
	}

	// Re-entering the same screen restores saved local preferences (D6).
	p2 := New(sess)
	if !p2.Configured() {
		t.Fatal("expected saved per-screen config to be restored")
	}
}

func TestAssistantPanel_ConversationResultCardAndConfirmation(t *testing.T) {
	resetScreenConfig()

	sess := &fakeSession{
		screenKey: "service_catalog.specialties",
		tools: []ToolChoice{
			{Name: "service_catalog.specialty.update", Label: "Cambiar", AskFirst: false},
			{Name: "service_catalog.specialty.delete", Label: "Borrar", AskFirst: true},
		},
	}
	p := New(sess)
	var openedEntity, openedID string
	p.BindOpenRecord(func(entity, recordID string) {
		openedEntity = entity
		openedID = recordID
	})
	if err := p.Activate(); err != nil {
		t.Fatalf("Activate: %v", err)
	}

	// 1. Update returns D14 result card.
	sess.nextResult = TurnResult{
		Text: "Listo: Pediatría ahora es verde.",
		Changes: []ChangeSummary{{
			Entity:   "specialty",
			RecordID: "sp-ped",
			Summary:  "Pediatría · color: azul → verde",
		}},
	}
	p.Send("Cambia el color de Pediatría a verde")
	if sess.sentText != "Cambia el color de Pediatría a verde" {
		t.Fatalf("unexpected sentText: %q", sess.sentText)
	}
	if len(p.changes) != 1 || p.changes[0].RecordID != "sp-ped" {
		t.Fatalf("expected 1 D14 change card, got %#v", p.changes)
	}
	p.OnOpenRecord(p.changes[0].Entity, p.changes[0].RecordID)
	if openedEntity != "specialty" || openedID != "sp-ped" {
		t.Fatalf("unexpected OnOpenRecord: %s / %s", openedEntity, openedID)
	}

	// 2. Delete pauses for confirmation; Decline cancels without executing.
	sess.nextResult = TurnResult{
		PendingText: "Voy a borrar la especialidad Nutrición (nu). ¿Confirmas?",
		ConfirmVerb: "Sí, borrar",
	}
	p.Send("Borra Nutrición")
	if p.pendingText.Get() == "" {
		t.Fatal("expected pending confirmation card")
	}
	p.Decline()
	if !sess.declined || sess.confirmed {
		t.Fatalf("expected declined=true confirmed=false, got declined=%v confirmed=%v", sess.declined, sess.confirmed)
	}
}
