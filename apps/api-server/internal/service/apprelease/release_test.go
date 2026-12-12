package apprelease

import "testing"

func TestNextVersion(t *testing.T) {
	cases := map[string]string{
		"":       "0.1.1",
		"0.1.1":  "0.1.2",
		"v1.2.9": "1.2.10",
		"2.0.0":  "2.0.1",
	}
	for in, want := range cases {
		if got := NextVersion(in); got != want {
			t.Fatalf("NextVersion(%q)=%q want %q", in, got, want)
		}
	}
}
