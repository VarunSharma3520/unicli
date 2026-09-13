package components

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/VarunSharma3520/unicli/internal/ir"
)

func ckey(s string) tea.Msg {
	if len(s) == 1 {
		r := []rune(s)[0]
		return tea.KeyPressMsg{Code: r, Text: s}
	}
	codes := map[string]rune{
		"enter":     tea.KeyEnter,
		"esc":       tea.KeyEscape,
		"space":     tea.KeySpace,
		"backspace": tea.KeyBackspace,
	}
	return tea.KeyPressMsg{Code: codes[s]}
}

func testRoot() ir.Command {
	return ir.Command{
		Name: "git",
		Commands: []ir.Command{
			{Name: "status"},
			{Name: "remote", Commands: []ir.Command{{Name: "add"}}},
		},
	}
}

func TestNewCommandListFlattens(t *testing.T) {
	cl := NewCommandList(testRoot())
	if len(cl.Filtered) != 4 {
		t.Fatalf("got %d entries, want 4", len(cl.Filtered))
	}
	depths := []int{0, 1, 1, 2}
	paths := []string{"git", "git > status", "git > remote", "git > remote > add"}
	for i := range depths {
		if cl.Filtered[i].Depth != depths[i] {
			t.Fatalf("entry %d depth = %d", i, cl.Filtered[i].Depth)
		}
		if cl.Filtered[i].Path != paths[i] {
			t.Fatalf("entry %d path = %q", i, cl.Filtered[i].Path)
		}
	}
}

func TestCommandListSetCursorClamps(t *testing.T) {
	cl := NewCommandList(testRoot())
	cl = cl.SetCursor(-5)
	if cl.Cursor != 0 {
		t.Fatalf("cursor = %d, want 0", cl.Cursor)
	}
	cl = cl.SetCursor(99)
	if cl.Cursor != 3 {
		t.Fatalf("cursor = %d, want 3", cl.Cursor)
	}
}

func TestCommandListScrollWindow(t *testing.T) {
	cl := NewCommandList(testRoot())
	cl.MaxRows = 2
	cl = cl.Scroll(5)
	if cl.Cursor != 3 {
		t.Fatalf("cursor = %d, want 3", cl.Cursor)
	}
	if cl.Offset != 2 {
		t.Fatalf("offset = %d, want 2", cl.Offset)
	}
	if sel := cl.Selected(); sel == nil || sel.Path != "git > remote > add" {
		t.Fatal("Selected did not follow scroll")
	}
}

func TestSearchActivateConfirmClear(t *testing.T) {
	s := NewSearch()
	s, _ = s.Update(ckey("/"))
	if !s.Active {
		t.Fatal("/ did not activate search")
	}
	s = s.InsertText("st")
	if s.Query != "st" {
		t.Fatalf("query = %q", s.Query)
	}
	s, _ = s.Update(ckey("enter"))
	if s.Active || s.Query != "st" {
		t.Fatal("enter should confirm and keep query")
	}
	s, _ = s.Update(ckey("/"))
	s, _ = s.Update(ckey("esc"))
	if s.Active || s.Query != "" {
		t.Fatal("esc should clear and deactivate")
	}
}

func testOptList() OptionList {
	args := []ir.Argument{
		{ID: "file", Name: "file", Schema: ir.ValueSchema{Type: "string"}},
		{ID: "force", Name: "force", Schema: ir.ValueSchema{Type: "boolean"}},
	}
	opts := []ir.Option{
		{ID: "short", Names: []string{"-s", "--short"}, Schema: ir.ValueSchema{Type: "boolean"}},
		{ID: "mode", Names: []string{"--mode"}, Schema: ir.ValueSchema{
			Type: "enum", Choices: []ir.Choice{{Value: "a"}, {Value: "b"}}, Default: "b"}},
		{ID: "n", Names: []string{"-n"}, Schema: ir.ValueSchema{Type: "integer", Default: float64(3)}},
	}
	return NewOptionList(args, opts)
}

func TestOptionListConstruction(t *testing.T) {
	ol := testOptList()
	if len(ol.Items) != 5 || ol.ArgsCount != 2 {
		t.Fatalf("items=%d args=%d", len(ol.Items), ol.ArgsCount)
	}
	if ol.Items[3].EnumIdx != 1 || !ol.Items[3].HasDefault {
		t.Fatal("enum default not applied")
	}
	if ol.Items[4].IntVal != 3 || !ol.Items[4].HasDefault {
		t.Fatal("integer default not applied")
	}
}

func TestOptionActivateBoolAndEnum(t *testing.T) {
	ol := testOptList()
	ol = ol.Activate(2)
	if !ol.Items[2].BoolVal || !ol.Items[2].Touched {
		t.Fatal("bool not toggled")
	}
	ol = ol.Activate(3)
	if ol.Items[3].EnumIdx != 0 || !ol.Items[3].Touched {
		t.Fatal("enum not cycled")
	}
}

func TestOptionEditConfirmRoundtrip(t *testing.T) {
	ol := testOptList()
	ol = ol.Activate(0)
	if !ol.Editing {
		t.Fatal("text option did not start editing")
	}
	ol = ol.InsertText("hi")
	ol, _ = ol.Update(ckey("enter"))
	if ol.Editing || ol.Items[0].StrVal != "hi" || !ol.Items[0].Touched {
		t.Fatalf("confirm failed: %+v", ol.Items[0])
	}
}

func TestOptionEditCancel(t *testing.T) {
	ol := testOptList()
	ol = ol.Activate(0)
	ol = ol.InsertText("zzz")
	ol, _ = ol.Update(ckey("esc"))
	if ol.Editing || ol.Items[0].StrVal != "" || ol.Items[0].Touched {
		t.Fatal("cancel should discard edit")
	}
}

func TestItemAtLine(t *testing.T) {
	ol := testOptList()
	want := map[int]int{0: -1, 1: 0, 2: 1, 3: -1, 4: 2, 5: 3, 6: 4, 7: -1}
	for line, idx := range want {
		if got := ol.ItemAtLine(line); got != idx {
			t.Fatalf("line %d -> %d, want %d", line, got, idx)
		}
	}
}

func TestOptionSpaceToggles(t *testing.T) {
	ol := testOptList()
	ol.Cursor = 2
	ol, _ = ol.Update(ckey(" "))
	if !ol.Items[2].BoolVal {
		t.Fatal("space did not toggle bool")
	}
}

func TestPanelWidths(t *testing.T) {
	for _, tc := range []struct {
		width  int
		lw, dw int
	}{
		{0, 30, 46},
		{60, 30, 46},
		{78, 30, 46},
		{118, 41, 77},
		{120, 42, 78},
	} {
		lw, dw := PanelWidths(tc.width)
		if lw != tc.lw || dw != tc.dw {
			t.Fatalf("width %d = %d/%d, want %d/%d", tc.width, lw, dw, tc.lw, tc.dw)
		}
	}
}

func TestFitCellPadsPlain(t *testing.T) {
	if got := FitCell("hi", 5); len(got) != 5 {
		t.Fatalf("FitCell len = %d", len(got))
	}
}
