package glob

import "testing"

func TestMatch(t *testing.T) {
	tests := []struct {
		pattern string
		s       string
		want    bool
	}{
		{"", "", true},
		{"*", "", true},
		{"**", "", true},
		{"***", "", true},
		{"*", "a", true},
		{"**", "a", true},
		{"***", "a", true},
		{"*", "abcd", true},
		{"**", "abcd", true},
		{"****", "abcd", true},
		{"****d", "abcd", true},
		{"a****", "abcd", true},
		{"a****d", "abcd", true},
		{"****c", "abcd", false},
		{"abc", "abc", true},
		{"abc", "abcd", false},
		{"abc", "dabc", false},
		{"abc", "dabcd", false},
		{"*abc", "dabc", true},
		{"*abc", "dabcd", false},
		{"abc*", "abcd", true},
		{"abc*", "dabcd", false},
		{"*abc*", "abc", true},
		{"*abc*", "dabc", true},
		{"*abc*", "abcd", true},
		{"*abc*", "dabcd", true},
		{"*c*", "this is a test", false},
		{"*e*", "this is a test", true},
		{"som*thing", "something", true},
		{"som*thing", "someeeething", true},
		{"som*thing", "som thing", true},
		{"som*thing", "somabcthing", true},
		{"som*thing", "somthing", true},
		{"s*a" + repeat("*s", 8), repeat("s", 10) + "a" + repeat("s", 10), true},
		{"s" + repeat("*s", 8), repeat("s", 10) + "a" + repeat("s", 10), true},
		{repeat("s*", 8) + "a*s", repeat("s", 10) + "a" + repeat("s", 10), true},
		{repeat("s*", 8) + "a", repeat("s", 30), false},
		{"*", "///", true},
		{"*", "/asdf//", true},
		{"/*sdf/*/*", "/asdf//", true},
		{"/*sdf/*", "/asdf//", true},
		{"ABC", "abc", true},
		{"ÜBER", "über", false},
	}
	for _, tt := range tests {
		if got := Match(tt.pattern, tt.s); got != tt.want {
			t.Errorf("Match(%q, %q) = %v, want %v", tt.pattern, tt.s, got, tt.want)
		}
	}
}

func TestMatchAny(t *testing.T) {
	tests := []struct {
		patterns []string
		s        string
		want     bool
	}{
		{[]string{"*waw", "wew*", "wow", "www"}, "wow", true},
		{[]string{"*waw", "wew*", "www"}, "wow", false},
		{[]string{"w*w", "www"}, "wow", true},
	}
	for _, tt := range tests {
		if got := MatchAny(tt.patterns, tt.s); got != tt.want {
			t.Errorf("MatchAny(%v, %q) = %v, want %v", tt.patterns, tt.s, got, tt.want)
		}
	}
}

func repeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}
