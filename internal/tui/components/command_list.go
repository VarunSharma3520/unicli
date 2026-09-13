package components

import (
	tea "charm.land/bubbletea/v2"
	"github.com/VarunSharma3520/unicli/internal/ir"
	"strings"
)

type CommandEntry struct {
	Cmd   ir.Command
	Depth int
	Path  string
}

const ListWidth = 30

func PanelWidths(total int) (listW, detailW int) {
	if total <= 78 {
		return ListWidth, 46
	}
	listW = total * 35 / 100
	if listW < ListWidth {
		listW = ListWidth
	}
	return listW, total - listW
}

type CommandList struct {
	Entries  []CommandEntry
	Cursor   int
	Filtered []CommandEntry
	Search   string
	Offset   int
	MaxRows  int
	Width    int
}

func NewCommandList(root ir.Command) CommandList {
	entries := flattenCommands(root, 0, "")
	return CommandList{
		Entries:  entries,
		Cursor:   0,
		Filtered: entries,
		Search:   "",
	}
}

func flattenCommands(cmd ir.Command, depth int, path string) []CommandEntry {
	var entries []CommandEntry
	newPath := path
	if path == "" {
		newPath = cmd.Name
	} else {
		newPath = path + " > " + cmd.Name
	}
	entries = append(entries, CommandEntry{Cmd: cmd, Depth: depth, Path: newPath})
	for _, sub := range cmd.Commands {
		entries = append(entries, flattenCommands(sub, depth+1, newPath)...)
	}
	return entries
}

func (m CommandList) Update(msg tea.Msg) (CommandList, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch keyMsg.String() {
	case "up", "k":
		if m.Cursor > 0 {
			m.Cursor--
		}
	case "down", "j":
		if m.Cursor < len(m.Filtered)-1 {
			m.Cursor++
		}
	}
	return m.EnsureVisible(), nil
}

func (m CommandList) Scroll(n int) CommandList {
	m.Cursor += n
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	if m.Cursor > len(m.Filtered)-1 {
		m.Cursor = len(m.Filtered) - 1
	}
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	return m.EnsureVisible()
}

func (m CommandList) SetCursor(i int) CommandList {
	m.Cursor = i
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	if m.Cursor > len(m.Filtered)-1 {
		m.Cursor = len(m.Filtered) - 1
	}
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	return m.EnsureVisible()
}

func (m CommandList) EnsureVisible() CommandList {
	if m.MaxRows <= 0 || len(m.Filtered) <= m.MaxRows {
		m.Offset = 0
		return m
	}
	if m.Cursor < m.Offset {
		m.Offset = m.Cursor
	}
	if m.Cursor >= m.Offset+m.MaxRows {
		m.Offset = m.Cursor - m.MaxRows + 1
	}
	if maxOff := len(m.Filtered) - m.MaxRows; m.Offset > maxOff {
		m.Offset = maxOff
	}
	return m
}

func (m CommandList) View() tea.View {
	if len(m.Filtered) == 0 {
		return tea.NewView(DimStyle.Render("  (no matches - adjust search)"))
	}
	entries := m.Filtered
	start := 0
	if m.MaxRows > 0 && len(entries) > m.MaxRows {
		off := m.Offset
		if maxOff := len(entries) - m.MaxRows; off > maxOff {
			off = maxOff
		}
		if off < 0 {
			off = 0
		}
		start = off
		entries = entries[start : start+m.MaxRows]
	}
	var sb strings.Builder
	for i, entry := range entries {
		idx := start + i
		selected := idx == m.Cursor
		marker := " "
		if selected {
			marker = CursorStyle.Render(">")
		}
		indent := strings.Repeat("  ", entry.Depth)
		row := "  " + marker + " " + indent + entry.Cmd.Name
		if entry.Cmd.Description != "" {
			row += DimStyle.Render(" - " + entry.Cmd.Description)
		}
		w := m.Width
		if w <= 0 {
			w = ListWidth
		}
		row = FitCell(row, w)
		if selected {
			row = SelectedStyle.Render(row)
		}
		sb.WriteString(row)
		if i < len(entries)-1 {
			sb.WriteString("\n")
		}
	}
	return tea.NewView(sb.String())
}

func (m *CommandList) SetSearch(query string) {
	m.Search = query
	if query == "" {
		m.Filtered = m.Entries
		m.Cursor = 0
		return
	}
	var result []CommandEntry
	lower := strings.ToLower(query)
	for _, e := range m.Entries {
		if strings.Contains(strings.ToLower(e.Path), lower) || strings.Contains(strings.ToLower(e.Cmd.Name), lower) {
			result = append(result, e)
		}
	}
	m.Filtered = result
	m.Cursor = 0
	m.Offset = 0
}

func (m CommandList) Selected() *CommandEntry {
	if len(m.Filtered) == 0 {
		return nil
	}
	return &m.Filtered[m.Cursor]
}
