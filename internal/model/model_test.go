package model

import "testing"

func TestCanSignup(t *testing.T) {
	cases := []struct{ quota, signups int; want bool }{
		{10, 0, true}, {10, 9, true}, {10, 10, false}, {10, 11, false},
	}
	for _, c := range cases {
		if got := CanSignup(c.quota, c.signups); got != c.want {
			t.Errorf("CanSignup(%d,%d)=%v want %v", c.quota, c.signups, got, c.want)
		}
	}
}
