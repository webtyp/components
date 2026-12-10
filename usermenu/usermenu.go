// Package usermenu is the identity surface of an application shell: who is
// logged in, at rest, and what they can do about it, on demand.
package usermenu

import (
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/svg"
	"webtyp.com/widget"
)

// NameUserMenu is the widget identity.
const NameUserMenu = widget.Name("usermenu")

const (
	PartTrigger = widget.Part("trigger")
	PartAvatar  = widget.Part("avatar")
	PartName    = widget.Part("name")
	PartPanel   = widget.Part("panel")
	PartRoles   = widget.Part("roles")
	PartRole    = widget.Part("role")
	PartActions = widget.Part("actions")
	PartPrefs   = widget.Part("prefs")

	// PartAction is what a control placed in the actions slot wears. The slot
	// takes a Component the consumer builds — this package never sees it — so
	// without a part to carry, that control arrives with no class this sheet
	// can reach and renders as bare text in the middle of a panel: the shell
	// that shipped a "Cerrar Sesión" button styled nothing at all, because the
	// class it invented existed in no stylesheet anywhere.
	//
	// Tag the control with it and the menu's own button treatment applies:
	//
	//	Button().Text("Log out").Class(string(usermenu.NameUserMenu.Class(usermenu.PartAction)))
	PartAction = widget.Part("action")

	PartBackdrop = widget.Part("backdrop")

	// PartRows holds the rows (Row); PartRow is one, PartRowIcon its glyph, PartRowLabel what it is and
	// PartRowDetail what it shows now, at the end.
	PartRows      = widget.Part("rows")
	PartRow       = widget.Part("row")
	PartRowIcon   = widget.Part("row-icon")
	PartRowLabel  = widget.Part("row-label")
	PartRowDetail = widget.Part("row-detail")
)

var (
	clsRoot      = NameUserMenu.Root()
	clsTrigger   = NameUserMenu.Class(PartTrigger)
	clsAvatar    = NameUserMenu.Class(PartAvatar)
	clsName      = NameUserMenu.Class(PartName)
	clsPanel     = NameUserMenu.Class(PartPanel)
	clsRoles     = NameUserMenu.Class(PartRoles)
	clsRole      = NameUserMenu.Class(PartRole)
	clsActions   = NameUserMenu.Class(PartActions)
	clsRows      = NameUserMenu.Class(PartRows)
	clsRow       = NameUserMenu.Class(PartRow)
	clsRowIcon   = NameUserMenu.Class(PartRowIcon)
	clsRowLabel  = NameUserMenu.Class(PartRowLabel)
	clsRowDetail = NameUserMenu.Class(PartRowDetail)
	clsPrefs     = NameUserMenu.Class(PartPrefs)
	clsBackdrop  = NameUserMenu.Class(PartBackdrop)
)

// roleChars is the chip's budget, calibrated against the --chip-width the skin
// gives it. Truncate counts the three-byte ellipsis inside this number.
//
// The count is BYTES, not runes, so an accented character costs two and a cut
// can land mid-character. Role names are short labels in practice.
const roleChars = 14

// menuGroup makes each UserMenu on a page part of one native "exclusive
// accordion": opening one closes any other. A shell renders two — one for the
// header and one for the drawer — and without this, opening either would leave
// the other open behind a viewport change.
const menuGroup = "usermenu-group"

// UserMenu shows who is logged in and, on demand, the roles they hold and the
// preferences they can change.
//
// It takes plain data, never an interface owned by a shell: this package sits
// below any layout in the dependency graph, and typing the shell's contract
// here would invert that. A shell adapts whatever it knows into these fields.
type UserMenu struct {
	Element

	// Name is who is logged in. The only thing shown at rest beside the avatar.
	Name string

	// Avatar is the URL of their picture. Empty is normal and expected — most
	// systems have no image for most users — and falls back to Fallback.
	Avatar string

	// Roles are display names, not codes. They appear only inside the panel: a
	// shell cannot know how many roles an application defines nor how long
	// their names are, so nothing unbounded may sit in the resting state.
	Roles []string

	// Fallback is the glyph drawn when Avatar is empty. The shell owns it —
	// picking a sprite is a rendering decision and this component has no
	// business making it for its host.
	Fallback svg.Icon

	// Preferences holds what the SHELL lets every user tune — the theme and
	// language controls platformd always puts here — one under the other.
	// Rendered between the roles and the actions. Optional; the panel simply
	// omits the section.
	Preferences []Component

	// Rows are lines that open or choose something — «Peripherals», the cases of a demo — drawn between the
	// preferences and the actions: an icon, what it is, and at the end what it shows now. Optional.
	Rows []Row

	// Actions holds what the APP offers — a sign-out, a site picker.
	// Optional; the panel simply omits the section.
	Actions Component

	open *SignalBool
}

// Row is one line of the menu: Icon (optional) and Label say what it is, Detail (optional) what it shows now
// («Test ›», «camera + joystick»), Current marks the one in effect among its siblings, Choose runs when it is pressed.
// Labels arrive translated: the menu takes plain data.
//
//	usermenu.Row{Icon: camera.Ref, Label: "Peripherals", Detail: "Test", Choose: check.Open}
type Row struct {
	Icon    svg.Icon
	Label   string
	Detail  string
	Current bool
	Choose  func()
}

func (m *UserMenu) ensure() {
	if m.open == nil {
		m.open = NewBool(false)
	}
}

func (m *UserMenu) Init(_ Ctx) { m.ensure() }

func (m *UserMenu) WidgetName() widget.Name { return NameUserMenu }
func (m *UserMenu) WidgetKind() widget.Kind { return widget.Menu }

func (m *UserMenu) Render() *Element {
	m.ensure()

	trigger := Summary().Set(clsTrigger.AsAttr()).
		Attr("aria-label", m.Name)

	if m.Avatar != "" {
		trigger.Child(NewElement("img").
			Set(clsAvatar.AsAttr()).
			Attr("src", m.Avatar).
			Attr("alt", "").
			Attr("loading", "lazy"))
	} else {
		trigger.Child(m.Fallback.Render(string(clsAvatar)))
	}
	trigger.Child(Span().Set(clsName.AsAttr()).Text(m.Name))

	panel := Div().Set(clsPanel.AsAttr())

	if len(m.Roles) > 0 {
		roles := Div().Set(clsRoles.AsAttr())
		for _, r := range m.Roles {
			roles.Child(Span().Set(clsRole.AsAttr()).
				Attr("title", r). // the untruncated name stays reachable
				Text(fmt.Convert(r).Truncate(roleChars).String()))
		}
		panel.Child(roles)
	}

	if len(m.Preferences) > 0 {
		prefs := Div().Set(clsPrefs.AsAttr())
		for _, c := range m.Preferences {
			prefs.Child(c)
		}
		panel.Child(prefs)
	}

	if len(m.Rows) > 0 {
		rows := Div().Set(clsRows.AsAttr())
		for _, r := range m.Rows {
			rows.Child(renderRow(r))
		}
		panel.Child(rows)
	}

	if m.Actions != nil {
		panel.Child(Div().Set(clsActions.AsAttr()).Child(m.Actions))
	}

	// <details> writes its native `open` onto ITSELF, so the backdrop cannot
	// select on it — the state has to be mirrored into a signal the sheet can
	// reach. Same mechanism targetlist uses for its row menus.
	backdrop := Div().Set(clsBackdrop.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return m.open.Get() })

	// Order matters and is not cosmetic. The backdrop and the panel both sit on
	// the widget's stacking level, so among equals the LATER one paints on top:
	// with the backdrop last it covered the panel and swallowed every click
	// meant for the controls inside. Backdrop before panel — the order
	// targetlist already uses. The <summary> stays first because that is what
	// makes it the disclosure control.
	menu := Details().Set(clsRoot.AsAttr()).
		Attr("name", menuGroup).
		Child(trigger).
		Child(backdrop).
		Child(panel)

	menu.OnToggle(func(Event) {
		if ref, ok := menu.Ref(); ok {
			m.open.Set(ref.GetAttr("open") != "<null>")
		}
	})

	backdrop.OnClick(func(Event) {
		if ref, ok := menu.Ref(); ok {
			ref.RemoveAttr("open")
		}
		m.open.Set(false)
	})

	return menu
}

// renderRow draws one Row as a button.
func renderRow(r Row) *Element {
	row := Button().Set(clsRow.AsAttr()).Attr("type", "button")
	if r.Icon != "" {
		row.Child(r.Icon.Render(string(clsRowIcon)))
	}
	row.Child(Span().Set(clsRowLabel.AsAttr()).Text(r.Label))
	if r.Detail != "" {
		row.Child(Span().Set(clsRowDetail.AsAttr()).Text(r.Detail))
	}
	if r.Current {
		row.Attr("aria-current", "true").SetState(widget.Current)
	}
	choose := r.Choose
	row.OnClick(func(Event) {
		if choose != nil {
			choose()
		}
	})
	return row
}
