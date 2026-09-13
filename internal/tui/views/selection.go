package views

import (
	"github.com/VarunSharma3520/unicli/internal/tui/components"
	"regexp"
	"strings"
)

var ansiRe = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")

func stripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }

func truncLine(s string, w int) string {
	if w > 0 && len([]rune(stripANSI(s))) > w {
		return components.FitCell(s, w)
	}
	return s
}

func truncLines(s string, w int) string {
	if w <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = truncLine(lines[i], w)
	}
	return strings.Join(lines, "\n")
}

func highlightStyledLine(styled string, lo, hi int) string {
	runes := []rune(stripANSI(styled))
	if lo < 0 {
		lo = 0
	}
	if hi > len(runes) {
		hi = len(runes)
	}
	if lo >= hi {
		return styled
	}
	return string(runes[:lo]) + components.SelectedStyle.Render(string(runes[lo:hi])) + string(runes[hi:])
}

func applySelection(content string, a, b [2]int) string {
	if a == b {
		return content
	}
	lines := strings.Split(content, "\n")
	r1, c1, r2, c2 := normSel(a, b)
	if r2 < 0 || r1 >= len(lines) {
		return content
	}
	if r1 < 0 {
		r1, c1 = 0, 0
	}
	if r2 >= len(lines) {
		r2 = len(lines) - 1
		c2 = len([]rune(stripANSI(lines[r2])))
	}
	for r := r1; r <= r2; r++ {
		lo, hi := rowSel(r1, c1, r2, c2, r, len([]rune(stripANSI(lines[r]))))
		lines[r] = highlightStyledLine(lines[r], lo, hi)
	}
	return strings.Join(lines, "\n")
}

func cleanCopiedLine(s string) string {
	t := strings.TrimSpace(s)
	t = strings.TrimPrefix(t, "> ")
	return strings.TrimPrefix(t, ">")
}

func selectionText(content string, a, b [2]int) string {
	if a == b {
		return ""
	}
	lines := strings.Split(content, "\n")
	plain := make([]string, len(lines))
	for i, l := range lines {
		plain[i] = stripANSI(l)
	}
	parts := strings.Split(extractSelection(plain, a, b), "\n")
	for i := range parts {
		parts[i] = cleanCopiedLine(parts[i])
	}
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	for len(parts) > 0 && parts[0] == "" {
		parts = parts[1:]
	}
	return strings.Join(parts, "\n")
}

func normSel(a, b [2]int) (r1, c1, r2, c2 int) {
	r1, c1, r2, c2 = a[0], a[1], b[0], b[1]
	if r1 > r2 || (r1 == r2 && c1 > c2) {
		r1, c1, r2, c2 = r2, c2, r1, c1
	}
	return
}

func rowSel(r1, c1, r2, c2, r, n int) (lo, hi int) {
	lo, hi = 0, n
	if r == r1 {
		lo = c1
	}
	if r == r2 {
		hi = c2
	}
	if lo < 0 {
		lo = 0
	}
	if hi > n {
		hi = n
	}
	if lo > hi {
		lo = hi
	}
	return
}

func extractSelection(lines []string, a, b [2]int) string {
	if len(lines) == 0 {
		return ""
	}
	r1, c1, r2, c2 := normSel(a, b)
	if r2 < 0 || r1 >= len(lines) {
		return ""
	}
	if r1 < 0 {
		r1, c1 = 0, 0
	}
	if r2 >= len(lines) {
		r2 = len(lines) - 1
		c2 = len([]rune(lines[r2]))
	}
	parts := make([]string, 0, r2-r1+1)
	for r := r1; r <= r2; r++ {
		runes := []rune(lines[r])
		lo, hi := rowSel(r1, c1, r2, c2, r, len(runes))
		parts = append(parts, string(runes[lo:hi]))
	}
	return strings.Join(parts, "\n")
}


