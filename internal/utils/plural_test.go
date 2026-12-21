package utils

import "testing"

func TestPlural(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "0 days"},
		{1, "1 day"},
		{2, "2 days"},
		{-1, "-1 days"},
	}
	for _, tt := range tests {
		if got := Plural(tt.n, "day"); got != tt.want {
			t.Errorf("Plural(%d, day) = %q, want %q", tt.n, got, tt.want)
		}
	}
}
