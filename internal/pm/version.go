package pm

import (
	"fmt"
	"regexp"
	"strings"
)

var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

func digitsOnly(s string) bool {
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return s != ""
}

func numericOrder(a, b string) int {
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return strings.Compare(a, b)
}

func parsedVersion(version string) ([]string, error) {
	parts := versionPattern.FindStringSubmatch(version)
	if parts == nil {
		return nil, fmt.Errorf("invalid package version %q", version)
	}
	if parts[4] != "" {
		for _, id := range strings.Split(parts[4], ".") {
			if digitsOnly(id) && len(id) > 1 && id[0] == '0' {
				return nil, fmt.Errorf("invalid package version %q", version)
			}
		}
	}
	return parts, nil
}

func compareVersions(a, b string) (int, error) {
	am, err := parsedVersion(a)
	if err != nil {
		return 0, err
	}
	bm, err := parsedVersion(b)
	if err != nil {
		return 0, err
	}
	for i := 1; i <= 3; i++ {
		if order := numericOrder(am[i], bm[i]); order != 0 {
			return order, nil
		}
	}
	if am[4] == bm[4] {
		return 0, nil
	}
	if am[4] == "" {
		return 1, nil
	}
	if bm[4] == "" {
		return -1, nil
	}
	aParts, bParts := strings.Split(am[4], "."), strings.Split(bm[4], ".")
	for i := 0; i < len(aParts) && i < len(bParts); i++ {
		x, y := aParts[i], bParts[i]
		if x == y {
			continue
		}
		xNumeric, yNumeric := digitsOnly(x), digitsOnly(y)
		if xNumeric && yNumeric {
			return numericOrder(x, y), nil
		}
		if xNumeric {
			return -1, nil
		}
		if yNumeric {
			return 1, nil
		}
		if x < y {
			return -1, nil
		}
		return 1, nil
	}
	if len(aParts) < len(bParts) {
		return -1, nil
	}
	return 1, nil
}
