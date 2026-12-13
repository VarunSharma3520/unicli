package views

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/tui/components"
	"strings"
)

type HomeModel struct {
	cursor    int
	items     []string
	CLIName   string
	LastCLI   string
	Width     int
	Height    int
	SelA      [2]int
	SelB      [2]int
	Selecting bool
	Copied    bool
}

var bannerColors = []string{"#76e7e2", "#86d5f3", "#83aeff", "#a7a8ff", "#b4a0ff", "#c5a7ef"}

var bannerArt = []string{
	"██╗   ██╗███╗   ██╗██╗ ██████╗██╗     ██╗",
	"██║   ██║████╗  ██║██║██╔════╝██║     ██║",
	"██║   ██║██╔██╗ ██║██║██║     ██║     ██║",
	"██║   ██║██║╚██╗██║██║██║     ██║     ██║",
	"╚██████╔╝██║ ╚████║██║╚██████╗███████╗██║",
	" ╚═════╝ ╚═╝  ╚═══╝╚═╝ ╚═════╝╚══════╝╚═╝",
}

func buildHomeItems(last string) []string {
	if last != "" {
		return []string{
			"Continue with " + last,
			"Choose CLI",
			"Configure",
			"Preview",
			"Settings",
			"Quit",
		}
	}
	return []string{
		"Choose CLI",
		"Configure",
		"Preview",
		"Settings",
		"Quit",
	}
}

func NewHomeModel() HomeModel {
	return HomeModel{
		cursor: 0,
		items:  buildHomeItems(""),
	}
}

func (m HomeModel) SetLastCLI(name string) HomeModel {
	m.LastCLI = strings.TrimSpace(name)
	m.items = buildHomeItems(m.LastCLI)
	if m.cursor >= len(m.items) {
		m.cursor = len(m.items) - 1
	}
	return m
}

func (m HomeModel) menuDescs() []string {
	if m.LastCLI != "" {
		return []string{
			"Resume where you left off",
			"Pick an installed CLI",
			"Set environment variables",
			"Preview the generated command",
			"App settings",
			"Exit unicli",
		}
	}
	return []string{
		"Pick an installed CLI",
		"Set environment variables",
		"Preview the generated command",
		"App settings",
		"Exit unicli",
	}
}

func (m HomeModel) activate() tea.Cmd {
	idx := m.cursor
	if m.LastCLI != "" {
		if idx == 0 {
			name := m.LastCLI
			return func() tea.Msg { return MsgLoadCLI{Name: name} }
		}
		idx--
	}
	switch idx {
	case 0:
		return func() tea.Msg { return MsgPickCLI{} }
	case 1:
		return func() tea.Msg { return MsgConfigure{} }
	case 2:
		return func() tea.Msg { return MsgPreview{Command: m.CLIName} }
	case 3:
		return func() tea.Msg { return MsgSettings{} }
	case 4:
		return tea.Quit
	}
	return nil
}

func (m HomeModel) Update(msg tea.Msg) (HomeModel, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.Width, m.Height = ws.Width, ws.Height
		return m, nil
	}
	if click, ok := msg.(tea.MouseClickMsg); ok {
		if click.Button != tea.MouseLeft {
			return m, nil
		}
		m.SelA, m.SelB = [2]int{click.Y, click.X}, [2]int{click.Y, click.X}
		m.Selecting = true
		m.Copied = false
		if i := click.Y - m.menuTop(); i >= 0 && i < len(m.items) {
			m.cursor = i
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
			return m, m.activate()
		}
		if text := selectionText(m.content(), m.SelA, m.SelB); strings.TrimSpace(text) != "" {
			_ = clipboard.CopySelection(text)
			m.Copied = true
		}
		return m, nil
	}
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
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter":
			return m, m.activate()
		default:
			if ks := key.String(); len(ks) == 1 && ks[0] >= '1' && ks[0] < '1'+byte(len(m.items)) {
				m.cursor = int(ks[0] - '1')
				return m, m.activate()
			}
		}
	}
	return m, nil
}

func (m HomeModel) termW() int {
	if m.Width <= 0 {
		return 80
	}
	return m.Width
}

func (m HomeModel) termH() int {
	if m.Height <= 0 {
		return 24
	}
	return m.Height
}

func (m HomeModel) showArt() bool {
	return m.Width == 0 || m.Width >= 56
}

func centerPad(s string, w int) string {
	n := w - len([]rune(stripANSI(s)))
	if n <= 0 {
		return s
	}
	left := n / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", n-left)
}

func (m HomeModel) menuRows() []string {
	plain := make([]string, 0, len(m.items))
	width := 0
	descs := m.menuDescs()
	for i, item := range m.items {
		desc := ""
		if i < len(descs) {
			desc = descs[i]
		}
		row := "  " + string(rune('1'+i)) + "  " + item + "   " + desc
		plain = append(plain, row)
		if w := len([]rune(row)); w > width {
			width = w
		}
	}
	rows := make([]string, 0, len(m.items))
	for i, row := range plain {
		pad := strings.Repeat(" ", width-len([]rune(row)))
		if i == m.cursor {
			rows = append(rows, components.SelectedStyle.Render("> "+row[2:]+pad))
		} else {
			label := components.TitleStyle.Render(m.items[i])
			if i < len(descs) && descs[i] != "" {
				label += "   " + components.DimStyle.Render(descs[i])
			}
			rows = append(rows, "  "+components.ValueStyle.Render(row[2:3])+"  "+label+pad)
		}
	}
	return rows
}

func (m HomeModel) menuTop() int {
	artN := len(bannerArt)
	if !m.showArt() {
		artN = 1
	}
	total := artN + 1 + 1 + 1 + len(m.items) + 1 + 1
	top := (m.termH() - total) / 3
	if top < 0 {
		top = 0
	}
	return top + artN + 3
}

func (m HomeModel) content() string {
	w := m.termW()
	var lines []string
	if m.showArt() {
		for i, a := range bannerArt {
			style := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(bannerColors[i%len(bannerColors)]))
			lines = append(lines, centerPad(style.Render(a), w))
		}
	} else {
		lines = append(lines, centerPad(components.TitleStyle.Render("unicli"), w))
	}
	tagline := "universal CLI runner"
	if m.CLIName != "" {
		tagline = m.CLIName + " " + lipgloss.NewStyle().Foreground(components.Muted).Render("\u2014") + " universal CLI runner"
	}
	lines = append(lines, centerPad(components.DimStyle.Render("────────────────────────"), w), centerPad(components.DimStyle.Render(tagline), w), "")
	for _, row := range m.menuRows() {
		lines = append(lines, centerPad(row, w))
	}
	helpLine := homeHelp()
	if m.Copied {
		helpLine += " \u2022 \u2713 copied"
	}
	lines = append(lines, "", centerPad(components.DimStyle.Render(helpLine), w))
	top := (m.termH() - len(lines)) / 3
	if top < 0 {
		top = 0
	}
	out := make([]string, 0, len(lines)+top)
	for i := 0; i < top; i++ {
		out = append(out, "")
	}
	out = append(out, lines...)
	return strings.Join(out, "\n")
}

func (m HomeModel) View() tea.View {
	return tea.NewView(applySelection(m.content(), m.SelA, m.SelB))
}

func homeHelp() string {
	return help.New().ShortHelpView([]key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
		key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "keymaps")),
	})
}
