package views

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/registry"
	"github.com/VarunSharma3520/unicli/internal/tui/components"
)

// SelectModel is the CLI picker: choose which registry CLI to run.
type SelectModel struct {
	Packages []registry.Package
	cursor   int
	Err      string
	Width    int
	Height   int
	SelA     [2]int
	SelB     [2]int
	Selecting bool
	Copied   bool
}

func NewSelectModel(pkgs []registry.Package) SelectModel {
	return SelectModel{Packages: pkgs}
}

func (m SelectModel) menuTop() int {
	return 2
}

func (m SelectModel) activate() (SelectModel, tea.Cmd) {
	if m.cursor < 0 || m.cursor >= len(m.Packages) {
		return m, nil
	}
	p := m.Packages[m.cursor]
	if !p.Available {
		m.Err = p.Name + " is listed but not installed in this registry"
		return m, nil
	}
	m.Err = ""
	return m, func() tea.Msg { return MsgLoadCLI{Name: p.Name} }
}

func (m SelectModel) content() string {
	s := components.NewHeader("unicli", "choose a CLI").View().Content + "\n\n"
	for i, p := range m.Packages {
		row := p.Name
		if p.Description != "" {
			row += " - " + p.Description
		}
		if !p.Available {
			row += " (not installed)"
		}
		if i == m.cursor {
			s += components.SelectedStyle.Render("  > " + row) + "\n"
		} else if !p.Available {
			s += components.DimStyle.Render("    " + row) + "\n"
		} else {
			s += "    " + row + "\n"
		}
	}
	if m.Err != "" {
		s += components.ErrStyle.Render("! " + m.Err) + "\n"
	}
	if m.Copied {
		s += components.CopiedStyle.Render("  copied") + "\n"
	}
	s += "\n" + components.DimStyle.Render(selectHelp())
	return s
}

func (m SelectModel) View() tea.View {
	return tea.NewView(applySelection(m.content(), m.SelA, m.SelB))
}

func selectHelp() string {
	return help.New().ShortHelpView([]key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
		key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "keymaps")),
	})
}

func (m SelectModel) Update(msg tea.Msg) (SelectModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width, m.Height = msg.Width, msg.Height
		return m, nil
	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		m.Selecting = true
		m.SelA = [2]int{msg.X, msg.Y}
		m.SelB = m.SelA
		i := msg.Y - m.menuTop()
		if i >= 0 && i < len(m.Packages) {
			m.cursor = i
			m.Err = ""
		}
		return m, nil
	case tea.MouseMotionMsg:
		if m.Selecting {
			m.SelB = [2]int{msg.X, msg.Y}
		}
		return m, nil
	case tea.MouseReleaseMsg:
		if !m.Selecting {
			return m, nil
		}
		m.Selecting = false
		content := m.content()
		if txt := selectionText(content, m.SelA, m.SelB); txt != "" {
			clipboard.CopySelection(txt)
			m.Copied = true
			m.SelA, m.SelB = [2]int{}, [2]int{}
			return m, nil
		}
		ey := msg.Y
		m.SelA, m.SelB = [2]int{}, [2]int{}
		i := ey - m.menuTop()
		if i >= 0 && i < len(m.Packages) && msg.Button == tea.MouseLeft {
			m.cursor = i
			return m.activate()
		}
		return m, nil
	case tea.KeyMsg:
		m.Copied = false
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.Packages)-1 {
				m.cursor++
			}
		case "enter":
			return m.activate()
		case "esc":
			return m, func() tea.Msg { return MsgHome{} }
		}
	}
	return m, nil
}

