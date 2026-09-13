package clipboard

import "testing"

func TestCopySelectionGatedOff(t *testing.T) {
	old := AutoCopy
	AutoCopy = false
	defer func() { AutoCopy = old }()
	if err := CopySelection("should not touch tty"); err != nil {
		t.Fatalf("gated CopySelection returned error: %v", err)
	}
}

func TestPasteUsesStub(t *testing.T) {
	old := PasteFunc
	PasteFunc = func() string { return "stubbed-paste" }
	defer func() { PasteFunc = old }()
	if got := Paste(); got != "stubbed-paste" {
		t.Fatalf("Paste() = %q, want stub", got)
	}
}

func TestReadClipboardEmptyWhenNoTools(t *testing.T) {
	old := PasteFunc
	PasteFunc = ReadClipboard
	defer func() { PasteFunc = old }()
	// Must not panic or block; empty string is fine when no helper exists.
	_ = Paste()
}
