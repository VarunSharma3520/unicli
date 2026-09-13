// Package clipboard copies text to the system clipboard using the
// OSC 52 terminal escape sequence. It works over SSH and in most
// modern terminals without external tools like xclip.
package clipboard

import (
	"encoding/base64"
	"os"
)

// Copy places s on the system clipboard. It returns an error if the
// terminal cannot be reached (e.g. no TTY); callers typically ignore it.
var AutoCopy = true

func CopySelection(s string) error {
	if !AutoCopy {
		return nil
	}
	return Copy(s)
}

func Copy(s string) error {
	f, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString("\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(s)) + "\x07")
	return err
}
