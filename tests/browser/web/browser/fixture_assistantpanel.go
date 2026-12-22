package main

import (
	"webtyp.com/components/assistantpanel"
	. "webtyp.com/dom"
	"webtyp.com/js"
)

// screenSession is the one screen the assistant panel is asked about: it only says which screen and which tools.
type screenSession struct{ tools []assistantpanel.ToolChoice }

func (s *screenSession) ScreenKey() string                                                    { return "service_catalog.specialties" }
func (s *screenSession) AvailableTools() []assistantpanel.ToolChoice                          { return s.tools }
func (s *screenSession) OnToolsChanged(func())                                                {}
func (s *screenSession) EnsureModelReady(func(loaded, total int64)) error                     { return nil }
func (s *screenSession) SendMessage(string, []string, func(assistantpanel.TurnResult, error)) {}
func (s *screenSession) ConfirmPending(func(assistantpanel.TurnResult, error))                {}
func (s *screenSession) DeclinePending(func(assistantpanel.TurnResult, error))                {}

func init() {
	// panelRestores() activates a panel, then asks a new one for the same screen whether it found the saved setup:
	// the browser's storage keeps what the person left enabled (the page starts with it empty).
	fixtures["assistantpanel"] = func(func(string)) Component {
		_ = LocalStorageClear()
		sess := &screenSession{tools: []assistantpanel.ToolChoice{{Name: "service_catalog.specialty.create", Label: "Agregar especialidad"}}}
		panel := assistantpanel.New(sess)
		js.Global().Set("panelRestores", js.FuncOf(func(this js.Value, args []js.Value) any {
			if err := panel.Activate(); err != nil {
				return "error:" + err.Error()
			}
			if assistantpanel.New(sess).Configured() {
				return "yes"
			}
			return "no"
		}))
		return panel
	}
}
