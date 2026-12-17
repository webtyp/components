package assistantpanel

type fakeSession struct {
	screenKey   string
	tools       []ToolChoice
	onChange    func()
	sentText    string
	sentEnabled []string
	nextResult  TurnResult
	confirmed   bool
	declined    bool
	modelLoaded bool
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
