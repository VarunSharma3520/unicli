package views

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/state"
	"github.com/VarunSharma3520/unicli/internal/tui/components"
)

const settingsRows = 5

type SettingsModel struct {
	cfg     state.Settings
	choices []string
	cursor  int
	SelA      [2]int
	SelB      [2]int
	Selecting bool
	Copied    bool
}

func NewSettingsModel() SettingsModel {
	return SettingsModel{cfg: state.DefaultSettings()}
}

func (m SettingsModel) SetSettings(s state.Settings) SettingsModel {
	m.cfg = s
	return m
}

func (m SettingsModel) SetChoices(names []string) SettingsModel {
	m.choices = names
	return m
}

func (m SettingsModel) Settings() state.Settings {
	return m.cfg
}

func (m SettingsModel) startupOptions() []string {
	opts := []string{"last", "ask"}
	for _, c := range m.choices {
		if c != "last" && c != "ask" {
			opts = append(opts, c)
		}
	}
	return opts
}

func (m SettingsModel) startupLabel() string {
	switch m.cfg.Startup {
	case "last":
		return "last used"
	case "ask":
		return "always ask"
	default:
		return m.cfg.Startup
	}
}

func (m SettingsModel) cycleStartup() SettingsModel {
	opts := m.startupOptions()
	at := 0
	for i, o := range opts {
		if o == m.cfg.Startup {
			at = i
			break
		}
	}
	m.cfg.Startup = opts[(at+1)%len(opts)]
	return m
}

func boolLabel(b bool) string {
	if b {
		return "[x] on"
	}
	return "[ ] off"
}

func (m SettingsModel) emitChanged() tea.Cmd {
	cfg := m.cfg
	return func() tea.Msg { return MsgSettingsChanged{Settings: cfg} }
}

func (m SettingsModel) Update(msg tea.Msg) (SettingsModel, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		m.Copied = false
		m.SelA, m.SelB = [2]int{}, [2]int{}
		m.Selecting = false
		switch key.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < settingsRows-1 {
				m.cursor++
			}
		case " ", "space", "right", "l", "enter":
			switch m.cursor {
			case 0:
				m = m.cycleStartup()
			case 1:
				m.cfg.Mouse = !m.cfg.Mouse
			case 2:
				m.cfg.CopyOnSelect = !m.cfg.CopyOnSelect
			case 3:
				m.cfg.ConfirmExecute = !m.cfg.ConfirmExecute
			case 4:
				m.cfg.TailOutput = !m.cfg.TailOutput
			}
			return m, m.emitChanged()
		case "esc":
			return m, func() tea.Msg { return MsgHome{} }
		}
		return m, nil
	}
	if click, ok := msg.(tea.MouseClickMsg); ok {
		if click.Button == tea.MouseLeft {
			if i := click.Y - 2; i >= 0 && i < settingsRows {
				m.cursor = i
			}
			m.SelA, m.SelB = [2]int{click.Y, click.X}, [2]int{click.Y, click.X}
			m.Selecting = true
			m.Copied = false
		}
		return m, nil
	}
	if motion, ok := msg.(tea.MouseMotionMsg); ok {
		if m.Selecting {
			m.SelB = [2]int{motion.Y, motion.X}
		}
		return m, nil
	}
	if rel, ok := msg.(tea.MouseReleaseMsg); ok {
		if rel.Button != tea.MouseLeft || !m.Selecting {
			return m, nil
		}
		m.Selecting = false
		if m.SelA == m.SelB {
			return m, nil
		}
		if text := selectionText(m.content(), m.SelA, m.SelB); strings.TrimSpace(text) != "" {
			_ = clipboard.CopySelection(text)
			m.Copied = true
		}
		return m, nil
	}
	return m, nil
}

func (m SettingsModel) rowLabel(i int) (string, string) {
	switch i {
	case 0:
		return "Startup CLI", m.startupLabel()
	case 1:
		return "Mouse support", boolLabel(m.cfg.Mouse)
	case 2:
		return "Copy on select", boolLabel(m.cfg.CopyOnSelect)
	case 3:
		return "Confirm before run", boolLabel(m.cfg.ConfirmExecute)
	case 4:
		return "Follow live output", boolLabel(m.cfg.TailOutput)
	}
	return "", ""
}

func (m SettingsModel) content() string {
	header := components.NewHeader("Settings", "tune unicli").View().Content
	var sb strings.Builder
	for i := 0; i < settingsRows; i++ {
		name, val := m.rowLabel(i)
		marker := " "
		if i == m.cursor {
			marker = components.CursorStyle.Render(">")
			name = components.TitleStyle.Render(name)
		}
		sb.WriteString("  " + marker + " " + name + "  " + components.ValueStyle.Render(val) + "\n")
	}
	hint := help.New().ShortHelpView([]key.Binding{
		key.NewBinding(key.WithKeys("up", "down", "j", "k"), key.WithHelp("\u2191\u2193/jk", "navigate")),
		key.NewBinding(key.WithKeys("space", "enter"), key.WithHelp("space", "change")),
		key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "keymaps")),
	})
	hintText := hint
	if m.Copied {
		hintText += " \u2022 \u2713 copied"
	}
	return header + "\n\n" + sb.String() + "\n  " + components.DimStyle.Render(hintText)
}

func (m SettingsModel) View() tea.View {
	return tea.NewView(applySelection(m.content(), m.SelA, m.SelB))
}
