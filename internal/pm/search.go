package pm

import "strings"

func (m *Manager) Search(query string) ([]Package, error) {
	packages, err := m.SourceIndex()
	if err != nil {
		return nil, err
	}
	query = strings.ToLower(strings.TrimSpace(query))
	var matches []Package
	for _, p := range packages {
		if strings.Contains(strings.ToLower(p.Name), query) || strings.Contains(strings.ToLower(p.Description), query) {
			matches = append(matches, p)
		}
	}
	return matches, nil
}
