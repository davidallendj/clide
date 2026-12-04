package deps

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	packageName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)
	label       = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`)
	stable      = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
)

func ValidName(name string) bool { return packageName.MatchString(name) }
func ValidABI(abi string) bool   { return label.MatchString(abi) }

type version [3]uint64

func parseVersion(s string) (version, error) {
	var v version
	match := stable.FindStringSubmatch(s)
	if match == nil {
		return v, fmt.Errorf("invalid release %q: expected MAJOR.MINOR.PATCH", s)
	}
	for i := range v {
		n, err := strconv.ParseUint(match[i+1], 10, 64)
		if err != nil {
			return v, fmt.Errorf("invalid release %q: %w", s, err)
		}
		v[i] = n
	}
	return v, nil
}

func (v version) less(other version) bool {
	for i, n := range v {
		if n != other[i] {
			return n < other[i]
		}
	}
	return false
}

func constraint(s string) (func(version) bool, error) {
	if s == "*" {
		return func(version) bool { return true }, nil
	}
	min, err := parseVersion(strings.TrimPrefix(s, "^"))
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(s, "^") {
		return func(v version) bool { return v == min }, nil
	}
	// Caret ranges keep the first nonzero component fixed, with ^0.0.x exact.
	last := 0
	for last < len(min)-1 && min[last] == 0 {
		last++
	}
	return func(v version) bool {
		if v.less(min) {
			return false
		}
		for i := 0; i <= last; i++ {
			if v[i] != min[i] {
				return false
			}
		}
		return true
	}, nil
}
