package views

import (
	"github.com/VarunSharma3520/unicli/internal/registry"
	"github.com/VarunSharma3520/unicli/internal/state"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/ir"
	"github.com/VarunSharma3520/unicli/internal/tui/components"
)

func kp(s string) tea.Msg {
	if len(s) == 1 {
		r := []rune(s)[0]
		return tea.KeyPressMsg{Code: r, Text: s}
	}
	codes := map[string]rune{
		"enter": tea.KeyEnter,
		"down":  tea.KeyDown,
	}
	return tea.KeyPressMsg{Code: codes[s]}
}

func TestSplitArgValues(t *testing.T) {
	got := splitArgValues("a \"b c\" d")
	want := []string{"a", "b c", "d"}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	if got := splitArgValues(""); len(got) != 0 {
		t.Fatalf("empty input gave %q", got)
	}
	if got := splitArgValues("\"ab cd"); len(got) != 1 || got[0] != "ab cd" {
		t.Fatalf("unclosed quote gave %q", got)
	}
}

func optModel(opts []ir.Option) CommandModel {
	return CommandModel{
		IR:       &ir.IR{Name: "t"},
		Selected: &ir.Command{Options: opts},
		OptList:  components.NewOptionList(nil, opts),
		Focus:    "details",
	}
}

func TestEnumDefaultIncluded(t *testing.T) {
	opts := []ir.Option{{
		ID:    "mode",
		Names: []string{"--mode"},
		Schema: ir.ValueSchema{
			Type:    "enum",
			Choices: []ir.Choice{{Value: "a"}, {Value: "b"}},
			Default: "b",
		},
	}}
	argv, _, _ := optModel(opts).buildCommand()
	if len(argv) != 2 || argv[0] != "--mode" || argv[1] != "b" {
		t.Fatalf("argv = %q, want [--mode b]", argv)
	}
}

func TestEnumWithoutDefaultExcluded(t *testing.T) {
	opts := []ir.Option{{
		ID:    "mode",
		Names: []string{"--mode"},
		Schema: ir.ValueSchema{
			Type:    "enum",
			Choices: []ir.Choice{{Value: "a"}, {Value: "b"}},
		},
	}}
	argv, _, _ := optModel(opts).buildCommand()
	if len(argv) != 0 {
		t.Fatalf("untouched enum leaked into argv = %q", argv)
	}
}

func TestIntegerDefaultIncluded(t *testing.T) {
	opts := []ir.Option{{
		ID:     "n",
		Names:  []string{"-n"},
		Schema: ir.ValueSchema{Type: "integer", Default: float64(3)},
	}}
	argv, _, _ := optModel(opts).buildCommand()
	if len(argv) != 2 || argv[0] != "-n" || argv[1] != "3" {
		t.Fatalf("argv = %q, want [-n 3]", argv)
	}
}

func TestHomePreviewUsesCLIName(t *testing.T) {
	h := NewHomeModel()
	h.CLIName = "docker"
	var cmd tea.Cmd
	h, _ = h.Update(kp("down"))
	h, _ = h.Update(kp("down"))
	h, cmd = h.Update(kp("enter"))
	if cmd == nil {
		t.Fatal("no command returned")
	}
	msg, ok := cmd().(MsgPreview)
	if !ok {
		t.Fatal("msg was not MsgPreview")
	}
	if msg.Command != "docker" {
		t.Fatalf("preview command = %q, want docker", msg.Command)
	}
}

func TestResultXEmitsCancel(t *testing.T) {
	r := NewResultModel("sleep 5", nil)
	_, cmd := r.Update(kp("x"))
	if cmd == nil {
		t.Fatal("x returned no command while running")
	}
	if _, ok := cmd().(MsgCancel); !ok {
		t.Fatal("msg was not MsgCancel")
	}
	r.Completed = true
	_, cmd = r.Update(kp("x"))
	if cmd != nil {
		t.Fatal("x after completion should do nothing")
	}
}

func TestPreviewBoxDrawsBorder(t *testing.T) {
	box := previewBox("git status", 80)
	for _, want := range []string{"\u256d", "\u256e", "\u2570", "\u256f", "git status"} {
		if !strings.Contains(box, want) {
			t.Fatalf("preview box missing %q: %q", want, box)
		}
	}
}

func TestFormatDur(t *testing.T) {
	if got := formatDur(250 * time.Millisecond); got != "250ms" {
		t.Fatalf("got %q, want 250ms", got)
	}
	if got := formatDur(1500 * time.Millisecond); got != "1.5s" {
		t.Fatalf("got %q, want 1.5s", got)
	}
}

func TestHelpIsMinimal(t *testing.T) {
	h := commandHelp()
	if !strings.Contains(h, "keymaps") {
		t.Fatalf("help missing keymaps hint: %q", h)
	}
	for _, clutter := range []string{"navigate", "execute", "preview", "search", "quit"} {
		if strings.Contains(h, clutter) {
			t.Fatalf("help cluttered with %q: %q", clutter, h)
		}
	}
}

func TestHomeDescsRendered(t *testing.T) {
	if got := NewHomeModel().View().Content; !strings.Contains(got, "Pick an installed CLI") {
		t.Fatalf("home view missing descriptions: %q", got)
	}
}

func TestBreadcrumbAndTitles(t *testing.T) {
	m := CommandModel{
		IR:           &ir.IR{Name: "t", Description: "d", Root: &ir.Command{}},
		SelectedPath: []string{"a", "b"},
		Preview:      "t a b",
	}
	got := m.View().Content
	for _, want := range []string{"t > a > b", "Commands (0)", "Details (0)", "\u256d"} {
		if !strings.Contains(got, want) {
			t.Fatalf("command view missing %q", want)
		}
	}
}

func TestEmptyStateStyled(t *testing.T) {
	got := components.CommandList{}.View().Content
	if !strings.Contains(got, "no matches") {
		t.Fatalf("empty state = %q", got)
	}
}

func TestDurationBadge(t *testing.T) {
	r := NewResultModel("git status", []string{"status"})
	r.Completed = true
	r.ExitCode = 0
	r.Duration = 1500 * time.Millisecond
	if got := r.View().Content; !strings.Contains(got, "1.5s") {
		t.Fatalf("result view missing duration: %q", got)
	}
}

func TestExtractSelection(t *testing.T) {
	lines := []string{"hello world", "foo bar", "baz"}
	if got := extractSelection(lines, [2]int{0, 6}, [2]int{0, 11}); got != "world" {
		t.Fatalf("single-line got %q", got)
	}
	if got := extractSelection(lines, [2]int{1, 4}, [2]int{0, 2}); got != "llo world\nfoo " {
		t.Fatalf("reversed multi-line got %q", got)
	}
	if got := extractSelection(lines, [2]int{0, 0}, [2]int{2, 99}); got != "hello world\nfoo bar\nbaz" {
		t.Fatalf("full got %q", got)
	}
	if got := extractSelection(nil, [2]int{0, 0}, [2]int{0, 1}); got != "" {
		t.Fatalf("empty got %q", got)
	}
}

func TestResultDragSelectsAndCopies(t *testing.T) {
	r := NewResultModel("echo hi", []string{"hi"})
	r.Output = "aaa\nbbb"
	r.Completed = true
	r, _ = r.Update(tea.MouseClickMsg{X: 5, Y: 7, Button: tea.MouseLeft})
	if !r.Selecting || r.SelA != [2]int{7, 5} {
		t.Fatalf("press did not start selection: %+v", r)
	}
	r, _ = r.Update(tea.MouseMotionMsg{X: 8, Y: 8, Button: tea.MouseLeft})
	if r.SelB != [2]int{8, 8} {
		t.Fatalf("motion did not extend: %+v", r.SelB)
	}
	r, _ = r.Update(tea.MouseReleaseMsg{X: 8, Y: 8, Button: tea.MouseLeft})
	if r.Selecting {
		t.Fatal("release did not end selection")
	}
	if !r.Copied {
		t.Fatal("release did not copy")
	}
	if got := r.View().Content; !strings.Contains(got, "copied to clipboard") {
		t.Fatal("copied feedback missing")
	}
}

func TestRightClickPastes(t *testing.T) {
	old := clipboard.PasteFunc
	clipboard.PasteFunc = func() string { return "PASTED" }
	defer func() { clipboard.PasteFunc = old }()
	m := PreviewModel{Editing: true, EditValue: "ab", EditPos: 2}
	var cmd tea.Cmd
	m, cmd = m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseRight})
	if cmd == nil {
		t.Fatal("right-click returned no command")
	}
	paste, ok := cmd().(tea.PasteMsg)
	if !ok || paste.Content != "PASTED" {
		t.Fatalf("wrong message: %#v", cmd())
	}
	m, _ = m.Update(paste)
	if m.EditValue != "abPASTED" {
		t.Fatalf("paste not inserted: %q", m.EditValue)
	}
	clipboard.PasteFunc = func() string { return "" }
	m, cmd = m.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseRight})
	if cmd != nil {
		t.Fatal("empty clipboard should do nothing")
	}
}

func TestStripANSI(t *testing.T) {
	if got := stripANSI("\x1b[1mhi\x1b[m"); got != "hi" {
		t.Fatalf("got %q", got)
	}
}

func TestSelectionTextCleans(t *testing.T) {
	content := "head\n  > picked\n    plain\n\ntail"
	got := selectionText(content, [2]int{1, 0}, [2]int{2, 99})
	if got != "picked\nplain" {
		t.Fatalf("got %q", got)
	}
	if got := selectionText(content, [2]int{0, 0}, [2]int{0, 0}); got != "" {
		t.Fatalf("empty selection gave %q", got)
	}
}

func TestApplySelectionHighlights(t *testing.T) {
	if got := applySelection("aa", [2]int{0, 0}, [2]int{0, 0}); got != "aa" {
		t.Fatalf("empty changed content: %q", got)
	}
	got := applySelection("aa\nbb", [2]int{0, 0}, [2]int{0, 2})
	if !strings.Contains(got, "aa") || got == "aa\nbb" {
		t.Fatalf("no highlight applied: %q", got)
	}
}

func loadGitIR(t *testing.T) *ir.IR {
	t.Helper()
	loaded, err := ir.LoadFromDir("../../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	return loaded
}

func TestCommandDragCopies(t *testing.T) {
	m := NewCommandModel(loadGitIR(t))
	m, _ = m.Update(tea.MouseClickMsg{X: 2, Y: 3, Button: tea.MouseLeft})
	if !m.Selecting {
		t.Fatal("press did not start selection")
	}
	m, _ = m.Update(tea.MouseMotionMsg{X: 5, Y: 4, Button: tea.MouseLeft})
	m, _ = m.Update(tea.MouseReleaseMsg{X: 5, Y: 4, Button: tea.MouseLeft})
	if m.Selecting {
		t.Fatal("release did not end selection")
	}
	if !m.Copied {
		t.Fatal("drag did not copy")
	}
}

func TestCommandClickStillSelects(t *testing.T) {
	m := NewCommandModel(loadGitIR(t))
	m, _ = m.Update(tea.MouseClickMsg{X: 2, Y: 4, Button: tea.MouseLeft})
	m, _ = m.Update(tea.MouseReleaseMsg{X: 2, Y: 4, Button: tea.MouseLeft})
	if m.Selected == nil {
		t.Fatal("click release did not select entry")
	}
}

func TestPreviewDragBodyCopies(t *testing.T) {
	m := NewPreviewModel("git status", []string{"git", "status"})
	m, _ = m.Update(tea.MouseClickMsg{X: 2, Y: 4, Button: tea.MouseLeft})
	m, _ = m.Update(tea.MouseMotionMsg{X: 8, Y: 4, Button: tea.MouseLeft})
	m, _ = m.Update(tea.MouseReleaseMsg{X: 8, Y: 4, Button: tea.MouseLeft})
	if !m.Copied {
		t.Fatal("preview drag did not copy")
	}
	m2 := NewPreviewModel("git status", nil)
	m2, _ = m2.Update(tea.MouseClickMsg{X: 2, Y: 4, Button: tea.MouseLeft})
	m2, _ = m2.Update(tea.MouseReleaseMsg{X: 2, Y: 4, Button: tea.MouseLeft})
	if m2.Copied {
		t.Fatal("click without drag should not copy")
	}
}

func TestHomeDragCopies(t *testing.T) {
	h := NewHomeModel()
	h, _ = h.Update(tea.MouseClickMsg{X: 2, Y: 2, Button: tea.MouseLeft})
	h, _ = h.Update(tea.MouseMotionMsg{X: 6, Y: 3, Button: tea.MouseLeft})
	h, _ = h.Update(tea.MouseReleaseMsg{X: 6, Y: 3, Button: tea.MouseLeft})
	if !h.Copied {
		t.Fatal("home drag did not copy")
	}
}

func TestHomeClickStillActivates(t *testing.T) {
	h := NewHomeModel()
	var cmd tea.Cmd
	h, _ = h.Update(tea.MouseClickMsg{X: 2, Y: 2, Button: tea.MouseLeft})
	h, cmd = h.Update(tea.MouseReleaseMsg{X: 2, Y: 2, Button: tea.MouseLeft})
	if cmd == nil {
		t.Fatal("home click release did not activate")
	}
	if _, ok := cmd().(MsgPickCLI); !ok {
		t.Fatal("wrong activation message")
	}
}

func TestPickerClickReleaseActivates(t *testing.T) {
	s := NewSelectModel(loadPickerPkgs(t))
	s, _ = s.Update(tea.MouseClickMsg{X: 2, Y: 3, Button: tea.MouseLeft})
	s, cmd := s.Update(tea.MouseReleaseMsg{X: 2, Y: 3, Button: tea.MouseLeft})
	if cmd == nil {
		t.Fatal("picker click release did not activate")
	}
	if _, ok := cmd().(MsgLoadCLI); !ok {
		t.Fatal("wrong activation message")
	}
}

func TestSettingsDragCopies(t *testing.T) {
	s := NewSettingsModel()
	s, _ = s.Update(tea.MouseClickMsg{X: 2, Y: 4, Button: tea.MouseLeft})
	s, _ = s.Update(tea.MouseMotionMsg{X: 8, Y: 5, Button: tea.MouseLeft})
	s, _ = s.Update(tea.MouseReleaseMsg{X: 8, Y: 5, Button: tea.MouseLeft})
	if !s.Copied {
		t.Fatal("settings drag did not copy")
	}
}
func TestFooterFitsNarrow(t *testing.T) {
	m := CommandModel{IR: &ir.IR{Name: "git"}, Height: 24, Width: 60, Focus: "commands"}
	m.Search.Active = true
	m.ValidErr = "missing required argument"
	out := m.View().Content
	if got := visualLines(out, 60); got > 24 {
		t.Fatalf("narrow content overflows: %d visual lines", got)
	}
	lines := strings.Split(out, "\n")
	if last := lines[len(lines)-1]; !strings.Contains(last, "keymaps") {
		t.Fatalf("footer not last: %q", last)
	}
}

func resTwoLine(t *testing.T) ResultModel {
	r := NewResultModel("echo hi", []string{"hi"})
	r.Output = "aaa\nbbb"
	r.Completed = true
	r.ExitCode = 0
	r.Height = 24
	r.Width = 80
	return r
}

func drag(r ResultModel, x1, y1, x2, y2 int) ResultModel {
	r, _ = r.Update(tea.MouseClickMsg{X: x1, Y: y1, Button: tea.MouseLeft})
	r, _ = r.Update(tea.MouseMotionMsg{X: x2, Y: y2, Button: tea.MouseLeft})
	r, _ = r.Update(tea.MouseReleaseMsg{X: x2, Y: y2, Button: tea.MouseLeft})
	return r
}

func TestResultHeaderDragCopies(t *testing.T) {
	r := drag(resTwoLine(t), 0, 2, 40, 3)
	if !r.Copied {
		t.Fatal("header drag did not copy")
	}
	got := r.selectedText()
	if !strings.Contains(got, "success") || !strings.Contains(got, "echo hi") {
		t.Fatalf("header drag copied %q", got)
	}
}

func TestResultCommandRowExact(t *testing.T) {
	r := drag(resTwoLine(t), 2, 3, 30, 3)
	if got := r.selectedText(); got != "echo hi" {
		t.Fatalf("command row copied %q, want exact command", got)
	}
}

func TestResultBoxCopyNoChrome(t *testing.T) {
	r := drag(resTwoLine(t), 4, 7, 7, 7)
	if got := r.selectedText(); got != "aaa" {
		t.Fatalf("box row copied %q, want AAA without borders", got)
	}
}

func TestResultBoxMultiRow(t *testing.T) {
	r := drag(resTwoLine(t), 4, 7, 50, 8)
	if got := r.selectedText(); got != "aaa\nbbb" {
		t.Fatalf("box rows copied %q", got)
	}
}

func TestHomeNumberShortcut(t *testing.T) {
	h := NewHomeModel()
	_, cmd := h.Update(kp("3"))
	if cmd == nil {
		t.Fatal("number key did not activate")
	}
	if _, ok := cmd().(MsgPreview); !ok {
		t.Fatal("3 should open preview")
	}
}

func TestHomeMenuClickTargetsRow(t *testing.T) {
	h := NewHomeModel()
	y := h.menuTop() + 1
	h, _ = h.Update(tea.MouseClickMsg{X: 40, Y: y, Button: tea.MouseLeft})
	if h.cursor != 1 {
		t.Fatalf("menu click cursor = %d, want 1", h.cursor)
	}
	_, cmd := h.Update(tea.MouseReleaseMsg{X: 40, Y: y, Button: tea.MouseLeft})
	if cmd == nil {
		t.Fatal("menu click release did not activate")
	}
	if _, ok := cmd().(MsgConfigure); !ok {
		t.Fatal("row 1 should open configure")
	}
}

func TestHomeBannerCentered(t *testing.T) {
	h := NewHomeModel()
	c := h.content()
	if !strings.Contains(c, "\u2588\u2588") {
		t.Fatal("banner art missing")
	}
	if h.menuTop() <= 2 {
		t.Fatalf("menu not vertically centered, top = %d", h.menuTop())
	}
}

func TestHomeNarrowFallsBack(t *testing.T) {
	h := NewHomeModel()
	h.Width = 50
	c := h.content()
	if strings.Contains(c, "\u2588\u2588") {
		t.Fatal("wide art should not render at width 50")
	}
	if !strings.Contains(c, "unicli") {
		t.Fatal("compact title missing")
	}
}
func TestPickerEnterLoadsAvailable(t *testing.T) {
	s := NewSelectModel(loadPickerPkgs(t))
	s, cmd := s.Update(kp("down"))
	s, cmd = s.Update(kp("enter"))
	if cmd == nil {
		t.Fatal("no command returned")
	}
	msg, ok := cmd().(MsgLoadCLI)
	if !ok {
		t.Fatal("msg was not MsgLoadCLI")
	}
	if msg.Name != "docker" {
		t.Fatalf("name = %q, want docker", msg.Name)
	}
	_ = s
}

func TestPickerEnterMissingSetsErr(t *testing.T) {
	s := NewSelectModel(loadPickerPkgs(t))
	s.Packages = append(s.Packages, registry.Package{Name: "terraform", Description: "missing"})
	for i := 0; i < 10; i++ {
		s, _ = s.Update(kp("down"))
	}
	s, cmd := s.Update(kp("enter"))
	if cmd != nil {
		t.Fatal("missing CLI should not emit a command")
	}
	if s.Err == "" {
		t.Fatal("expected error for terraform")
	}
}

func loadPickerPkgs(t *testing.T) []registry.Package {
	t.Helper()
	pkgs, err := registry.LoadIndex("../../../registry")
	if err != nil {
		t.Fatalf("load index: %v", err)
	}
	return pkgs
}

func TestHomeContinueAndChoose(t *testing.T) {
	h := NewHomeModel().SetLastCLI("docker")
	got := h.View().Content
	for _, want := range []string{"Continue with docker", "Choose CLI"} {
		if !strings.Contains(got, want) {
			t.Fatalf("home missing %q: %q", want, got)
		}
	}
	var cmd tea.Cmd
	h, cmd = h.Update(kp("enter"))
	if cmd == nil {
		t.Fatal("continue did not activate")
	}
	msg, ok := cmd().(MsgLoadCLI)
	if !ok || msg.Name != "docker" {
		t.Fatalf("continue gave %#v, want MsgLoadCLI docker", cmd())
	}
}

func TestHomeChooseIsSecondWithLast(t *testing.T) {
	h := NewHomeModel().SetLastCLI("docker")
	_, cmd := h.Update(kp("2"))
	if cmd == nil {
		t.Fatal("2 did not activate")
	}
	if _, ok := cmd().(MsgPickCLI); !ok {
		t.Fatalf("2 gave %#v, want MsgPickCLI", cmd())
	}
}

func TestHomeQuitDigitFollowsMenuLength(t *testing.T) {
	h := NewHomeModel().SetLastCLI("docker")
	_, cmd := h.Update(kp("6"))
	if cmd == nil {
		t.Fatal("6 did not activate")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("6 gave %#v, want QuitMsg", cmd())
	}
	h = NewHomeModel()
	_, cmd = h.Update(kp("5"))
	if cmd == nil {
		t.Fatal("5 did not activate")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("5 gave %#v, want QuitMsg", cmd())
	}
}

func TestHomeNoLastChoosesCLI(t *testing.T) {
	h := NewHomeModel()
	if got := h.View().Content; strings.Contains(got, "Continue with") {
		t.Fatalf("fresh home should not offer continue: %q", got)
	}
	_, cmd := h.Update(kp("enter"))
	if cmd == nil {
		t.Fatal("enter did not activate")
	}
	if _, ok := cmd().(MsgPickCLI); !ok {
		t.Fatalf("enter gave %#v, want MsgPickCLI", cmd())
	}
}

func TestSettingsCycleStartup(t *testing.T) {
	m := NewSettingsModel().SetChoices([]string{"git", "docker"})
	var cmd tea.Cmd
	m, cmd = m.Update(kp(" "))
	if cmd == nil {
		t.Fatal("no command on toggle")
	}
	if _, ok := cmd().(MsgSettingsChanged); !ok {
		t.Fatal("msg was not MsgSettingsChanged")
	}
	for _, want := range []string{"ask", "git", "docker", "last"} {
		if m.Settings().Startup != want {
			t.Fatalf("startup = %q, want %q", m.Settings().Startup, want)
		}
		m, _ = m.Update(kp(" "))
	}
}

func TestSettingsBoolToggle(t *testing.T) {
	m := NewSettingsModel()
	m, _ = m.Update(kp("down"))
	m, cmd := m.Update(kp(" "))
	if cmd == nil {
		t.Fatal("no command on toggle")
	}
	if _, ok := cmd().(MsgSettingsChanged); !ok {
		t.Fatal("msg was not MsgSettingsChanged")
	}
	if m.Settings().Mouse {
		t.Fatal("mouse did not toggle off")
	}
	if got := m.content(); !strings.Contains(got, "Startup CLI") {
		t.Fatal("settings content missing rows")
	}
}

func TestSettingsUnknownStartupResets(t *testing.T) {
	m := NewSettingsModel().SetChoices([]string{"git"})
	m = m.SetSettings(state.Settings{Startup: "nvim", Mouse: true, CopyOnSelect: true, TailOutput: true, ConfirmExecute: false})
	m, _ = m.Update(kp(" "))
	if m.Settings().Startup != "ask" {
		t.Fatalf("unknown startup cycled to %q, want ask", m.Settings().Startup)
	}
}
