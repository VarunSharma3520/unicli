package pm

import (
	"fmt"
	"os"
	"path/filepath"
)

func (m *Manager) Remove(name string) error {
	if !validName(name) {
		return fmt.Errorf("invalid package name %q", name)
	}
	target := filepath.Join(m.InstallDir, name)
	info, err := os.Lstat(target)
	if os.IsNotExist(err) {
		return fmt.Errorf("package %q is not installed", name)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("installed package %q is not a directory", name)
	}
	backup, err := os.MkdirTemp(m.InstallDir, ".remove-*")
	if err != nil {
		return err
	}
	if err := os.Rename(target, filepath.Join(backup, name)); err != nil {
		os.RemoveAll(backup)
		return err
	}
	if err := m.writeInstalledIndex(); err != nil {
		_ = os.Rename(filepath.Join(backup, name), target)
		_ = os.RemoveAll(backup)
		return err
	}
	return os.RemoveAll(backup)
}
