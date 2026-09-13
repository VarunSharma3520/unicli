package views

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/ir"
	"github.com/VarunSharma3520/unicli/internal/tui/components"
	"strings"
)

type ConfigureModel struct {
	IR        *ir.IR
	Copied    bool
	EnvValues map[string]string
	Cursor    int
	Editing   bool
	EditValue string
	EditPos   int
	Offset    int
	Height    int
	Width     int
	SelA      [2]int
	SelB      [2]int
	Selecting bool
}

func (m ConfigureModel) rowsHeight() int {
	h := m.Height
	if h <= 0 {
		h = 24
	}
	r := h - 5
	if r < 3 {
		r = 3
	}
	return r
}

func (m ConfigureModel) EnsureVisible() ConfigureModel {
	rh := m.rowsHeight()
	total := len(m.IR.Environment)
	if total <= rh {
		m.Offset = 0
		return m
	}
	if m.Cursor < m.Offset {
		m.Offset = m.Cursor
	}
	if m.Cursor >= m.Offset+rh {
		m.Offset = m.Cursor - rh + 1
	}
	if maxOff := total - rh; m.Offset > maxOff {
		m.Offset = maxOff
	}
	return m
}

func NewConfigureModel(ir *ir.IR) ConfigureModel {
	vals := make(map[string]string)
	for _, env := range ir.Environment {
		vals[env.Name] = ""
	}
	return ConfigureModel{
		IR:        ir,
		EnvValues: vals,
		Cursor:    0,
	}
}


func (m ConfigureModel) currentName() string {
	if m.Cursor < 0 || m.Cursor >= len(m.IR.Environment) {
		return ""
	}
	return m.IR.Environment[m.Cursor].Name
}

func (m ConfigureModel) startEdit() ConfigureModel {
	if name := m.currentName(); name != "" {
		m.Editing = true
		m.EditValue = m.EnvValues[name]
		m.EditPos = len(m.EditValue)
	}
	return m
}

func (m ConfigureModel) confirmEdit() ConfigureModel {
	if name := m.currentName(); name != "" {
		m.EnvValues[name] = m.EditValue
	}
	m.Editing = false
	m.EditValue = ""
	m.EditPos = 0
	return m
}

func (m ConfigureModel) Update(msg tea.Msg) (ConfigureModel, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.Height = ws.Height
		m.Width = ws.Width
		m = m.EnsureVisible()
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseRight {
			if clip := clipboard.Paste(); clip != "" {
				return m, func() tea.Msg { return tea.PasteMsg{Content: clip} }
			}
			return m, nil
		}
		if msg.Button != tea.MouseLeft || m.Editing {
			return m, nil
		}
		i := m.Offset + (msg.Y - 3)
		if i < 0 || i >= len(m.IR.Environment) {
			return m, nil
		}
		m.Cursor = i
		m = m.EnsureVisible()
		m.SelA, m.SelB = [2]int{msg.Y, msg.X}, [2]int{msg.Y, msg.X}
		m.Selecting = true
		m.Copied = false
		return m, nil
	case tea.MouseMotionMsg:
		if m.Selecting {
			m.SelB = [2]int{msg.Y, msg.X}
		}
		return m, nil
	case tea.MouseReleaseMsg:
		if msg.Button != tea.MouseLeft || !m.Selecting {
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
	case tea.PasteMsg:
		if m.Editing {
			m.EditValue = m.EditValue[:m.EditPos] + msg.Content + m.EditValue[m.EditPos:]
			m.EditPos += len(msg.Content)
		}
		return m, nil
	case tea.KeyMsg:
		m.Copied = false
		m.SelA, m.SelB = [2]int{}, [2]int{}
		m.Selecting = false
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			if m.Editing {
				m.Editing = false
				m.EditValue = ""
				m.EditPos = 0
				return m, nil
			}
			return m, func() tea.Msg { return MsgHome{} }
		case "up", "k":
			if !m.Editing && m.Cursor > 0 {
				m.Cursor--
				m = m.EnsureVisible()
			}
		case "down", "j":
			if !m.Editing && m.Cursor < len(m.IR.Environment)-1 {
				m.Cursor++
				m = m.EnsureVisible()
			}
		case "y":
			if !m.Editing {
				_ = clipboard.Copy(m.EnvValues[m.currentName()])
				m.Copied = true
				return m, nil
			}
		case "enter":
			if m.Editing {
				m = m.confirmEdit()
			} else {
				m = m.startEdit()
			}
		case "left":
			if m.Editing && m.EditPos > 0 {
				m.EditPos--
			}
		case "right":
			if m.Editing && m.EditPos < len(m.EditValue) {
				m.EditPos++
			}
		case "backspace":
			if m.Editing && m.EditPos > 0 && len(m.EditValue) > 0 {
				m.EditValue = m.EditValue[:m.EditPos-1] + m.EditValue[m.EditPos:]
				m.EditPos--
			}
		default:
			if m.Editing && msg.Key().Text != "" {
				t := msg.Key().Text
				m.EditValue = m.EditValue[:m.EditPos] + t + m.EditValue[m.EditPos:]
				m.EditPos += len(t)
			}
		}
	}
	return m, nil
}

func (m ConfigureModel) content() string {
	header := components.NewHeader("Configure", "Set environment variables").View().Content
	var sb strings.Builder
	sb.WriteString(components.PanelTitleStyle.Render("  Environment Variables:") + "\n")
	envs := m.IR.Environment
	rh := m.rowsHeight()
	if len(envs) > rh {
		off := m.Offset
		if maxOff := len(envs) - rh; off > maxOff {
			off = maxOff
		}
		if off < 0 {
			off = 0
		}
		envs = envs[off : off+rh]
	}
	base := 0
	if len(m.IR.Environment) > rh {
		base = m.Offset
		if maxOff := len(m.IR.Environment) - rh; base > maxOff {
			base = maxOff
		}
		if base < 0 {
			base = 0
		}
	}
	for j, env := range envs {
		i := base + j
		cursor := " "
		name := env.Name
		if i == m.Cursor {
			cursor = components.CursorStyle.Render(">")
			name = components.TitleStyle.Render(env.Name)
		}
		val := m.EnvValues[env.Name]
		row := ""
		if m.Editing && i == m.Cursor {
			row = fmt.Sprintf("  %s %s = [%s%s%s]", cursor, name, m.EditValue[:m.EditPos], components.EditBoxStyle.Render("_"), m.EditValue[m.EditPos:])
		} else {
			row = fmt.Sprintf("  %s %s = %s", cursor, name, components.ValueStyle.Render(val))
		}
		sb.WriteString(truncLine(row, m.Width) + "\n")
	}
	hint := help.New().ShortHelpView([]key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "edit")),
		key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "keymaps")),
	})
	sb.WriteString("\n  " + components.DimStyle.Render(hint))
	return header + "\n\n" + sb.String()
}

func (m ConfigureModel) View() tea.View {
	return tea.NewView(applySelection(m.content(), m.SelA, m.SelB))
}
