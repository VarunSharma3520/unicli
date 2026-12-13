package tui

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/ir"
	"github.com/VarunSharma3520/unicli/internal/registry"
	"github.com/VarunSharma3520/unicli/internal/state"
	"github.com/VarunSharma3520/unicli/internal/tui/components"
	"github.com/VarunSharma3520/unicli/internal/tui/views"
)

var ansiRe = regexp.MustCompile("\x1b\\[[0-9;]*m")

func keyPress(s string) tea.Msg {
	if len(s) == 1 {
		r := []rune(s)[0]
		return tea.KeyPressMsg{Code: r, Text: s}
	}
	codes := map[string]rune{
		"enter":     tea.KeyEnter,
		"esc":       tea.KeyEscape,
		"tab":       tea.KeyTab,
		"up":        tea.KeyUp,
		"down":      tea.KeyDown,
		"left":      tea.KeyLeft,
		"right":     tea.KeyRight,
		"backspace": tea.KeyBackspace,
		"space":     tea.KeySpace,
	}
	return tea.KeyPressMsg{Code: codes[s]}
}

// newTestModel builds a Model with an isolated state file so tests never
// read or write the user's real last-CLI state.
func newTestModel(t *testing.T) Model {
	t.Helper()
	t.Setenv("UNICLI_STATE_PATH", filepath.Join(t.TempDir(), "state.json"))
	return NewModel()
}

// send mimics the Bubble Tea runtime: feed msg into Update, then dispatch
// any returned command's message back into Update until no command remains.
func send(m Model, msg tea.Msg) Model {
	for i := 0; i < 10; i++ {
		updated, cmd := m.Update(msg)
		m = updated.(Model)
		if cmd == nil {
			break
		}
		msg = cmd()
		if msg == nil {
			break
		}
	}
	return m
}

func TestHomeEnterGoesToPicker(t *testing.T) {
	m := send(newTestModel(t), keyPress("enter"))
	if m.screen != SelectScreen {
		t.Fatalf("after enter on Home, screen = %v, want SelectScreen", m.screen)
	}
	if len(m.picker.Packages) != 6 {
		t.Fatalf("picker has %d packages, want 6", len(m.picker.Packages))
	}
}

func TestCommandListNavigation(t *testing.T) {
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	m := newTestModel(t)
	m.IR = loaded
	m.command = views.NewCommandModel(loaded)
	m.screen = CommandScreen
	n := len(m.command.CmdList.Filtered)
	if n < 2 {
		t.Fatalf("expected multiple commands, got %d", n)
	}
	before := m.command.CmdList.Cursor
	m = send(m, keyPress("j"))
	if m.command.CmdList.Cursor != before+1 {
		t.Fatalf("j did not move cursor: %d -> %d", before, m.command.CmdList.Cursor)
	}
	m = send(m, keyPress("down"))
	if m.command.CmdList.Cursor != before+2 {
		t.Fatalf("down did not move cursor, got %d", m.command.CmdList.Cursor)
	}
}

func TestPlaceholder(t *testing.T) {}

func TestStatusHasNoForcedArgs(t *testing.T) {
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	m := newTestModel(t)
	m.IR = loaded
	m.command = views.NewCommandModel(loaded)
	m.screen = CommandScreen
	idx := -1
	for i, e := range m.command.CmdList.Filtered {
		if e.Cmd.Name == "status" && e.Depth == 1 {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("status command not found")
	}
	for i := 0; i < idx; i++ {
		m = send(m, keyPress("j"))
	}
	m = send(m, keyPress("enter"))
	if got := m.command.Preview; got != "git status" {
		t.Fatalf("preview = %q, want %q", got, "git status")
	}
}

func TestYankSetsCopied(t *testing.T) {
	m := newTestModel(t)
	m.result = views.NewResultModel("git status", nil)
	m.result.Output = "ok"
	m.screen = ResultScreen
	m = send(m, keyPress("y"))
	if !m.result.Copied {
		t.Fatal("y did not set Copied on result")
	}
}

func loadGit(t *testing.T) Model {
	t.Helper()
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	m := newTestModel(t)
	m.IR = loaded
	m.command = views.NewCommandModel(loaded)
	m.screen = CommandScreen
	return m
}

func gotoPath(t *testing.T, m Model, path string) Model {
	t.Helper()
	idx := -1
	for i, e := range m.command.CmdList.Filtered {
		if e.Path == path {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatalf("path %q not found", path)
	}
	for m.command.CmdList.Cursor < idx {
		m = send(m, keyPress("j"))
	}
	for m.command.CmdList.Cursor > idx {
		m = send(m, keyPress("k"))
	}
	return send(m, keyPress("right")) // select without running
}

func setItem(m Model, label, value string) Model {
	for i, it := range m.command.OptList.Items {
		if it.Label == label {
			m.command.OptList.Items[i].StrVal = value
			m.command.OptList.Items[i].Touched = true
		}
	}
	return send(m, keyPress("G")) // no-op: recompute preview
}

func TestNestedPathKept(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > remote > add")
	if got := m.command.Preview; got != "git remote add <NAME> <URL>" {
		t.Fatalf("preview = %q", got)
	}
}

func TestRequiredBlocksExecute(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > clone")
	m = send(m, keyPress("e"))
	if m.screen != CommandScreen {
		t.Fatalf("executed despite missing required arg, screen = %v", m.screen)
	}
	if m.command.ValidErr == "" {
		t.Fatal("no validation error shown")
	}
}

func TestArgValueExecutes(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > clone")
	m = setItem(m, "REPOSITORY", "https://example.com/r.git")
	if got := m.command.Preview; got != "git clone https://example.com/r.git" {
		t.Fatalf("preview = %q", got)
	}
}

func TestLongFlagName(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > status")
	for i, it := range m.command.OptList.Items {
		if it.ID == "git.status.short" {
			m.command.OptList.Items[i].BoolVal = true
		}
	}
	m = send(m, keyPress("G"))
	if got := m.command.Preview; got != "git status --short" {
		t.Fatalf("preview = %q", got)
	}
}

func TestQuoting(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > clone")
	m = setItem(m, "REPOSITORY", "my repo")
	if got := m.command.Preview; got != "git clone 'my repo'" {
		t.Fatalf("preview = %q", got)
	}
}

func TestRepeatedArgs(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > log")
	m = setItem(m, "REVISION", "a b c")
	if got := m.command.Preview; got != "git log a b c" {
		t.Fatalf("preview = %q", got)
	}
}

func clickAt(m Model, x, y int) Model {
	m = send(m, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	return send(m, tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
}

func wheel(x, y int, down bool) tea.Msg {
	b := tea.MouseWheelUp
	if down {
		b = tea.MouseWheelDown
	}
	return tea.MouseWheelMsg{X: x, Y: y, Button: b}
}

func TestClickSelectsCommand(t *testing.T) {
	m := loadGit(t)
	m = clickAt(m, 2, 4) // second row, left panel
	if m.command.CmdList.Cursor != m.command.CmdList.Offset+1 {
		t.Fatalf("click did not move cursor, cursor = %d", m.command.CmdList.Cursor)
	}
	if m.command.Selected == nil {
		t.Fatal("click did not select entry")
	}
	if m.command.Focus != "details" {
		t.Fatalf("click focus = %q, want details", m.command.Focus)
	}
}

func TestDoubleClickRuns(t *testing.T) {
	m := loadGit(t)
	m = clickAt(m, 2, 3)
	m = clickAt(m, 2, 3)
	if m.screen != ResultScreen {
		t.Fatalf("double-click did not run, screen = %v", m.screen)
	}
}

func TestClickTogglesBool(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > status")
	m = clickAt(m, 40, 5) // first option row, details panel
	if got := m.command.Preview; got != "git status --short" {
		t.Fatalf("click did not toggle bool, preview = %q", got)
	}
}

func TestClickPanelTitlesSwitchFocus(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > status")
	m = clickAt(m, 2, 2) // left title
	if m.command.Focus != "commands" {
		t.Fatalf("focus = %q, want commands", m.command.Focus)
	}
	m = clickAt(m, 40, 2) // right title
	if m.command.Focus != "details" {
		t.Fatalf("focus = %q, want details", m.command.Focus)
	}
}

func TestHomeClickNavigates(t *testing.T) {
	m := clickAt(newTestModel(t), 2, 2)
	if m.screen != SelectScreen {
		t.Fatalf("home click did not navigate, screen = %v", m.screen)
	}
}

func TestConfigureClickMovesCursor(t *testing.T) {
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	m := newTestModel(t)
	m.IR = loaded
	m.configure = views.NewConfigureModel(loaded)
	m.screen = ConfigureScreen
	m = clickAt(m, 2, 5)
	if m.configure.Cursor != 2 {
		t.Fatalf("configure click cursor = %d, want 2", m.configure.Cursor)
	}
}

func TestFooterReachableWithSearchAndError(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > status")
	m.command.Height = 24
	m.command.Search.Active = true
	m.command.ValidErr = "missing required argument"
	lines := strings.Split(m.command.View().Content, "\n")
	if len(lines) > 24 {
		t.Fatalf("content overflows terminal: %d lines at height 24", len(lines))
	}
	if last := lines[len(lines)-1]; !strings.Contains(last, "keymaps") {
		t.Fatalf("footer not on last line: %q", last)
	}
}

func TestFooterFits80Cols(t *testing.T) {
	m := loadGit(t)
	m.command.Height, m.command.Width = 24, 80
	lines := strings.Split(m.command.View().Content, "\n")
	last := ansiRe.ReplaceAllString(lines[len(lines)-1], "")
	if n := len([]rune(last)); n > 80 {
		t.Fatalf("footer wraps at 80 cols: %d cells: %q", n, last)
	}
}

func TestWidePanelsUseWidth(t *testing.T) {
	m := loadGit(t)
	m.command.Height, m.command.Width = 30, 120
	lines := strings.Split(m.command.View().Content, "\n")
	for _, ln := range lines {
		plain := ansiRe.ReplaceAllString(ln, "")
		if strings.HasPrefix(plain, "Commands (") {
			if n := len([]rune(plain)); n != 120 {
				t.Fatalf("wide body line = %d cells, want 120", n)
			}
			return
		}
	}
	t.Fatal("commands title line not found")
}

func TestSearchEatsKeys(t *testing.T) {
	m := loadGit(t)
	m = send(m, keyPress("/"))
	if !m.command.Search.Active {
		t.Fatal("search did not activate")
	}
	for _, k := range []string{"e", "p", "q"} {
		m = send(m, keyPress(k))
		if m.screen != CommandScreen {
			t.Fatalf("key %q while searching left command screen: %v", k, m.screen)
		}
	}
	if q := m.command.Search.Query; q != "epq" {
		t.Fatalf("search did not receive typed keys, query = %q", q)
	}
	m = send(m, keyPress("esc"))
	if m.screen != CommandScreen || m.command.Search.Active {
		t.Fatal("esc did not cancel search")
	}
	m = send(m, keyPress("/"))
	m = send(m, keyPress("enter"))
	if m.screen != CommandScreen {
		t.Fatalf("enter while searching executed, screen = %v", m.screen)
	}
}

func TestEditEatsKeys(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > commit")
	idx := -1
	for i, it := range m.command.OptList.Items {
		switch it.Type {
		case components.FieldArgBool, components.FieldOptBool, components.FieldOptEnum, components.FieldOptInteger:
		default:
			idx = i
		}
		if idx >= 0 {
			break
		}
	}
	if idx < 0 {
		t.Fatal("no text option found to edit")
	}
	m.command.OptList.Cursor = idx
	m = send(m, keyPress("enter"))
	if !m.command.OptList.Editing {
		t.Fatal("edit did not start")
	}
	m = send(m, keyPress("e"))
	if m.screen != CommandScreen {
		t.Fatalf("e while editing executed, screen = %v", m.screen)
	}
	if !strings.Contains(m.command.OptList.EditValue, "e") {
		t.Fatalf("e not typed into field, value = %q", m.command.OptList.EditValue)
	}
}

func TestArrowsSelectAndEnterEdits(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > status")
	if m.command.Focus != "details" {
		t.Fatalf("right arrow did not switch to details, focus = %q", m.command.Focus)
	}
	if got := m.command.Preview; got != "git status" {
		t.Fatalf("preview = %q, want %q", got, "git status")
	}
	m = send(m, keyPress("left"))
	m = send(m, keyPress("enter"))
	if m.command.Focus != "details" || m.screen != CommandScreen {
		t.Fatalf("enter did not select command, focus = %q, screen = %v", m.command.Focus, m.screen)
	}
	m = send(m, keyPress("left"))
	m = send(m, keyPress("r"))
	if m.screen != ResultScreen {
		t.Fatalf("r did not run command, screen = %v", m.screen)
	}
}

func TestDetailsScroll(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > log")
	m.command.OptList.MaxRows = 4
	for i := 0; i < 20; i++ {
		m = send(m, keyPress("j"))
	}
	if m.command.OptList.Offset == 0 {
		t.Fatal("details list did not scroll")
	}
	lines := 1
	for _, c := range m.command.OptList.View().Content {
		if c == '\n' {
			lines++
		}
	}
	if lines != 4 {
		t.Fatalf("details view has %d lines, want 4", lines)
	}
}

func TestResultScrollSticksFooter(t *testing.T) {
	m := newTestModel(t)
	out := ""
	for i := 0; i < 50; i++ {
		out += "line\n"
	}
	m.result = views.NewResultModel("git log", nil)
	m.result.Output = out
	m.result.Completed = true
	m.screen = ResultScreen
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	content := m.View().Content
	lines := 1
	for _, c := range content {
		if c == '\n' {
			lines++
		}
	}
	if lines != 24 {
		t.Fatalf("result view has %d lines, want 24", lines)
	}
}

func TestConfigureScroll(t *testing.T) {
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	m := newTestModel(t)
	m.IR = loaded
	m.configure = views.NewConfigureModel(loaded)
	m.screen = ConfigureScreen
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 12})
	for i := 0; i < 20; i++ {
		m = send(m, keyPress("j"))
	}
	if m.configure.Offset == 0 {
		t.Fatal("configure list did not scroll")
	}
}

func TestDetailsEnterEdits(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > status")
	// focus is details, cursor on first bool option: enter must toggle, not execute
	m = send(m, keyPress("enter"))
	if m.screen != CommandScreen {
		t.Fatalf("enter executed instead of editing, screen = %v", m.screen)
	}
	if got := m.command.Preview; got != "git status --short" {
		t.Fatalf("preview = %q", got)
	}
}

func TestPasteOnAllEditScreens(t *testing.T) {
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	// Preview edit mode
	m := newTestModel(t)
	m.preview = views.NewPreviewModel("git status", []string{"status"})
	m.screen = PreviewScreen
	m = send(m, keyPress("e"))
	m = send(m, tea.PasteMsg{Content: " --short"})
	m = send(m, keyPress("enter"))
	if m.preview.Command != "git status --short" {
		t.Fatalf("preview paste = %q", m.preview.Command)
	}
	// Configure edit mode
	if len(loaded.Environment) > 0 {
		m2 := newTestModel(t)
		m2.IR = loaded
		m2.configure = views.NewConfigureModel(loaded)
		m2.screen = ConfigureScreen
		m2 = send(m2, keyPress("enter"))
		m2 = send(m2, tea.PasteMsg{Content: "x"})
		m2 = send(m2, keyPress("enter"))
		if m2.configure.EnvValues[loaded.Environment[0].Name] != "x" {
			t.Fatalf("configure paste = %q", m2.configure.EnvValues[loaded.Environment[0].Name])
		}
	}
}

func TestPickAndLoadDockerCLI(t *testing.T) {
	m := send(newTestModel(t), keyPress("enter")) // home -> picker
	if m.screen != SelectScreen {
		t.Fatalf("screen = %v, want SelectScreen", m.screen)
	}
	m = send(m, keyPress("j")) // cursor -> docker
	m = send(m, keyPress("enter"))
	if m.screen != CommandScreen {
		t.Fatalf("screen = %v, want CommandScreen", m.screen)
	}
	if m.IR.Name != "docker" {
		t.Fatalf("IR = %q, want docker", m.IR.Name)
	}
}

func TestMissingCLIStaysOnPicker(t *testing.T) {
	m := send(newTestModel(t), keyPress("enter"))
	m.picker.Packages = append(m.picker.Packages,
		registry.Package{Name: "terraform", Description: "missing"})
	for i := 0; i < 10; i++ {
		m = send(m, keyPress("down")) // clamp onto last entry (terraform)
	}
	m = send(m, keyPress("enter"))
	if m.screen != SelectScreen {
		t.Fatalf("screen = %v, want SelectScreen", m.screen)
	}
	if m.picker.Err == "" {
		t.Fatal("expected error for missing terraform")
	}
}

func TestBackNavKeys(t *testing.T) {
	for _, key := range []string{"h", "left"} {
		m := newTestModel(t)
		m.screen = CommandScreen
		m = send(m, keyPress(key))
		if m.screen != SelectScreen {
			t.Fatalf("%s from Command: screen = %v, want Select", key, m.screen)
		}
		m.screen = PreviewScreen
		m = send(m, keyPress(key))
		if m.screen != CommandScreen {
			t.Fatalf("%s from Preview: screen = %v, want Command", key, m.screen)
		}
		m.screen = ResultScreen
		m = send(m, keyPress(key))
		if m.screen != CommandScreen {
			t.Fatalf("%s from Result: screen = %v, want Command", key, m.screen)
		}
		m.screen = HomeScreen
		m = send(m, keyPress(key))
		if m.screen != HomeScreen {
			t.Fatalf("%s from Home moved to %v", key, m.screen)
		}
	}
}

func TestBackNavGatedWhileEditing(t *testing.T) {
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	m := newTestModel(t)
	m.IR = loaded
	m.command = views.NewCommandModel(loaded)
	m.screen = CommandScreen
	m = send(m, keyPress("/")) // search active: h must type, not navigate
	m = send(m, keyPress("h"))
	if m.screen != CommandScreen {
		t.Fatal("h navigated away while searching")
	}
	if m.command.Search.Query != "h" {
		t.Fatalf("h not typed into search, query = %q", m.command.Search.Query)
	}
}

func TestConfigureEnterToEdit(t *testing.T) {
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	if len(loaded.Environment) == 0 {
		t.Skip("no env vars in IR")
	}
	m := newTestModel(t)
	m.IR = loaded
	m.configure = views.NewConfigureModel(loaded)
	m.screen = ConfigureScreen
	name := loaded.Environment[0].Name
	m = send(m, keyPress("enter"))
	if !m.configure.Editing {
		t.Fatal("enter did not start editing")
	}
	for _, r := range "abc" {
		m = send(m, keyPress(string(r)))
	}
	m = send(m, keyPress("enter"))
	if m.configure.Editing {
		t.Fatal("enter did not confirm edit")
	}
	if m.configure.EnvValues[name] != "abc" {
		t.Fatalf("env value = %q, want %q", m.configure.EnvValues[name], "abc")
	}
}

func TestPasteIntoSearch(t *testing.T) {
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	m := newTestModel(t)
	m.IR = loaded
	m.command = views.NewCommandModel(loaded)
	m.screen = CommandScreen
	m = send(m, keyPress("/"))
	m = send(m, tea.PasteMsg{Content: "sta"})
	if m.command.Search.Query != "sta" {
		t.Fatalf("paste query = %q, want %q", m.command.Search.Query, "sta")
	}
	total := len(m.command.CmdList.Entries)
	got := len(m.command.CmdList.Filtered)
	if got == 0 || got >= total {
		t.Fatalf("paste did not filter: %d of %d", got, total)
	}
}

func TestWheelScroll(t *testing.T) {
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	m := newTestModel(t)
	m.IR = loaded
	m.command = views.NewCommandModel(loaded)
	m.screen = CommandScreen
	m = send(m, wheel(2, 5, true))
	if m.command.CmdList.Cursor != 3 {
		t.Fatalf("wheel down cursor = %d, want 3", m.command.CmdList.Cursor)
	}
	m = send(m, wheel(2, 5, false))
	if m.command.CmdList.Cursor != 0 {
		t.Fatalf("wheel up cursor = %d, want 0", m.command.CmdList.Cursor)
	}
}

func TestWheelOutsidePanelsIgnored(t *testing.T) {
	m := loadGit(t)
	m = send(m, wheel(2, 0, true))
	if m.command.CmdList.Cursor != 0 {
		t.Fatalf("header wheel scrolled list, cursor = %d", m.command.CmdList.Cursor)
	}
}

func TestWheelOverDetailsScrollsOptions(t *testing.T) {
	m := gotoPath(t, loadGit(t), "git > log")
	m.command.OptList.MaxRows = 2
	m.command.OptList = m.command.OptList.EnsureVisible()
	m = send(m, wheel(40, 5, true))
	if m.command.OptList.Offset == 0 {
		t.Fatal("wheel over details did not scroll options")
	}
}

func TestCursorPreviewFollows(t *testing.T) {
	m := loadGit(t)
	if got := m.command.Preview; got != "git" {
		t.Fatalf("initial preview = %q, want git", got)
	}
	m = send(m, keyPress("j"))
	got := m.command.Preview
	if got == "git" || len(got) < 4 || got[:4] != "git " {
		t.Fatalf("preview did not follow cursor, = %q", got)
	}
}

func TestClickDifferentRowsNoRun(t *testing.T) {
	m := loadGit(t)
	m = clickAt(m, 2, 3)
	m = clickAt(m, 2, 4)
	if m.screen != CommandScreen {
		t.Fatalf("clicking another row ran, screen = %v", m.screen)
	}
}

func TestEmptyListNoRun(t *testing.T) {
	m := loadGit(t)
	m.command.CmdList.Filtered = nil
	for _, k := range []string{"e", "enter", "tab", "p"} {
		m = send(m, keyPress(k))
		if m.screen != CommandScreen {
			t.Fatalf("key %q ran on empty list, screen = %v", k, m.screen)
		}
	}
}

func TestResultShowsTail(t *testing.T) {
	m := newTestModel(t)
	out := ""
	for i := 0; i < 50; i++ {
		out += "line\n"
	}
	out += "line 49"
	m = send(m, views.MsgResult{Output: out, ExitCode: 0})
	if m.screen != ResultScreen {
		t.Fatalf("screen = %v, want ResultScreen", m.screen)
	}
	if content := m.View().Content; !strings.Contains(content, "line 49") {
		t.Fatal("result view does not show tail output")
	}
}

func TestRunWithoutArgs(t *testing.T) {
	loaded, err := ir.LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("load IR: %v", err)
	}
	m := newTestModel(t)
	m.IR = loaded
	m.command = views.NewCommandModel(loaded)
	m.screen = CommandScreen
	m = send(m, keyPress("e")) // run highlighted entry as-is, no args needed
	if m.screen != ResultScreen {
		t.Fatalf("e did not execute: screen = %v, want ResultScreen", m.screen)
	}
}

func TestFooterSticksToBottom(t *testing.T) {
	m := newTestModel(t)
	m.height = 30
	content := m.View().Content
	lines := 1
	for _, c := range content {
		if c == '\n' {
			lines++
		}
	}
	if lines != 30 {
		t.Fatalf("padded view has %d lines, want 30", lines)
	}
}

func TestStateRestoresLastCLI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	t.Setenv("UNICLI_STATE_PATH", path)
	if err := state.SaveLastCLI("docker"); err != nil {
		t.Fatalf("save: %v", err)
	}
	m := NewModel()
	if m.IR.Name != "docker" {
		t.Fatalf("IR = %q, want restored docker", m.IR.Name)
	}
	if got := m.home.View().Content; !strings.Contains(got, "Continue with docker") {
		t.Fatalf("home missing continue option: %q", got)
	}
}

func TestUnknownLastCLIFallsBack(t *testing.T) {
	t.Setenv("UNICLI_STATE_PATH", filepath.Join(t.TempDir(), "state.json"))
	if err := state.SaveLastCLI("terraform"); err != nil {
		t.Fatalf("save: %v", err)
	}
	m := NewModel()
	if m.IR.Name != "git" {
		t.Fatalf("IR = %q, want fallback git", m.IR.Name)
	}
	if got := m.home.View().Content; strings.Contains(got, "Continue with") {
		t.Fatalf("home should not offer unavailable CLI: %q", got)
	}
}

func TestChoosingCLIPersistsState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	t.Setenv("UNICLI_STATE_PATH", path)
	m := send(NewModel(), keyPress("enter")) // home -> picker (state path already set above)
	m = send(m, keyPress("j"))               // cursor -> docker
	m = send(m, keyPress("enter"))
	if m.screen != CommandScreen {
		t.Fatalf("screen = %v, want CommandScreen", m.screen)
	}
	st, err := state.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if st.LastCLI != "docker" {
		t.Fatalf("last = %q, want docker", st.LastCLI)
	}
}

func TestHomeContinueLoadsLastCLI(t *testing.T) {
	m := newTestModel(t) // starts on git (isolated empty state)
	m.home = m.home.SetLastCLI("docker")
	m = send(m, keyPress("enter")) // Continue with docker
	if m.screen != CommandScreen {
		t.Fatalf("screen = %v, want CommandScreen", m.screen)
	}
	if m.IR.Name != "docker" {
		t.Fatalf("IR = %q, want docker", m.IR.Name)
	}
}

func TestHelpOverlayOpensAndCloses(t *testing.T) {
	m := newTestModel(t)
	m = send(m, keyPress("?"))
	if !m.helpOpen {
		t.Fatal("? did not open help overlay")
	}
	if len(m.help.Filtered()) == 0 {
		t.Fatal("help has no entries")
	}
	m = send(m, keyPress("esc"))
	if m.helpOpen {
		t.Fatal("esc did not close help overlay")
	}
}

func TestHelpQDoesNotQuit(t *testing.T) {
	m := newTestModel(t)
	m = send(m, keyPress("?"))
	m = send(m, keyPress("q"))
	if !m.helpOpen {
		t.Fatal("q closed the help overlay (should be swallowed)")
	}
	if m.help.Filter != "" {
		t.Fatalf("q leaked into filter: %q", m.help.Filter)
	}
}

func TestHelpSearchFilters(t *testing.T) {
	m := newTestModel(t)
	m = send(m, keyPress("?"))
	m = send(m, keyPress("/"))
	if !m.help.Filtering {
		t.Fatal("/ did not start filtering")
	}
	for _, c := range []string{"c", "a", "n", "c", "e", "l"} {
		m = send(m, keyPress(c))
	}
	if m.help.Filter != "cancel" {
		t.Fatalf("filter = %q, want cancel", m.help.Filter)
	}
	got := m.help.Filtered()
	if len(got) == 0 || len(got) >= 10 {
		t.Fatalf("filter did not narrow: %d entries", len(got))
	}
	for _, e := range got {
		if !strings.Contains(strings.ToLower(e.Keys+" "+e.Desc), "cancel") {
			t.Fatalf("unrelated entry in results: %+v", e)
		}
	}
	m = send(m, keyPress("backspace"))
	if m.help.Filter != "cance" {
		t.Fatalf("filter after backspace = %q", m.help.Filter)
	}
}

func TestFooterMinimal(t *testing.T) {
	m := newTestModel(t)
	m.screen = CommandScreen
	content := m.command.View().Content
	if !strings.Contains(content, "keymaps") {
		t.Fatal("command footer missing ? keymaps hint")
	}
	for _, clutter := range []string{"navigate", "execute", "preview", "search", "click"} {
		if strings.Contains(content, clutter) {
			t.Fatalf("command footer still cluttered with %q", clutter)
		}
	}
}

func TestSettingsToggleMousePersists(t *testing.T) {
	m := newTestModel(t)
	m.screen = SettingsScreen
	m = send(m, keyPress("down")) // mouse row
	m = send(m, keyPress(" "))    // toggle off
	if m.prefs.Mouse {
		t.Fatal("mouse setting did not toggle")
	}
	m = send(m, keyPress("down")) // copy-on-select row
	m = send(m, keyPress(" "))    // toggle off
	if clipboard.AutoCopy {
		t.Fatal("clipboard.AutoCopy not applied")
	}
	clipboard.AutoCopy = true
	st, err := state.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if st.Settings.Mouse {
		t.Fatal("mouse setting not persisted")
	}
	if st.Settings.CopyOnSelect {
		t.Fatal("copy-on-select setting not persisted")
	}
}

func TestConfirmExecuteRoutesToPreview(t *testing.T) {
	m := loadGit(t)
	m.command.Confirm = true
	m = send(m, keyPress("e"))
	if m.screen != PreviewScreen {
		t.Fatalf("confirm-execute did not route to preview, screen = %v", m.screen)
	}
}

func TestResultTailAppliedFromPrefs(t *testing.T) {
	if !views.NewResultModel("x", nil).Tail {
		t.Fatal("result Tail does not default to true")
	}
	m := loadGit(t)
	m.prefs.TailOutput = false
	m = send(m, keyPress("e"))
	if m.screen != ResultScreen {
		t.Fatalf("screen = %v, want ResultScreen", m.screen)
	}
	if m.result.Tail {
		t.Fatal("tail preference not applied to result")
	}
}
