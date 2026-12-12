package service

import "testing"

func TestStartTypeName(t *testing.T) {
	cases := map[uint32]string{
		2:      "auto",
		3:      "manual",
		4:      "disabled",
		0:      "unknown",
		0xffff: "unknown",
	}
	for input, want := range cases {
		if got := startTypeName(input); got != want {
			t.Errorf("startTypeName(%d) = %q, want %q", input, got, want)
		}
	}
}
