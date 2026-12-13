package proc

import (
	"context"
	"testing"
)

func TestTailLines(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want string
	}{
		{"a\nb\nc\n", 2, "b\nc"},
		{"only\n", 5, "only"},
		{"", 3, ""},
		{"a\nb", 1, "b"},
	}
	for _, c := range cases {
		if got := TailLines(c.in, c.n); got != c.want {
			t.Errorf("TailLines(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
		}
	}
}

func TestRunSurfacesFailures(t *testing.T) {
	// A binary that cannot be started must surface as an error.
	if err := Run(context.Background(), "tubetap-no-such-binary", nil, true); err == nil {
		t.Error("expected error for missing binary")
	}
}
