package textutil

import "testing"

func TestTitle(t *testing.T) {
	cases := map[string]string{
		"hello world": "Hello World",
		"  room one ": "Room One",
		"":            "",
	}
	for in, want := range cases {
		if got := Title(in); got != want {
			t.Fatalf("Title(%q) = %q, want %q", in, got, want)
		}
	}
}
