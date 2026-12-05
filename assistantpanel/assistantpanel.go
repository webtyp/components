// Package assistantpanel provides the standard "✦ AI" header trigger and non-modal side panel
// for the in-browser AI assistant (D5, D6, D12, D14).
//
// Design: https://github.com/webtyp/docs/blob/main/BROWSER_ASSISTANT_DESIGN.md
package assistantpanel

import (
	"webtyp.com/components/bubblethread"
	"webtyp.com/components/composebar"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// NameAssistantPanel is the widget identity.
const NameAssistantPanel = widget.Name("assistantpanel")

const (
	PartTrigger     = widget.Part("trigger")
	PartPanel       = widget.Part("panel")
	PartHeader      = widget.Part("header")
	PartTitle       = widget.Part("title")
	PartHeaderBtns  = widget.Part("header-btns")
	PartIconBtn     = widget.Part("icon-btn")
	PartSetup       = widget.Part("setup")
	PartIntro       = widget.Part("intro")
	PartSectionHead = widget.Part("section-head")
	PartToolList    = widget.Part("tool-list")
	PartToolOption  = widget.Part("tool-option")
	PartAskNote     = widget.Part("ask-note")
	PartModelNote   = widget.Part("model-note")
	PartActivateBtn = widget.Part("activate-btn")
	PartThread      = widget.Part("thread")
	PartThinking    = widget.Part("thinking")
	PartConfirmCard = widget.Part("confirm-card")
	PartConfirmText = widget.Part("confirm-text")
	PartConfirmBtns = widget.Part("confirm-btns")
	PartConfirmYes  = widget.Part("confirm-yes")
	PartConfirmNo   = widget.Part("confirm-no")
	PartResultCard  = widget.Part("result-card")
	PartResultText  = widget.Part("result-text")
	PartResultView  = widget.Part("result-view")
	PartCompose     = widget.Part("compose")
)

var (
	clsRoot        = NameAssistantPanel.Root()
	clsTrigger     = NameAssistantPanel.Class(PartTrigger)
	clsPanel       = NameAssistantPanel.Class(PartPanel)
	clsHeader      = NameAssistantPanel.Class(PartHeader)
	clsTitle       = NameAssistantPanel.Class(PartTitle)
	clsHeaderBtns  = NameAssistantPanel.Class(PartHeaderBtns)
	clsIconBtn     = NameAssistantPanel.Class(PartIconBtn)
	clsSetup       = NameAssistantPanel.Class(PartSetup)
	clsIntro       = NameAssistantPanel.Class(PartIntro)
	clsSectionHead = NameAssistantPanel.Class(PartSectionHead)
	clsToolList    = NameAssistantPanel.Class(PartToolList)
	clsToolOption  = NameAssistantPanel.Class(PartToolOption)
	clsAskNote     = NameAssistantPanel.Class(PartAskNote)
	clsModelNote   = NameAssistantPanel.Class(PartModelNote)
	clsActivateBtn = NameAssistantPanel.Class(PartActivateBtn)
	clsThread      = NameAssistantPanel.Class(PartThread)
	clsThinking    = NameAssistantPanel.Class(PartThinking)
	clsConfirmCard = NameAssistantPanel.Class(PartConfirmCard)
	clsConfirmText = NameAssistantPanel.Class(PartConfirmText)
	clsConfirmBtns = NameAssistantPanel.Class(PartConfirmBtns)
	clsConfirmYes  = NameAssistantPanel.Class(PartConfirmYes)
	clsConfirmNo   = NameAssistantPanel.Class(PartConfirmNo)
	clsResultCard  = NameAssistantPanel.Class(PartResultCard)
	clsResultText  = NameAssistantPanel.Class(PartResultText)
	clsResultView  = NameAssistantPanel.Class(PartResultView)
	clsCompose     = NameAssistantPanel.Class(PartCompose)
)

const (
	textTriggerLabel   lang.Text = "AI"
	textPanelTitle     lang.Text = "AI Assistant"
	textIntro          lang.Text = "An AI assistant can use this screen for you, with your same permissions. It runs on this device: what you write never leaves to the internet."
	textWhatCanItDo    lang.Text = "What can it do here?"
	textAlwaysAsks     lang.Text = "(always asks you first)"
	textModelHeading   lang.Text = "AI Model"
	textModelNote      lang.Text = "Downloaded once on this device and kept in local cache."
	textActivate       lang.Text = "Enable assistant on this screen"
	textPlaceholder    lang.Text = "Write what you need..."
	textSend           lang.Text = "Send"
	textSettings       lang.Text = "Configure assistant"
	textClose          lang.Text = "Close"
	textThinking       lang.Text = "..."
	textConfirmYes     lang.Text = "Yes, continue"
	textConfirmNo      lang.Text = "No"
	textViewRecord     lang.Text = "View"
	textDownloading    lang.Text = "Downloading model..."
	textEmptyThread    lang.Text = "Ask the assistant to help with this screen."
)

// ToolChoice describes one tool offered by the active screen.
type ToolChoice struct {
	Name     string
	Label    string
	AskFirst bool // true (consequentialHint): unchecked by default and labeled "(always asks you first)"
}

// ChangeSummary describes one applied record change for the D14 result card.
type ChangeSummary struct {
	Entity   string
	RecordID string
	Summary  string
}

// TurnResult is the outcome of one user message, confirmation, or decline.
type TurnResult struct {
	Text        string
	PendingText string
	ConfirmVerb string
	Changes     []ChangeSummary
	ToolCalls   []string // names of WebMCP tools invoked during this turn
}

// AssistantSession is the narrow contract AssistantPanel uses to talk to the agent harness.
type AssistantSession interface {
	ScreenKey() string
	AvailableTools() []ToolChoice
	OnToolsChanged(fn func())
	EnsureModelReady(onProgress func(loaded, total int64)) error
	SendMessage(text string, enabledTools []string, done func(TurnResult, error))
	ConfirmPending(done func(TurnResult, error))
	DeclinePending(done func(TurnResult, error))
}

// AssistantPanel renders the "✦ AI" header trigger and the non-modal side panel (D5, D6, D12, D14).
type AssistantPanel struct {
	Element
	Session      AssistantSession
	OnOpenRecord func(entity, recordID string)

	open       *SignalBool
	hasTools   *SignalBool
	configured *SignalBool
	busy       *SignalBool
	statusText *SignalString

	pendingText *SignalString
	confirmVerb *SignalString

	setupNodes    *SignalNodes
	resultNodes   *SignalNodes
	toolCallNodes *SignalNodes

	thread  *bubblethread.BubbleThread
	compose *composebar.ComposeBar

	tools       []ToolChoice
	enabled     []string
	changes     []ChangeSummary
	toolCalls   []string
	nextMsgID   int
	initialized bool
}

// New constructs an AssistantPanel bound to session.
func New(session AssistantSession) *AssistantPanel {
	p := &AssistantPanel{Session: session}
	p.ensure()
	if session != nil {
		p.refreshTools()
		session.OnToolsChanged(p.refreshTools)
	}
	return p
}

func (p *AssistantPanel) WidgetName() widget.Name { return NameAssistantPanel }
func (p *AssistantPanel) WidgetKind() widget.Kind { return widget.Disclosure }

func (p *AssistantPanel) ensure() {
	if p.initialized {
		return
	}
	p.initialized = true
	p.open = NewBool(false)
	p.hasTools = NewBool(false)
	p.configured = NewBool(false)
	p.busy = NewBool(false)
	p.statusText = NewString("")
	p.pendingText = NewString("")
	p.confirmVerb = NewString("")
	p.setupNodes = NewNodes()
	p.resultNodes = NewNodes()
	p.toolCallNodes = NewNodes()
	p.thread = &bubblethread.BubbleThread{Empty: textEmptyThread}
	p.thread.Init(nil)
	p.compose = &composebar.ComposeBar{
		Placeholder: textPlaceholder,
		SendLabel:   textSend,
		Disabled:    p.busy,
		OnSend:      p.handleSend,
	}
	p.compose.Init(nil)
}

// Init prepares internal reactive signals (repeatable per components skill).
func (p *AssistantPanel) Init(_ Ctx) {
	p.ensure()
	if p.Session != nil {
		p.refreshTools()
	}
}

// BindOpenRecord wires the D14 "View" button to open the changed record in the active form.
func (p *AssistantPanel) BindOpenRecord(open func(entity, recordID string)) {
	p.OnOpenRecord = open
}

// Open opens or closes the non-modal side panel.
func (p *AssistantPanel) SetOpen(open bool) {
	p.ensure()
	p.open.Set(open)
}

// IsOpen reports whether the side panel is currently open.
func (p *AssistantPanel) IsOpen() bool {
	p.ensure()
	return p.open.Get()
}

// HasTools reports whether the active screen currently exposes at least one tool.
func (p *AssistantPanel) HasTools() bool {
	p.ensure()
	return p.hasTools.Get()
}

// Configured reports whether the user has already saved tool choices for this screen.
func (p *AssistantPanel) Configured() bool {
	p.ensure()
	return p.configured.Get()
}

// EnabledTools returns the tool names currently enabled for this screen.
func (p *AssistantPanel) EnabledTools() []string {
	out := make([]string, len(p.enabled))
	copy(out, p.enabled)
	return out
}

// Trigger returns the standard "✦ AI" header button placed beside "(i)" in platformd.
// It is visible only while the active screen has registered tools (D5).
func (p *AssistantPanel) Trigger() Component {
	p.ensure()
	return &triggerComponent{panel: p}
}

// Panel returns the non-modal side panel mounted beside the main stage.
func (p *AssistantPanel) Panel() Component {
	p.ensure()
	return p
}

type triggerComponent struct {
	Element
	panel *AssistantPanel
}

func (t *triggerComponent) Render() *Element {
	btn := Button().Set(clsTrigger.AsAttr()).
		Attr("type", "button").
		Attr("aria-haspopup", "true").
		BindState(widget.Open, t.panel.open).
		Text("✦ " + lang.Translate(textTriggerLabel).String()).
		OnClick(func(e Event) {
			e.StopPropagation()
			t.panel.open.Toggle()
		})
	return Show(t.panel.hasTools, func() *Element { return btn })
}

// Render builds the non-modal side panel (<aside>).
func (p *AssistantPanel) Render() *Element {
	p.ensure()

	headerBtns := Div().Set(clsHeaderBtns.AsAttr()).
		Child(Show(p.configured, func() *Element {
			return Button().Set(clsIconBtn.AsAttr()).
				Attr("type", "button").
				Attr("aria-label", lang.Translate(textSettings).String()).
				Text("⚙").
				OnClick(func(Event) {
					p.configured.Set(false)
				})
		})).
		Child(Button().Set(clsIconBtn.AsAttr()).
			Attr("type", "button").
			Attr("aria-label", lang.Translate(textClose).String()).
			Text("×").
			OnClick(func(Event) {
				p.open.Set(false)
			}))

	header := Div().Set(clsHeader.AsAttr()).
		Child(Span().Set(clsTitle.AsAttr()).Text("✦ " + lang.Translate(textPanelTitle).String())).
		Child(headerBtns)

	setupView := Div().Set(clsSetup.AsAttr()).
		Child(P().Set(clsIntro.AsAttr()).Text(lang.Translate(textIntro).String())).
		Child(H2().Set(clsSectionHead.AsAttr()).Text(lang.Translate(textWhatCanItDo).String())).
		Child(Div().Set(clsToolList.AsAttr()).BindChildren(p.setupNodes)).
		Child(H2().Set(clsSectionHead.AsAttr()).Text(lang.Translate(textModelHeading).String())).
		Child(P().Set(clsModelNote.AsAttr()).Text(lang.Translate(textModelNote).String())).
		Child(P().Set(clsModelNote.AsAttr()).BindText(p.statusText)).
		Child(Button().Set(clsActivateBtn.AsAttr()).
			Attr("type", "button").
			BindState(widget.Busy, p.busy).
			Text(lang.Translate(textActivate).String()).
			OnClick(func(Event) {
				p.Activate()
			}))

	thinking := Show(p.busy, func() *Element {
		return Div().Set(clsThinking.AsAttr()).
			Attr("role", "status").
			Attr("aria-live", "polite").
			Text(lang.Translate(textThinking).String())
	})

	hasPending := DeriveBool(func() bool { return p.pendingText.Get() != "" })
	confirmCard := Show(hasPending, func() *Element {
		yesLabel := p.confirmVerb.Get()
		if yesLabel == "" {
			yesLabel = lang.Translate(textConfirmYes).String()
		}
		return Div().Set(clsConfirmCard.AsAttr()).
			Child(P().Set(clsConfirmText.AsAttr()).BindText(p.pendingText)).
			Child(Div().Set(clsConfirmBtns.AsAttr()).
				Child(Button().Set(clsConfirmYes.AsAttr()).
					Attr("type", "button").
					Text(yesLabel).
					OnClick(func(Event) { p.Confirm() })).
				Child(Button().Set(clsConfirmNo.AsAttr()).
					Attr("type", "button").
					Text(lang.Translate(textConfirmNo).String()).
					OnClick(func(Event) { p.Decline() })))
	})

	chatView := Div().Set(clsThread.AsAttr()).
		Child(p.thread.Render()).
		Child(Div().BindChildren(p.resultNodes)).
		Child(thinking).
		Child(confirmCard).
		Child(Div().Set(clsCompose.AsAttr()).Child(p.compose.Render()))

	body := Show(p.configured, func() *Element { return chatView })
	setupWrap := Show(DeriveBool(func() bool { return !p.configured.Get() }), func() *Element { return setupView })

	panel := NewElement("aside").Set(clsPanel.AsAttr()).
		Attr("aria-label", lang.Translate(textPanelTitle).String()).
		BindState(widget.Open, p.open).
		Child(header).
		Child(setupWrap).
		Child(body).
		Child(Div().Attr("hidden", "true").BindChildren(p.toolCallNodes))

	return Div().Set(clsRoot.AsAttr()).
		BindState(widget.Open, p.open).
		Child(panel)
}

func (p *AssistantPanel) refreshTools() {
	p.ensure()
	if p.Session == nil {
		p.tools = nil
		p.hasTools.Set(false)
		return
	}
	p.tools = p.Session.AvailableTools()
	p.hasTools.Set(len(p.tools) > 0)

	screenKey := p.Session.ScreenKey()
	if saved, ok := loadScreenConfig(screenKey); ok {
		p.enabled = saved
		p.configured.Set(true)
	} else {
		p.enabled = defaultEnabledTools(p.tools)
		p.configured.Set(false)
	}
	p.rebuildSetupNodes()
}

func defaultEnabledTools(tools []ToolChoice) []string {
	var out []string
	for _, t := range tools {
		if !t.AskFirst {
			out = append(out, t.Name)
		}
	}
	return out
}

func (p *AssistantPanel) rebuildSetupNodes() {
	nodes := make([]*Element, 0, len(p.tools))
	for _, tool := range p.tools {
		tool := tool
		checked := NewBool(containsString(p.enabled, tool.Name))
		cb := Input("checkbox").
			BindAttrBool("checked", checked).
			OnChange(func(Event) {
				checked.Toggle()
				p.toggleTool(tool.Name, checked.Get())
			})
		lbl := Label().Set(clsToolOption.AsAttr()).
			Key("tool-" + tool.Name).
			Child(cb).
			Child(Span().Text(tool.Label))
		if tool.AskFirst {
			lbl.Child(Span().Set(clsAskNote.AsAttr()).Text(" " + lang.Translate(textAlwaysAsks).String()))
		}
		nodes = append(nodes, lbl)
	}
	p.setupNodes.Set(nodes)
}

func (p *AssistantPanel) toggleTool(name string, on bool) {
	if on {
		if !containsString(p.enabled, name) {
			p.enabled = append(p.enabled, name)
		}
		return
	}
	filtered := make([]string, 0, len(p.enabled))
	for _, n := range p.enabled {
		if n != name {
			filtered = append(filtered, n)
		}
	}
	p.enabled = filtered
}

// Activate saves the per-screen tool selection on this device (D6), ensures the model is ready,
// and switches the panel into conversation mode.
func (p *AssistantPanel) Activate() error {
	p.ensure()
	if p.Session == nil {
		return nil
	}
	saveScreenConfig(p.Session.ScreenKey(), p.enabled)
	p.busy.Set(true)
	p.statusText.Set(lang.Translate(textDownloading).String())
	err := p.Session.EnsureModelReady(func(loaded, total int64) {
		if total > 0 {
			pct := (loaded * 100) / total
			p.statusText.Set(fmt.Sprintf("%s %d%%", lang.Translate(textDownloading).String(), pct))
		}
	})
	p.busy.Set(false)
	if err != nil {
		p.statusText.Set(err.Error())
		return err
	}
	p.statusText.Set("")
	p.configured.Set(true)
	return nil
}

// Send submits a user prompt to the assistant session.
func (p *AssistantPanel) Send(text string) {
	p.ensure()
	p.handleSend(text)
}

func (p *AssistantPanel) handleSend(text string) {
	if p.Session == nil || fmt.TrimSpace(text) == "" {
		return
	}
	p.appendBubble(text, true)
	p.pendingText.Set("")
	p.confirmVerb.Set("")
	p.busy.Set(true)
	p.Session.SendMessage(text, p.EnabledTools(), p.handleTurnDone)
}

// Confirm approves the pending consequential tool call (D12).
func (p *AssistantPanel) Confirm() {
	p.ensure()
	if p.Session == nil || p.pendingText.Get() == "" {
		return
	}
	p.pendingText.Set("")
	p.confirmVerb.Set("")
	p.busy.Set(true)
	p.Session.ConfirmPending(p.handleTurnDone)
}

// Decline cancels the pending consequential tool call (D12).
func (p *AssistantPanel) Decline() {
	p.ensure()
	if p.Session == nil || p.pendingText.Get() == "" {
		return
	}
	p.pendingText.Set("")
	p.confirmVerb.Set("")
	p.busy.Set(true)
	p.Session.DeclinePending(p.handleTurnDone)
}

func (p *AssistantPanel) handleTurnDone(res TurnResult, err error) {
	p.busy.Set(false)
	if err != nil {
		p.appendBubble(err.Error(), false)
		return
	}
	if res.PendingText != "" {
		p.pendingText.Set(res.PendingText)
		p.confirmVerb.Set(res.ConfirmVerb)
		return
	}
	if res.Text != "" {
		p.appendBubble(res.Text, false)
	}
	if len(res.ToolCalls) > 0 {
		p.toolCalls = append(p.toolCalls, res.ToolCalls...)
		p.rebuildToolCallMarkers()
	}
	if len(res.Changes) > 0 {
		p.changes = append(p.changes, res.Changes...)
		p.rebuildResultCards()
	}
}

func (p *AssistantPanel) rebuildToolCallMarkers() {
	nodes := make([]*Element, 0, len(p.toolCalls))
	for i, name := range p.toolCalls {
		nodes = append(nodes, Span().Key(fmt.Sprintf("tc-%d", i)).Attr("data-tool-call", name))
	}
	p.toolCallNodes.Set(nodes)
}

func (p *AssistantPanel) appendBubble(body string, mine bool) {
	p.nextMsgID++
	p.thread.Append(bubblethread.Bubble{
		ID:   fmt.Sprintf("m-%d", p.nextMsgID),
		Body: body,
		Mine: mine,
	})
}

func (p *AssistantPanel) rebuildResultCards() {
	nodes := make([]*Element, 0, len(p.changes))
	for i, ch := range p.changes {
		ch := ch
		card := Div().Set(clsResultCard.AsAttr()).
			Key(fmt.Sprintf("chg-%d-%s", i, ch.RecordID)).
			Child(Span().Set(clsResultText.AsAttr()).Text(ch.Summary)).
			Child(Button().Set(clsResultView.AsAttr()).
				Attr("type", "button").
				Text(lang.Translate(textViewRecord).String()).
				OnClick(func(Event) {
					if p.OnOpenRecord != nil {
						p.OnOpenRecord(ch.Entity, ch.RecordID)
					}
				}))
		nodes = append(nodes, card)
	}
	p.resultNodes.Set(nodes)
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}
