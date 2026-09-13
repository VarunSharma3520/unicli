package components

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type Search struct {
	Query     string
	Active    bool
	Input     textinput.Model
}

func NewSearch() Search {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "filter commands..."
	st := ti.Styles()
	st.Focused.Prompt = CursorStyle
	st.Focused.Text = PreviewCmdStyle
	st.Focused.Placeholder = DimStyle
	ti.SetStyles(st)
	return Search{Input: ti}
}

func (m *Search) sync() {
	m.Query = m.Input.Value()
}

func (m Search) Update(msg tea.Msg) (Search, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch keyMsg.String() {
	case "/":
		if !m.Active {
			m.Active = true
			m.Input.SetValue(m.Query)
			m.Input.CursorEnd()
			cmd := m.Input.Focus()
			m.sync()
			return m, cmd
		}
	case "enter":
		if m.Active {
			m.Active = false
			m.Input.Blur()
			m.sync()
		}
		return m, nil
	case "esc":
		m.Active = false
		m.Input.SetValue("")
		m.Input.Blur()
		m.sync()
		return m, nil
	}
	if m.Active {
		var cmd tea.Cmd
		im, icmd := m.Input.Update(msg)
		m.Input = im
		cmd = icmd
		m.sync()
		return m, cmd
	}
	return m, nil
}

func (m Search) InsertText(s string) Search {
	v := []rune(m.Input.Value())
	pos := m.Input.Position()
	if pos < 0 {
		pos = 0
	}
	if pos > len(v) {
		pos = len(v)
	}
	nr := append(append(append([]rune{}, v[:pos]...), []rune(s)...), v[pos:]...)
	m.Input.SetValue(string(nr))
	m.Input.SetCursor(pos + len([]rune(s)))
	m.sync()
	return m
}

func (m Search) View() tea.View {
	if m.Active {
		return tea.NewView(m.Input.View())
	}
	if m.Query != "" {
		return tea.NewView("Filter: " + DimStyle.Render(m.Query))
	}
	return tea.NewView(DimStyle.Render("Search: (/ to search)"))
}
