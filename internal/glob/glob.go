package glob

import "strings"

// Match reports whether s matches pattern. Only '*' is a wildcard and it
// matches any sequence of bytes, including '/'. Matching is ASCII
// case-insensitive, mirroring the previous implementation.
func Match(pattern, s string) bool {
	if i := strings.IndexByte(pattern, '*'); i >= 0 {
		if !(i <= len(s) && equalFoldASCII(s[:i], pattern[:i])) {
			return false
		}
		rest := pattern[i+1:]
		for end := 0; end <= len(s); end++ {
			if Match(rest, s[end:]) {
				return true
			}
		}
		return false
	}
	return equalFoldASCII(pattern, s)
}

// MatchAny reports whether s matches any of patterns.
func MatchAny(patterns []string, s string) bool {
	for _, pattern := range patterns {
		if Match(pattern, s) {
			return true
		}
	}
	return false
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
