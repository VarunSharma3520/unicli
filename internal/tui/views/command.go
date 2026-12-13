package views

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"fmt"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/ir"
	"github.com/VarunSharma3520/unicli/internal/tui/components"
	"strconv"
	"strings"
)

type CommandModel struct {
	IR           *ir.IR
	Copied       bool
	CmdList      components.CommandList
	OptList      components.OptionList
	Search       components.Search
	Focus        string
	Height       int
	Preview      string
	PreviewArgv  []string
	ValidErr     string
	Width        int
	Selected     *ir.Command
	SelectedPath []string
	Confirm      bool
	lastClickIdx int
	SelA         [2]int
	SelB         [2]int
	Selecting    bool
}

func (m CommandModel) listW() int {
	if m.Width > 0 && m.Width < 100 {
		return max(1, m.Width-4)
	}
	lw, _ := components.PanelWidths(m.Width - 2)
	return lw
}

func (m CommandModel) detailW() int {
	if m.Width > 0 && m.Width < 100 {
		return max(1, m.Width-4)
	}
	_, dw := components.PanelWidths(m.Width - 2)
	return dw
}

func (m CommandModel) singlePanel() bool { return m.Width > 0 && m.Width < 100 }

func (m CommandModel) leftRowCount() int {
	n := len(m.CmdList.Filtered)
	if rows := m.commandRows(); n > rows {
		n = rows
	}
	if n == 0 {
		n = 1
	}
	return n
}

func NewCommandModel(ir *ir.IR) CommandModel {
	return CommandModel{
		IR:           ir,
		CmdList:      components.NewCommandList(*ir.Root),
		OptList:      components.NewOptionList(nil, nil),
		Search:       components.NewSearch(),
		lastClickIdx: -1,
		Focus:        "commands",
		Preview:      ir.Name,
		Selected:     ir.Root,
	}
}

func flagName(opt ir.Option) string {
	best := ""
	for _, n := range opt.Names {
		if len(n) > 2 && n[:2] == "--" && len(n) > len(best) {
			best = n
		}
	}
	if best != "" {
		return best
	}
	if len(opt.Names) > 0 {
		return opt.Names[0]
	}
	return ""
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	bare := true
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			r == '_' || r == '-' || r == '.' || r == '/' || r == ':' || r == '=') {
			bare = false
			break
		}
	}
	if bare {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func findItem(items []components.OptionItem, id string) (components.OptionItem, bool) {
	for _, it := range items {
		if it.ID == id {
			return it, true
		}
	}
	return components.OptionItem{}, false
}

func (m CommandModel) selectEntry(entry *components.CommandEntry) CommandModel {
	m.Selected = &entry.Cmd
	m.OptList = components.NewOptionList(entry.Cmd.Arguments, entry.Cmd.Options)
	m.OptList.MaxRows = m.commandRows()
	m.OptList = m.OptList.EnsureVisible()
	var path []string
	for _, p := range strings.Split(entry.Path, " > ") {
		if p != "" && p != m.IR.Name {
			path = append(path, p)
		}
	}
	m.SelectedPath = path
	m.updatePreview()
	return m
}

func splitArgValues(s string) []string {
	var out []string
	var cur strings.Builder
	inQuote := false
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		switch {
		case r == '"':
			inQuote = !inQuote
		case !inQuote && (r == ' ' || r == '\t'):
			flush()
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return out
}

func (m CommandModel) buildCommand() (argv []string, display string, verr string) {
	sel, path, items := m.Selected, m.SelectedPath, m.OptList.Items
	if m.Focus == "commands" {
		if entry := m.CmdList.Selected(); entry != nil && (sel == nil || entry.Cmd.ID != sel.ID) {
			sel = &entry.Cmd
			path = nil
			for _, p := range strings.Split(entry.Path, " > ") {
				if p != "" && p != m.IR.Name {
					path = append(path, p)
				}
			}
			items = components.NewOptionList(entry.Cmd.Arguments, entry.Cmd.Options).Items
		}
	}
	argv = []string{}
	argv = append(argv, path...)
	if sel == nil {
		return argv, m.IR.Name, ""
	}
	for _, arg := range sel.Arguments {
		item, ok := findItem(items, arg.ID)
		if !ok {
			continue
		}
		if item.Type == components.FieldArgBool {
			if item.BoolVal {
				argv = append(argv, "true")
			}
			continue
		}
		var vals []string
		if arg.Repeated {
			vals = splitArgValues(item.StrVal)
		} else if item.StrVal != "" {
			vals = []string{item.StrVal}
		} else if arg.Schema.Default != nil {
			vals = []string{fmt.Sprintf("%v", arg.Schema.Default)}
		}
		if len(vals) == 0 && arg.Required {
			verr = "missing required argument <" + arg.Name + ">"
			argv = append(argv, "<"+arg.Name+">")
			continue
		}
		argv = append(argv, vals...)
	}
	for _, opt := range sel.Options {
		item, ok := findItem(items, opt.ID)
		if !ok {
			continue
		}
		flag := flagName(opt)
		if flag == "" {
			continue
		}
		switch item.Type {
		case components.FieldOptBool:
			if item.BoolVal {
				argv = append(argv, flag)
			}
		case components.FieldOptInteger:
			if item.Touched || item.HasDefault {
				argv = append(argv, flag, strconv.Itoa(item.IntVal))
			}
		case components.FieldOptEnum:
			if (item.Touched || item.HasDefault) && len(item.Choices) > 0 {
				argv = append(argv, flag, item.Choices[item.EnumIdx].Value)
			}
		default:
			if item.StrVal != "" {
				argv = append(argv, flag, item.StrVal)
			}
		}
	}
	parts := []string{m.IR.Name}
	for _, a := range argv {
		if len(a) > 2 && a[0] == '<' && a[len(a)-1] == '>' {
			parts = append(parts, a)
		} else {
			parts = append(parts, shellQuote(a))
		}
	}
	return argv, strings.Join(parts, " "), verr
}

func (m CommandModel) Update(msg tea.Msg) (CommandModel, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.Height = ws.Height
		m.Width = ws.Width
		m.CmdList.MaxRows = m.commandRows()
		m.CmdList.Width = m.listW()
		m.CmdList = m.CmdList.EnsureVisible()
		m.OptList.MaxRows = m.commandRows()
		m.OptList.Width = m.detailW()
		m.OptList = m.OptList.EnsureVisible()
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.PasteMsg:
		if m.Search.Active {
			m.Search = m.Search.InsertText(msg.Content)
			m.CmdList.SetSearch(m.Search.Query)
		}
		if m.OptList.Editing {
			m.OptList = m.OptList.InsertText(msg.Content)
		}
		m.updatePreview()
		return m, nil
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseRight {
			if clip := clipboard.Paste(); clip != "" {
				return m, func() tea.Msg { return tea.PasteMsg{Content: clip} }
			}
			return m, nil
		}
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		if m.Search.Active || m.OptList.Editing {
			return m, nil
		}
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
			x, y := msg.X, msg.Y
			if m.Search.Active || m.OptList.Editing {
				return m, nil
			}
			n := m.leftRowCount()
			if y == 2 {
				if x < m.listW() {
					m.Focus = "commands"
				} else if x >= m.listW()+2 {
					if entry := m.CmdList.Selected(); entry != nil {
						m = m.selectEntry(entry)
					}
					m.Focus = "details"
				}
				return m, nil
			}
			if y < 3 || y >= 3+n {
				return m, nil
			}
			row := y - 3
			if x < m.listW()+2 {
				idx := m.CmdList.Offset + row
				if idx < 0 || idx >= len(m.CmdList.Filtered) {
					return m, nil
				}
				if idx == m.lastClickIdx {
					m.CmdList = m.CmdList.SetCursor(idx)
					if entry := m.CmdList.Selected(); entry != nil {
						m = m.selectEntry(entry)
					}
					m.Focus = "commands"
					m.updatePreview()
					if m.ValidErr != "" {
						return m, nil
					}
					preview, argv := m.Preview, m.PreviewArgv
					if m.Confirm {
						return m, func() tea.Msg { return MsgPreview{Command: preview, Argv: argv} }
					}
					return m, func() tea.Msg { return MsgExecute{Command: preview, Argv: argv} }
				}
				m.lastClickIdx = idx
				m.CmdList = m.CmdList.SetCursor(idx)
				if entry := m.CmdList.Selected(); entry != nil {
					m = m.selectEntry(entry)
				}
				// A single click selects the command and opens its arguments
				// panel, so keyboard users can immediately move/edit the fields.
				m.Focus = "details"
				m.updatePreview()
				return m, nil
			}
			if x >= m.listW()+2 {
				if entry := m.CmdList.Selected(); entry != nil {
					m = m.selectEntry(entry)
				}
				m.Focus = "details"
				ii := m.OptList.ItemAtLine(m.OptList.Offset + row)
				if ii >= 0 {
					m.OptList = m.OptList.Activate(ii)
				}
				m.updatePreview()
				return m, nil
			}
			return m, nil
		}
		m.updatePreview()
		r1, c1, r2, c2 := normSel(m.SelA, m.SelB)
		n := m.leftRowCount()
		text := ""
		switch {
		case r1 == r2 && r1 >= n+4 && r1 <= n+6:
			text = m.Preview
		case r1 == r2 && c1 < m.listW()+2 && c2 < m.listW()+2 && r1 >= 3 && r1 < 3+n:
			if idx := m.CmdList.Offset + (r1 - 3); idx >= 0 && idx < len(m.CmdList.Filtered) {
				text = m.CmdList.Filtered[idx].Path
			}
		default:
			text = selectionText(m.content(), m.SelA, m.SelB)
		}
		if strings.TrimSpace(text) == "" {
			return m, nil
		}
		_ = clipboard.CopySelection(text)
		m.Copied = true
		return m, nil
	case tea.MouseWheelMsg:
		if msg.Button == tea.MouseWheelUp || msg.Button == tea.MouseWheelDown {
			n := 3
			if msg.Button == tea.MouseWheelUp {
				n = -3
			}
			nrows := m.leftRowCount()
			if msg.Y >= 3 && msg.X < m.listW()+2 {
				m.CmdList = m.CmdList.Scroll(n)
			} else if msg.Y >= 3 && msg.Y < 3+nrows && msg.X >= m.listW()+2 {
				m.OptList = m.OptList.Scroll(n)
			} else {
				return m, nil
			}
			m.updatePreview()
		}
		return m, nil
	case tea.KeyMsg:
		m.Copied = false
		m.SelA, m.SelB = [2]int{}, [2]int{}
		m.Selecting = false
		if m.Search.Active {
			var searchCmd tea.Cmd
			m.Search, searchCmd = m.Search.Update(msg)
			_ = searchCmd
			m.CmdList.SetSearch(m.Search.Query)
			if m.Selected != nil {
				for i := range m.CmdList.Filtered {
					if m.CmdList.Filtered[i].Cmd.ID == m.Selected.ID {
						m.Selected = &m.CmdList.Filtered[i].Cmd
						break
					}
				}
			}
			m.updatePreview()
			return m, nil
		}
		if m.OptList.Editing && m.Focus == "details" {
			var cmd tea.Cmd
			m.OptList, cmd = m.OptList.Update(msg)
			_ = cmd
			m.updatePreview()
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			return m, func() tea.Msg { return MsgHome{} }
		case "right":
			if len(m.CmdList.Filtered) == 0 {
				return m, nil
			}
			if m.Focus == "commands" {
				if entry := m.CmdList.Selected(); entry != nil {
					m = m.selectEntry(entry)
				}
				m.Focus = "details"
			}
			return m, nil
		case "left":
			if m.Focus == "details" {
				m.Focus = "commands"
				return m, nil
			}
		case "y":
			if !m.Search.Active && !m.OptList.Editing {
				_ = clipboard.Copy(m.Preview)
				m.Copied = true
				return m, nil
			}
		case "p":
			if len(m.CmdList.Filtered) == 0 {
				return m, nil
			}
			argv := m.PreviewArgv
			if m.ValidErr != "" {
				argv = nil
			}
			preview := m.Preview
			return m, func() tea.Msg { return MsgPreview{Command: preview, Argv: argv} }
		case "enter":
			if len(m.CmdList.Filtered) == 0 {
				return m, nil
			}
			if m.Focus == "commands" {
				if entry := m.CmdList.Selected(); entry != nil {
					m = m.selectEntry(entry)
				}
				m.Focus = "details"
				return m, nil
			}
			// In the details panel Enter edits or toggles the focused field.
		default:
			if msg.String() == "e" || msg.String() == "r" {
				return m.runSelected()
			}
		}
		if m.Focus == "details" {
			var cmd tea.Cmd
			m.OptList, cmd = m.OptList.Update(msg)
			_ = cmd
			m.updatePreview()
			return m, nil
		}
	}

	switch m.Focus {
	case "commands":
		var cmd tea.Cmd
		m.CmdList, cmd = m.CmdList.Update(msg)
		_ = cmd
	case "details":
		var cmd tea.Cmd
		m.OptList, cmd = m.OptList.Update(msg)
		_ = cmd
	}

	if key, ok := msg.(tea.KeyMsg); ok && (m.Search.Active || key.String() == "/") {
		var searchCmd tea.Cmd
		m.Search, searchCmd = m.Search.Update(msg)
		_ = searchCmd
		m.CmdList.SetSearch(m.Search.Query)
		if m.Selected != nil {
			for i := range m.CmdList.Filtered {
				if m.CmdList.Filtered[i].Cmd.ID == m.Selected.ID {
					m.Selected = &m.CmdList.Filtered[i].Cmd
					break
				}
			}
		}
	}

	m.updatePreview()
	return m, nil
}

func (m CommandModel) runSelected() (CommandModel, tea.Cmd) {
	if len(m.CmdList.Filtered) == 0 {
		return m, nil
	}
	if m.Focus == "commands" {
		if entry := m.CmdList.Selected(); entry != nil {
			m = m.selectEntry(entry)
		}
	}
	m.updatePreview()
	if m.ValidErr != "" {
		return m, nil
	}
	preview, argv := m.Preview, m.PreviewArgv
	if m.Confirm {
		return m, func() tea.Msg { return MsgPreview{Command: preview, Argv: argv} }
	}
	return m, func() tea.Msg { return MsgExecute{Command: preview, Argv: argv} }
}

func (m *CommandModel) updatePreview() {
	argv, display, verr := m.buildCommand()
	m.PreviewArgv = argv
	m.Preview = display
	m.ValidErr = verr
}

func (m CommandModel) commandRows() int {
	h := m.Height
	if h <= 0 {
		h = 24
	}
	r := h - 9
	if m.Search.Active || m.Search.Query != "" {
		r -= 2
	}
	if m.ValidErr != "" {
		r -= 1
	}
	if r < 1 {
		r = 1
	}
	return r
}

func sideBySide(left, right string, leftW, rightW int, focusLeft bool, leftTitle, rightTitle string) string {
	lLines := strings.Split(left, "\n")
	rLines := strings.Split(right, "\n")
	if len(rLines) > len(lLines) {
		rLines = rLines[:len(lLines)]
	}
	n := len(lLines)
	var sb strings.Builder
	if focusLeft {
		leftTitle = components.PanelTitleStyle.Render(leftTitle)
		rightTitle = components.PanelIdleStyle.Render(rightTitle)
	} else {
		leftTitle = components.PanelIdleStyle.Render(leftTitle)
		rightTitle = components.PanelTitleStyle.Render(rightTitle)
	}
	sb.WriteString(components.FitCell(leftTitle, leftW) + "  " + components.FitCell(rightTitle, rightW) + "\n")
	for i := 0; i < n; i++ {
		l, r := "", ""
		if i < len(lLines) {
			l = lLines[i]
		}
		if i < len(rLines) {
			r = rLines[i]
		}
		sb.WriteString(components.FitCell(l, leftW) + "  " + components.FitCell(r, rightW) + "\n")
	}
	return sb.String()
}

func commandHelp() string {
	h := help.New().ShortHelpView([]key.Binding{
		key.NewBinding(key.WithKeys("left", "right"), key.WithHelp("←/→", "switch panel")),
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select / edit")),
		key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "run")),
		key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "keymaps")),
	})
	return h
}

func previewBox(line string, width int) string {
	w := lipgloss.Width(line)
	maxW := width - 8
	if width <= 0 {
		maxW = 120
	}
	if maxW < 20 {
		maxW = 20
	}
	if w > maxW {
		line = components.FitCell(line, maxW)
		w = maxW
	}
	top := "\u256d" + strings.Repeat("\u2500", w+2) + "\u256e"
	mid := "\u2502 " + components.FitCell(line, w) + " \u2502"
	bot := "\u2570" + strings.Repeat("\u2500", w+2) + "\u256f"
	return "  " + top + "\n  " + mid + "\n  " + bot
}

func visualLines(s string, width int) int {
	n := 0
	for _, ln := range strings.Split(s, "\n") {
		n++
		if width > 0 {
			if extra := (len([]rune(stripANSI(ln))) - 1) / width; extra > 0 {
				n += extra
			}
		}
	}
	return n
}

func (m CommandModel) content() string {
	header := components.NewHeader(m.IR.Name, m.IR.Description).View().Content
	crumbPath := append([]string{m.IR.Name}, m.SelectedPath...)
	crumb := truncLine(components.DimStyle.Render(strings.Join(crumbPath, " > ")), m.Width)
	description := ""
	if m.Selected != nil && len(m.SelectedPath) > 0 && m.Selected.Description != "" {
		w := m.Width - 4
		if w < 1 {
			w = m.detailW()
		}
		description = lipgloss.NewStyle().Width(w).Render(components.DimStyle.Render(m.Selected.Description))
	}
	line := components.PreviewCmdStyle.Render(m.Preview)
	if m.Focus == "commands" {
		line = components.CursorStyle.Render("> ") + line
	} else {
		line = "  " + line
	}
	if m.Copied {
		line += components.CopiedStyle.Render("  \u2713 copied")
	}
	preview := previewBox(line, m.Width)
	helpText := components.DimStyle.Render(commandHelp())
	searchLine := ""
	if m.Search.Active || m.Search.Query != "" {
		searchLine = m.Search.View().Content + "\n\n"
	}
	errLine := ""
	if m.ValidErr != "" {
		errLine = components.ErrStyle.Render("! "+m.ValidErr) + "\n"
	}
	top := header + "\n" + crumb + "\n"
	if description != "" {
		top += description + "\n"
	}
	tail := "\n" + preview + "\n\n" + searchLine + errLine + helpText
	h := m.Height
	if h <= 0 {
		h = 24
	}
	rows := h - 9
	if searchLine != "" {
		rows -= 2
	}
	if errLine != "" {
		rows -= 1
	}
	if rows < 1 {
		rows = 1
	}
	body := ""
	m.CmdList.Width = m.listW()
	m.OptList.Width = m.detailW()
	for {
		m.CmdList.MaxRows = rows
		m.OptList.MaxRows = rows
		m.CmdList = m.CmdList.EnsureVisible()
		m.OptList = m.OptList.EnsureVisible()
		total := len(m.CmdList.Filtered)
		shown := rows
		if total < shown {
			shown = total
		}
		leftTitle := fmt.Sprintf("Commands (%d)", total)
		if total > shown {
			hi := m.CmdList.Offset + shown
			if hi > total {
				hi = total
			}
			leftTitle += fmt.Sprintf(" %d-%d", m.CmdList.Offset+1, hi)
		}
		rightTitle := fmt.Sprintf("Details (%d)", len(m.OptList.Items))
		if m.Focus == "commands" {
			rightTitle = "\u2192 " + rightTitle
		} else {
			leftTitle = "\u2190 " + leftTitle
		}
		if m.singlePanel() {
			if m.Focus == "commands" {
				body = components.PanelTitleStyle.Render(leftTitle) + "\n" + m.CmdList.View().Content
			} else {
				body = components.PanelTitleStyle.Render(rightTitle) + "\n" + m.OptList.View().Content
			}
		} else {
			body = sideBySide(m.CmdList.View().Content, m.OptList.View().Content, m.listW(), m.detailW(), m.Focus == "commands", leftTitle, rightTitle)
		}
		body = truncLines(body, m.Width)
		if visualLines(top+body+tail, m.Width) <= h || rows <= 1 {
			break
		}
		rows--
	}
	return top + body + tail
}

func (m CommandModel) View() tea.View {
	return tea.NewView(applySelection(m.content(), m.SelA, m.SelB))
}
