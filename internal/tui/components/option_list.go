package components

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"fmt"
	"github.com/VarunSharma3520/unicli/internal/ir"
	"strconv"
	"strings"
)

type FieldType int

const (
	FieldArgString FieldType = iota
	FieldArgBool
	FieldOptBool
	FieldOptString
	FieldOptInteger
	FieldOptEnum
	FieldOptFile
	FieldOptPath
	FieldOptDirectory
	FieldOptDate
	FieldOptDuration
	FieldOptList
)

type OptionItem struct {
	HasDefault bool
	ID         string
	Label      string
	Type       FieldType
	Required   bool
	Choices    []ir.Choice
	ValueName  string
	BoolVal    bool
	StrVal     string
	IntVal     int
	EnumIdx    int
	Touched    bool
}

func NewOptionItemFromArg(arg ir.Argument) OptionItem {
	item := OptionItem{
		ID:        arg.ID,
		Label:     arg.Name,
		Required:  arg.Required,
		ValueName: arg.Name,
	}
	switch arg.Schema.Type {
	case "boolean":
		item.Type = FieldArgBool
		item.BoolVal = false
	default:
		item.Type = FieldArgString
		item.StrVal = ""
		if arg.Schema.Default != nil {
			item.StrVal = fmt.Sprintf("%v", arg.Schema.Default)
		}
	}
	if arg.Schema.Completion != nil {
		item.Label = arg.Name + " (" + arg.Schema.Completion.Type + ")"
	}
	return item
}

func NewOptionItemFromOpt(opt ir.Option) OptionItem {
	item := OptionItem{
		ID:        opt.ID,
		Label:     strings.Join(opt.Names, ", "),
		ValueName: opt.ValueName,
	}
	switch opt.Schema.Type {
	case "boolean":
		item.Type = FieldOptBool
		item.BoolVal = false
	case "integer":
		item.Type = FieldOptInteger
		item.IntVal = 0
		if opt.Schema.Default != nil {
			if v, ok := opt.Schema.Default.(float64); ok {
				item.IntVal = int(v)
				item.HasDefault = true
			}
		}
	case "enum":
		item.Type = FieldOptEnum
		item.Choices = opt.Schema.Choices
		item.EnumIdx = 0
		if opt.Schema.Default != nil {
			if dv, ok := opt.Schema.Default.(string); ok {
				for i, c := range opt.Schema.Choices {
					if c.Value == dv {
						item.EnumIdx = i
						item.HasDefault = true
						break
					}
				}
			}
		}
	default:
		item.Type = FieldOptString
		item.StrVal = ""
		if opt.Schema.Default != nil {
			item.StrVal = fmt.Sprintf("%v", opt.Schema.Default)
		}
	}
	return item
}

type OptionList struct {
	Items     []OptionItem
	ArgsCount int
	Cursor    int
	Editing   bool
	EditValue string
	EditPos   int
	Offset    int
	MaxRows   int
	Width     int
}

func NewOptionList(args []ir.Argument, opts []ir.Option) OptionList {
	var items []OptionItem
	for _, arg := range args {
		items = append(items, NewOptionItemFromArg(arg))
	}
	for _, opt := range opts {
		items = append(items, NewOptionItemFromOpt(opt))
	}
	return OptionList{
		Items:     items,
		ArgsCount: len(args),
		Cursor:    0,
		Editing:   false,
		EditValue: "",
		EditPos:   0,
	}
}

func (m OptionList) startEdit() OptionList {
	if m.Cursor < 0 || m.Cursor >= len(m.Items) {
		return m
	}
	item := &m.Items[m.Cursor]
	switch item.Type {
	case FieldArgBool, FieldOptBool:
		item.BoolVal = !item.BoolVal
	case FieldOptInteger:
		m.Editing = true
		m.EditValue = strconv.Itoa(item.IntVal)
		m.EditPos = len(m.EditValue)
	default:
		m.Editing = true
		m.EditValue = item.StrVal
		m.EditPos = len(m.EditValue)
	}
	return m
}

func (m OptionList) confirmEdit() OptionList {
	if m.Cursor < 0 || m.Cursor >= len(m.Items) {
		return m
	}
	item := &m.Items[m.Cursor]
	item.Touched = true
	switch item.Type {
	case FieldOptInteger:
		if v, err := strconv.Atoi(m.EditValue); err == nil {
			item.IntVal = v
		}
	default:
		item.StrVal = m.EditValue
	}
	m.Editing = false
	m.EditValue = ""
	m.EditPos = 0
	return m
}

func (m OptionList) cancelEdit() OptionList {
	m.Editing = false
	m.EditValue = ""
	m.EditPos = 0
	return m
}

func (m OptionList) InsertText(s string) OptionList {
	if !m.Editing {
		return m
	}
	m.EditValue = m.EditValue[:m.EditPos] + s + m.EditValue[m.EditPos:]
	m.EditPos += len(s)
	return m
}

func (m OptionList) Update(msg tea.Msg) (OptionList, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if m.Editing {
		switch keyMsg.String() {
		case "enter":
			return m.confirmEdit(), nil
		case "esc":
			return m.cancelEdit(), nil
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
		case "delete":
			if m.EditPos < len(m.EditValue) {
				m.EditValue = m.EditValue[:m.EditPos] + m.EditValue[m.EditPos+1:]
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

	switch keyMsg.String() {
	case "up", "k":
		if m.Cursor > 0 {
			m.Cursor--
		}
		m = m.EnsureVisible()
	case "down", "j":
		if m.Cursor < len(m.Items)-1 {
			m.Cursor++
		}
		m = m.EnsureVisible()
	case "tab", "right", "enter":
		return m.startEdit(), nil
	case " ", "space":
		if m.Cursor < len(m.Items) {
			item := &m.Items[m.Cursor]
			switch item.Type {
			case FieldArgBool, FieldOptBool:
				item.BoolVal = !item.BoolVal
				item.Touched = true
			case FieldOptEnum:
				if len(item.Choices) > 0 {
					item.EnumIdx = (item.EnumIdx + 1) % len(item.Choices)
					item.Touched = true
				}
			}
		}
	}
	return m, nil
}

func (m OptionList) Scroll(n int) OptionList {
	m.Cursor += n
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	if m.Cursor > len(m.Items)-1 {
		m.Cursor = len(m.Items) - 1
	}
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	return m.EnsureVisible()
}

func (m OptionList) SetCursor(i int) OptionList {
	m.Cursor = i
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	if m.Cursor > len(m.Items)-1 {
		m.Cursor = len(m.Items) - 1
	}
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	return m.EnsureVisible()
}

func (m OptionList) ItemAtLine(line int) int {
	_, _, mapping := m.renderLines()
	if line >= 0 && line < len(mapping) {
		return mapping[line]
	}
	return -1
}

func (m OptionList) Activate(i int) OptionList {
	m = m.SetCursor(i)
	if i < 0 || i >= len(m.Items) {
		return m
	}
	item := &m.Items[i]
	switch item.Type {
	case FieldArgBool, FieldOptBool:
		item.BoolVal = !item.BoolVal
		item.Touched = true
	case FieldOptEnum:
		if len(item.Choices) > 0 {
			item.EnumIdx = (item.EnumIdx + 1) % len(item.Choices)
			item.Touched = true
		}
	default:
		m = m.startEdit()
	}
	return m
}

func (m OptionList) EnsureVisible() OptionList {
	lines, cursorLine, _ := m.renderLines()
	total := len(lines)
	if m.MaxRows <= 0 || total <= m.MaxRows {
		m.Offset = 0
		return m
	}
	if cursorLine < m.Offset {
		m.Offset = cursorLine
	}
	if cursorLine >= m.Offset+m.MaxRows {
		m.Offset = cursorLine - m.MaxRows + 1
	}
	if maxOff := total - m.MaxRows; m.Offset > maxOff {
		m.Offset = maxOff
	}
	return m
}

func (m OptionList) View() tea.View {
	lines, _, _ := m.renderLines()
	if m.MaxRows > 0 && len(lines) > m.MaxRows {
		off := m.Offset
		if maxOff := len(lines) - m.MaxRows; off > maxOff {
			off = maxOff
		}
		if off < 0 {
			off = 0
		}
		lines = lines[off : off+m.MaxRows]
	}
	return tea.NewView(strings.Join(lines, "\n"))
}

func (m OptionList) renderLines() ([]string, int, []int) {
	width := m.Width
	if width <= 0 {
		width = 46
	}
	var lines []string
	var lineItems []int
	cursorLine := 0
	appendWrapped := func(text string, itemIndex int) {
		wrapped := strings.Split(lipgloss.NewStyle().Width(width).Render(text), "\n")
		if itemIndex == m.Cursor {
			cursorLine = len(lines)
		}
		for range wrapped {
			lineItems = append(lineItems, itemIndex)
		}
		lines = append(lines, wrapped...)
	}
	appendWrapped(PanelTitleStyle.Render("  Arguments:"), -1)
	for i, item := range m.Items {
		isArg := item.Type == FieldArgBool || item.Type == FieldArgString
		if !isArg {
			continue
		}
		cursor := " "
		focused := i == m.Cursor && !m.Editing
		if focused {
			cursor = CursorStyle.Render(">")
		}
		label := item.Label
		if focused {
			label = TitleStyle.Render(item.Label)
		}
		req := ""
		if item.Required {
			req = RequiredStyle.Render(" (required)")
		}
		appendWrapped(fmt.Sprintf("    %s %s%s%s", cursor, label, req, m.itemValueView(item, i)), i)
	}
	appendWrapped(PanelTitleStyle.Render("  Options:"), -1)
	for i, item := range m.Items {
		isArg := item.Type == FieldArgBool || item.Type == FieldArgString
		if isArg {
			continue
		}
		cursor := " "
		focused := i == m.Cursor && !m.Editing
		if focused {
			cursor = CursorStyle.Render(">")
		}
		label := item.Label
		if focused {
			label = TitleStyle.Render(item.Label)
		}
		appendWrapped(fmt.Sprintf("    %s %s%s", cursor, label, m.itemValueView(item, i)), i)
	}
	return lines, cursorLine, lineItems
}

func (m OptionList) itemValueView(item OptionItem, idx int) string {
	if m.Editing && idx == m.Cursor {
		before := m.EditValue[:m.EditPos]
		after := m.EditValue[m.EditPos:]
		return " [" + before + EditBoxStyle.Render("_") + after + "]"
	}
	switch item.Type {
	case FieldArgBool, FieldOptBool:
		if item.BoolVal {
			return BoolOnStyle.Render(" [x]")
		}
		return BoolOffStyle.Render(" [ ]")
	case FieldOptInteger:
		return ValueStyle.Render(fmt.Sprintf(" [%d]", item.IntVal))
	case FieldOptEnum:
		if len(item.Choices) > 0 {
			return ValueStyle.Render(" (" + item.Choices[item.EnumIdx].Value + ")")
		}
		return ""
	default:
		if item.StrVal != "" {
			return ValueStyle.Render(" [" + item.StrVal + "]")
		}
		if item.ValueName != "" {
			return DimStyle.Render(" [" + item.ValueName + "]")
		}
		return ""
	}
}
