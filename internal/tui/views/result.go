package views

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/tui/components"
	"strings"
	"time"
)

type ResultModel struct {
	Command   string
	Argv      []string
	Output    string
	ExitCode  int
	Completed bool
	Copied    bool
	Height    int
	Width     int
	Viewp     viewport.Model
	Duration  time.Duration
	Tail      bool
	SelA      [2]int
	SelB      [2]int
	Selecting bool
	synced    string
}

func (m ResultModel) innerWidth() int {
	if m.Width <= 0 {
		return 64
	}
	w := m.Width - 12
	if w < 20 {
		w = 20
	}
	return w
}

func NewResultModel(command string, argv []string) ResultModel {
	return ResultModel{
		Command:   command,
		Argv:      argv,
		Output:    "",
		ExitCode:  -1,
		Completed: false,
		Tail:      true,
		Viewp:     viewport.New(viewport.WithWidth(64), viewport.WithHeight(10)),
	}
}

func formatDur(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}

const (
	resultBoxTop     = 7
)

func (m ResultModel) viewHeight() int {
	h := m.Height
	if h <= 0 {
		h = 24
	}
	vh := h - 10
	if m.Copied {
		vh -= 2
	}
	if vh < 3 {
		vh = 3
	}
	return vh
}


func (m ResultModel) Update(msg tea.Msg) (ResultModel, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.Height = ws.Height
		m.Width = ws.Width
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.KeyMsg:
		m.Copied = false
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "enter", "esc":
			return m, func() tea.Msg { return MsgBack{} }
		case "r":
			cmd, argv := m.Command, m.Argv
			return m, func() tea.Msg { return MsgExecute{Command: cmd, Argv: argv} }
		case "x":
			if !m.Completed {
				return m, func() tea.Msg { return MsgCancel{} }
			}
		case "y":
			text := m.Output
			if text == "" {
				text = m.Command
			}
			_ = clipboard.CopySelection(text)
			m.Copied = true
			return m, nil
		}
	case tea.MouseClickMsg:
		m.Copied = false
		m.SelA, m.SelB = [2]int{}, [2]int{}
		m.Selecting = false
		if msg.Button == tea.MouseLeft {
			n := len(m.content())
			row := msg.Y
			if row >= 0 && row < n {
				col := msg.X
				if col < 0 {
					col = 0
				}
				m.SelA, m.SelB = [2]int{row, col}, [2]int{row, col}
				m.Selecting = true
			}
		}
		return m, nil
	case tea.MouseMotionMsg:
		if m.Selecting {
			n := len(m.content())
			row := msg.Y
			if row < 0 {
				row = 0
			}
			if row >= n {
				row = n - 1
			}
			col := msg.X
			if col < 0 {
				col = 0
			}
			m.SelB = [2]int{row, col}
		}
		return m, nil
	case tea.MouseReleaseMsg:
		if m.Selecting {
			m.Selecting = false
			if m.SelA != m.SelB {
				if text := m.selectedText(); text != "" {
					_ = clipboard.CopySelection(text)
					m.Copied = true
				}
			}
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.Viewp, cmd = m.Viewp.Update(msg)
	return m, cmd
}

func wrapLines(s string, w int) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		r := []rune(line)
		if len(r) == 0 {
			out = append(out, "")
			continue
		}
		for len(r) > w {
			out = append(out, string(r[:w]))
			r = r[w:]
		}
		out = append(out, string(r))
	}
	return out
}

func (m ResultModel) visibleLines() []string {
	output := m.Output
	if output == "" {
		output = "(no output yet)"
	}
	innerW := m.innerWidth()
	vh := m.viewHeight()
	m.Viewp.SetHeight(vh)
	m.Viewp.SetWidth(innerW)
	if m.synced != output {
		m.Viewp.SetContentLines(wrapLines(output, innerW))
		if m.Tail {
			m.Viewp.GotoBottom()
		}
		m.synced = output
	}
	visLines := strings.Split(m.Viewp.View(), "\n")
	for len(visLines) < vh {
		visLines = append(visLines, "")
	}
	if len(visLines) > vh {
		visLines = visLines[:vh]
	}
	return visLines
}

const (
	resultCmdRow    = 3
	resultBoxPrefix = 4
)

func runeSub(str string, lo, hi int) string {
	r := []rune(str)
	if lo < 0 {
		lo = 0
	}
	if hi > len(r) {
		hi = len(r)
	}
	if lo >= hi {
		return ""
	}
	return string(r[lo:hi])
}

func (m ResultModel) buildLines() (rendered []string, plain []string) {
	header := components.NewHeader("Result", "Command output").View().Content
	dur := ""
	if m.Duration > 0 {
		dur = " (" + formatDur(m.Duration) + ")"
	}
	status := components.DimStyle.Render("running (x cancels)")
	if m.Completed {
		if m.ExitCode == 0 {
			status = components.OkStyle.Render("\u2713 success" + dur)
		} else {
			status = components.ErrStyle.Render(fmt.Sprintf("\u2717 failed (exit %d)%s", m.ExitCode, dur))
		}
	}
	innerW := m.innerWidth()
	statusLine := fmt.Sprintf("  Status: %s", status)
	cmdRendered := fmt.Sprintf("  Command: %s", components.PreviewCmdStyle.Render(m.Command))
	rendered = []string{header, "", statusLine, cmdRendered, "", "  Output:",
		"  \u250c" + strings.Repeat("\u2500", innerW+2) + "\u2510"}
	plain = []string{stripANSI(header), "", stripANSI(statusLine), "  Command: " + m.Command, "", "  Output:", ""}
	for _, l := range m.visibleLines() {
		rendered = append(rendered, "  \u2502 "+components.FitCell(l, innerW)+" \u2502")
		plain = append(plain, strings.TrimRight(l, " "))
	}
	rendered = append(rendered, "  \u2514"+strings.Repeat("\u2500", innerW+2)+"\u2518")
	plain = append(plain, "")
	if m.Copied {
		rendered = append(rendered, "", components.CopiedStyle.Render("  \u2713 copied to clipboard"))
		plain = append(plain, "", "")
	}
	hint := help.New().ShortHelpView([]key.Binding{
		key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "rerun")),
		key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "cancel")),
		key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "keymaps")),
	})
	helpLine := "  " + components.DimStyle.Render(hint)
	rendered = append(rendered, "", helpLine)
	plain = append(plain, "", stripANSI(helpLine))
	if m.Width > 0 {
		for i := range rendered {
			rendered[i] = truncLine(rendered[i], m.Width)
		}
	}
	return rendered, plain
}

func (m ResultModel) content() []string {
	rendered, _ := m.buildLines()
	return rendered
}

func (m ResultModel) selectedText() string {
	if m.SelA == m.SelB {
		return ""
	}
	_, plain := m.buildLines()
	r1, c1, r2, c2 := normSel(m.SelA, m.SelB)
	if r2 < 0 || r1 >= len(plain) {
		return ""
	}
	if r1 < 0 {
		r1, c1 = 0, 0
	}
	if r2 >= len(plain) {
		r2 = len(plain) - 1
		c2 = 1 << 30
	}
	if r1 == r2 && r1 == resultCmdRow {
		return m.Command
	}
	vh := m.viewHeight()
	c1adj, c2adj := c1, c2
	if r1 >= resultBoxTop && r1 < resultBoxTop+vh {
		c1adj -= resultBoxPrefix
	}
	if r2 >= resultBoxTop && r2 < resultBoxTop+vh {
		c2adj -= resultBoxPrefix
	}
	var parts []string
	for r := r1; r <= r2; r++ {
		lo, hi := rowSel(r1, c1adj, r2, c2adj, r, len([]rune(plain[r])))
		parts = append(parts, runeSub(plain[r], lo, hi))
	}
	for len(parts) > 0 && parts[0] == "" {
		parts = parts[1:]
	}
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return strings.Join(parts, "\n")
}

func (m ResultModel) View() tea.View {
	rendered, _ := m.buildLines()
	return tea.NewView(applySelection(strings.Join(rendered, "\n"), m.SelA, m.SelB))
}
