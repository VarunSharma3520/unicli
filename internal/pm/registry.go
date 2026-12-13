package pm

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

const maxRegistryFile = 8 << 20

func (m *Manager) readSource(relative string) ([]byte, error) {
	if m.SourceURL == nil {
		if m.SourceDir == "" {
			return nil, fmt.Errorf("bundled registry not found; set UNICLI_REGISTRY_URL")
		}
		return os.ReadFile(filepath.Join(m.SourceDir, relative))
	}
	u := *m.SourceURL
	u.Path += "/" + relative
	resp, err := m.Client.Get(u.String())
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", u.String(), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: HTTP %d", u.String(), resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxRegistryFile+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxRegistryFile {
		return nil, fmt.Errorf("registry file %s exceeds %d bytes", relative, maxRegistryFile)
	}
	cacheFile := filepath.Join(m.CacheDir, relative)
	if err := os.MkdirAll(filepath.Dir(cacheFile), 0750); err != nil {
		return nil, err
	}
	if err := os.WriteFile(cacheFile, data, 0600); err != nil {
		return nil, err
	}
	return data, nil
}
