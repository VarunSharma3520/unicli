package clipboard

import (
	"bytes"
	"os/exec"
)

var PasteFunc = ReadClipboard

func Paste() string { return PasteFunc() }

func ReadClipboard() string {
	cands := [][]string{
		{"sh", "-c", "wl-paste --no-newline 2>/dev/null"},
		{"sh", "-c", "xclip -o -selection clipboard 2>/dev/null"},
		{"sh", "-c", "xsel --clipboard --output 2>/dev/null"},
		{"sh", "-c", "pbpaste 2>/dev/null"},
		{"powershell.exe", "-NoProfile", "-Command", "Get-Clipboard"},
	}
	for _, c := range cands {
		var out bytes.Buffer
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Stdout = &out
		if err := cmd.Run(); err == nil && out.Len() > 0 {
			return out.String()
		}
	}
	return ""
}
