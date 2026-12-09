package gitcli

import "testing"

func TestParseNumstat(t *testing.T) {
	out := []byte("10\t5\tfile.go\n3 2\tother.go\n-\t-\tbinary.png\n\n1\t0\n")
	got := parseNumstat(out)
	want := uint32(10 + 5 + 3 + 2 + 1)
	if got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}
