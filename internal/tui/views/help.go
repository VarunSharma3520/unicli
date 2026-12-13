package views

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/tui/components"
)

type HelpEntry struct {
	Screen string
	Keys   string
	Desc   string
}

func helpEntries() []HelpEntry {
	return []HelpEntry{
		{"Global", "q", "Quit (not while typing)"},
		{"Global", "ctrl+c", "Quit immediately"},
		{"Global", "h / \u2190", "Back"},
		{"Global", "?", "This keymap overlay"},
		{"Global", "click", "Select item"},
		{"Global", "double-click", "Run command"},
		{"Global", "wheel", "Scroll list / output"},
		{"Global", "drag", "Select + copy text"},
		{"Global", "right-click", "Paste into inputs"},
		{"Home", "\u2191\u2193 / j k", "Navigate"},
		{"Home", "1 - 5", "Jump to item"},
		{"Home", "enter / click", "Open"},
		{"Commands", "\u2191\u2193 / j k", "Navigate commands"},
		{"Commands", "left / right", "Move between commands and arguments"},
		{"Commands", "enter", "Select command / edit argument"},
		{"Commands", "r / e", "Run command"},
		{"Commands", "p", "Preview command"},
		{"Commands", "y", "Copy command"},
		{"Commands", "/", "Search commands"},
		{"Commands", "esc", "Back to picker"},
		{"Arguments", "\u2191\u2193 / j k", "Navigate fields"},
		{"Arguments", "enter / \u2192", "Edit field"},
		{"Arguments", "space", "Toggle checkbox / cycle option"},
		{"Arguments", "typing", "Edit text"},
		{"Arguments", "enter", "Confirm edit"},
		{"Arguments", "esc", "Cancel edit"},
		{"Preview", "enter", "Run command"},
		{"Preview", "e", "Edit command text"},
		{"Preview", "y", "Copy command"},
		{"Preview", "esc", "Back"},
		{"Result", "r", "Run command again"},
		{"Result", "x", "Cancel running command"},
		{"Result", "y", "Copy output"},
		{"Result", "enter / esc", "Back"},
		{"Configure", "\u2191\u2193 / j k", "Navigate variables"},
		{"Configure", "enter", "Edit / confirm"},
		{"Configure", "y", "Copy value"},
		{"Configure", "esc", "Cancel edit"},
		{"Settings", "up/down / j k", "Navigate rows"},
		{"Settings", "space / enter", "Change setting"},
		{"Settings", "click", "Select row"},
		{"Settings", "esc", "Back"},
	}
}

type HelpModel struct {
	Cursor    int
	Offset    int
	Width     int
	Height    int
	Filter    string
	Filtering bool
	SelA      [2]int
	SelB      [2]int
	Selecting bool
	Copied    bool
}

func NewHelpModel() HelpModel { return HelpModel{} }

func (m HelpModel) Filtered() []HelpEntry {
	if m.Filter == "" {
		return helpEntries()
	}
	f := strings.ToLower(m.Filter)
	var out []HelpEntry
	for _, e := range helpEntries() {
		if strings.Contains(strings.ToLower(e.Screen+" "+e.Keys+" "+e.Desc), f) {
			out = append(out, e)
		}
	}
	return out
}

type helpRow struct {
	isHead bool
	title  string
	entry  HelpEntry
	idx    int
}

func (m HelpModel) rows() []helpRow {
	entries := m.Filtered()
	var rows []helpRow
	if m.Filter == "" {
		last := ""
		for i, e := range entries {
			if e.Screen != last {
				rows = append(rows, helpRow{isHead: true, title: e.Screen})
				last = e.Screen
			}
			rows = append(rows, helpRow{entry: e, idx: i})
		}
		return rows
	}
	for i, e := range entries {
		rows = append(rows, helpRow{entry: e, idx: i})
	}
	return rows
}

func (m HelpModel) maxRows() int {
	h := m.Height
	if h <= 0 {
		h = 24
	}
	if h-8 < 3 {
		return 3
	}
	return h - 8
}

func (m HelpModel) ensureVisible() HelpModel {
	rows := m.rows()
	line := 0
	for i, r := range rows {
		if !r.isHead && r.idx == m.Cursor {
			line = i
			break
		}
	}
	mr := m.maxRows()
	if line < m.Offset {
		m.Offset = line
	}
	if line >= m.Offset+mr {
		m.Offset = line - mr + 1
	}
	if m.Offset < 0 {
		m.Offset = 0
	}
	return m
}

func (m HelpModel) Update(msg tea.Msg) (HelpModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width, m.Height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		if m.Filtering {
			switch msg.String() {
			case "enter":
				m.Filtering = false
				m.Cursor, m.Offset = 0, 0
				return m, nil
			case "esc":
				m.Filtering = false
				m.Filter = ""
				m.Cursor, m.Offset = 0, 0
				return m, nil
			case "backspace":
				if len(m.Filter) > 0 {
					m.Filter = m.Filter[:len(m.Filter)-1]
					m.Cursor, m.Offset = 0, 0
				}
				return m, nil
			default:
				if t := msg.Key().Text; t != "" {
					m.Filter += t
					m.Cursor, m.Offset = 0, 0
				}
				return m, nil
			}
		}
		switch msg.String() {
		case "up", "k":
			if m.Cursor > 0 {
				m.Cursor--
			}
			m = m.ensureVisible()
		case "down", "j":
			if m.Cursor < len(m.Filtered())-1 {
				m.Cursor++
			}
			m = m.ensureVisible()
		case "/":
			m.Filtering = true
		}
		return m, nil
	case tea.MouseWheelMsg:
		d := 3
		if msg.Button == tea.MouseWheelUp {
			d = -3
		}
		m.Cursor += d
		if m.Cursor < 0 {
			m.Cursor = 0
		}
		if m.Cursor > len(m.Filtered())-1 {
			m.Cursor = len(m.Filtered()) - 1
		}
		if m.Cursor < 0 {
			m.Cursor = 0
		}
		m = m.ensureVisible()
		return m, nil
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			m.SelA, m.SelB = [2]int{msg.Y, msg.X}, [2]int{msg.Y, msg.X}
			m.Selecting = true
			m.Copied = false
		}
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
	}
	return m, nil
}

func (m HelpModel) content() string {
	header := components.NewHeader("Keymaps", "every shortcut \u2014 / to search").View().Content
	filter := "  / " + m.Filter
	if m.Filtering {
		filter += components.EditBoxStyle.Render("_")
	} else if m.Filter == "" {
		filter = components.DimStyle.Render("  / type to filter")
	}
	var sb strings.Builder
	sb.WriteString(header + "\n\n" + filter + "\n\n")
	rows := m.rows()
	end := m.Offset + m.maxRows()
	if end > len(rows) {
		end = len(rows)
	}
	if m.Offset > len(rows) {
		m.Offset = 0
	}
	for _, r := range rows[m.Offset:end] {
		if r.isHead {
			sb.WriteString(components.PanelTitleStyle.Render("  "+r.title) + "\n")
			continue
		}
		marker := " "
		if r.idx == m.Cursor {
			marker = components.CursorStyle.Render(">")
		}
		sb.WriteString(fmt.Sprintf("  %s %-22s %s\n", marker, components.ValueStyle.Render(r.entry.Keys), r.entry.Desc))
	}
	hint := help.New().ShortHelpView([]key.Binding{
		key.NewBinding(key.WithKeys("up", "down", "j", "k"), key.WithHelp("\u2191\u2193/jk", "navigate")),
		key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "close")),
	})
	if m.Copied {
		hint += components.CopiedStyle.Render(" \u2022 \u2713 copied")
	}
	sb.WriteString("\n  " + components.DimStyle.Render(hint))
	return sb.String()
}

func (m HelpModel) View() tea.View {
	return tea.NewView(applySelection(m.content(), m.SelA, m.SelB))
}
