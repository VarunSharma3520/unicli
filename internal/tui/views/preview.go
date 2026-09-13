package views

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/tui/components"
	"strings"
)

type PreviewModel struct {
	Command   string
	Argv      []string
	Editing   bool
	EditValue string
	EditPos   int
	Copied    bool
	Width     int
	SelA      [2]int
	SelB      [2]int
	Selecting bool
}

func NewPreviewModel(command string, argv []string) PreviewModel {
	return PreviewModel{Command: command, Argv: argv}
}


func (m PreviewModel) Update(msg tea.Msg) (PreviewModel, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.Width = ws.Width
		return m, nil
	}
	if click, ok := msg.(tea.MouseClickMsg); ok {
		if click.Button == tea.MouseLeft && !m.Editing {
			m.SelA, m.SelB = [2]int{click.Y, click.X}, [2]int{click.Y, click.X}
			m.Selecting = true
			m.Copied = false
		}
		if click.Button == tea.MouseRight {
			if clip := clipboard.Paste(); clip != "" {
				return m, func() tea.Msg { return tea.PasteMsg{Content: clip} }
			}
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
		r1, _, r2, _ := normSel(m.SelA, m.SelB)
		text := ""
		if r1 == r2 && r1 == 4 {
			if m.Editing {
				text = m.EditValue
			} else {
				text = m.Command
			}
		} else {
			text = selectionText(m.content(), m.SelA, m.SelB)
		}
		if strings.TrimSpace(text) == "" {
			return m, nil
		}
		_ = clipboard.CopySelection(text)
		m.Copied = true
		return m, nil
	}
	if paste, ok := msg.(tea.PasteMsg); ok {
		if m.Editing {
			m.EditValue = m.EditValue[:m.EditPos] + paste.Content + m.EditValue[m.EditPos:]
			m.EditPos += len(paste.Content)
		}
		return m, nil
	}
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if m.Editing {
		switch keyMsg.String() {
		case "enter":
			m.Command = m.EditValue
			m.Argv = nil
			m.Editing = false
			m.EditValue = ""
			m.EditPos = 0
		case "esc":
			m.Editing = false
			m.EditValue = ""
			m.EditPos = 0
		case "left":
			if m.EditPos > 0 {
				m.EditPos--
			}
		case "right":
			if m.EditPos < len(m.EditValue) {
				m.EditPos++
			}
		case "backspace":
			if m.EditPos > 0 && len(m.EditValue) > 0 {
				m.EditValue = m.EditValue[:m.EditPos-1] + m.EditValue[m.EditPos:]
				m.EditPos--
			}
		default:
			if keyMsg.Key().Text != "" {
				r := []rune(keyMsg.Key().Text)[0]
				m.EditValue = m.EditValue[:m.EditPos] + string(r) + m.EditValue[m.EditPos:]
				m.EditPos++
			}
		}
		return m, nil
	}
	m.Copied = false
	m.SelA, m.SelB = [2]int{}, [2]int{}
	m.Selecting = false
	switch keyMsg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		return m, func() tea.Msg { return MsgBack{} }
	case "e":
		m.Editing = true
		m.EditValue = m.Command
		m.EditPos = len(m.EditValue)
	case "enter":
		cmd, argv := m.Command, m.Argv
		return m, func() tea.Msg { return MsgExecute{Command: cmd, Argv: argv} }
	case "y":
		if !m.Editing {
			_ = clipboard.Copy(m.Command)
			m.Copied = true
		}
		return m, nil
	}
	return m, nil
}
func (m PreviewModel) content() string {
	header := components.NewHeader("Preview", "Review your command").View().Content
	body := truncLine(components.PreviewCmdStyle.Render(m.Command), m.Width-2)
	hint := help.New().ShortHelpView([]key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "execute")),
		key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
		key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "keymaps")),
	})
	if m.Copied && !m.Editing {
		hint += components.CopiedStyle.Render(" \u2022 \u2713 copied")
	}
	if m.Editing {
		before := m.EditValue[:m.EditPos]
		after := m.EditValue[m.EditPos:]
		body = truncLine("["+before+components.EditBoxStyle.Render("_")+after+"]", m.Width-2)
		hint = "enter confirm \u2022 esc cancel"
	}
	return fmt.Sprintf("%s\n\n  %s\n\n  %s\n\n  %s", header, components.DimStyle.Render("Command to execute:"), body, components.DimStyle.Render(hint))
}

func (m PreviewModel) View() tea.View {
	return tea.NewView(applySelection(m.content(), m.SelA, m.SelB))
}
