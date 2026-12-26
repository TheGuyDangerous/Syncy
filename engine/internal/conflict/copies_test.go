package conflict

import (
	"testing"
	"time"
)

func TestIsCopyOf(t *testing.T) {
	copyOf := func(name string) string { return ConflictName(name, "ABCDEFGHIJ", time.Unix(0, 0)) }
	cases := []struct {
		copy, original string
		want           bool
	}{
		{copyOf("deep/doc.txt"), "deep/doc.txt", true},
		{copyOf("no ending"), "no ending", true},
		{copyOf(".hidden"), ".hidden", true},
		{copyOf("doc.txt"), "doc.md", false},
		{copyOf("doc.txt"), "other/doc.txt", false},
		{"doc.txt", "doc.txt", false},
	}
	for _, c := range cases {
		if got := IsCopyOf(c.copy, c.original); got != c.want {
			t.Errorf("IsCopyOf(%q, %q) = %v, want %v", c.copy, c.original, got, c.want)
		}
	}
}
