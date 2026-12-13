package components

import (
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

// Palette shared across the terminal screens and the website.
var (
	Accent     = lipgloss.Color("#83aeff") // blue — titles
	Hot        = lipgloss.Color("#76e7e2") // cyan — cursor, prompt
	Muted      = lipgloss.Color("#a6b6cb") // slate — descriptions, hints
	Success    = lipgloss.Color("#80deb2") // green — ok, copied, bool on
	Danger     = lipgloss.Color("#ff8d99") // coral — required, errors
	ValueColor = lipgloss.Color("#b4a0ff") // violet — values
	CmdColor   = lipgloss.Color("#76e7e2") // cyan — command preview
	SelBG      = lipgloss.Color("#263f61") // blue — selected row
	SelFG      = lipgloss.Color("#f4f7ff") // white — selected row text
)

var (
	TitleStyle      = lipgloss.NewStyle().Bold(true).Foreground(Accent)
	SubtitleStyle   = lipgloss.NewStyle().Foreground(Muted)
	PanelTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(Hot)
	PanelIdleStyle  = lipgloss.NewStyle().Foreground(Muted)
	SelectedStyle   = lipgloss.NewStyle().Background(SelBG).Foreground(SelFG).Bold(true)
	CursorStyle     = lipgloss.NewStyle().Bold(true).Foreground(Hot)
	DimStyle        = lipgloss.NewStyle().Foreground(Muted)
	RequiredStyle   = lipgloss.NewStyle().Bold(true).Foreground(Danger)
	ValueStyle      = lipgloss.NewStyle().Foreground(ValueColor)
	BoolOnStyle     = lipgloss.NewStyle().Bold(true).Foreground(Success)
	BoolOffStyle    = lipgloss.NewStyle().Foreground(Muted)
	PreviewCmdStyle = lipgloss.NewStyle().Bold(true).Foreground(CmdColor)
	OkStyle         = lipgloss.NewStyle().Bold(true).Foreground(Success)
	ErrStyle        = lipgloss.NewStyle().Bold(true).Foreground(Danger)
	CopiedStyle     = lipgloss.NewStyle().Foreground(Success)
	EditBoxStyle    = lipgloss.NewStyle().Bold(true).Foreground(Hot)
)

// FitCell truncates (ANSI-aware) and pads s to exactly w visible cells.
func FitCell(s string, w int) string {
	if lipgloss.Width(s) > w {
		s = truncateANSI(s, w)
	}
	if pad := w - lipgloss.Width(s); pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	return s
}

// truncateANSI cuts s to at most w visible cells, keeping ANSI sequences intact.
func truncateANSI(s string, w int) string {
	var sb strings.Builder
	width := 0
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' {
			j := i + 1
			if j < len(s) && s[j] == '[' {
				j++
				for j < len(s) && !(s[j] >= '@' && s[j] <= '~') {
					j++
				}
				if j < len(s) {
					j++
				}
			}
			sb.WriteString(s[i:j])
			i = j
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		rw := lipgloss.Width(string(r))
		if width+rw > w {
			break
		}
		width += rw
		sb.WriteRune(r)
		i += size
	}
	return sb.String()
}
