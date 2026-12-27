package client

import "testing"

func TestSourceSlotRanges(t *testing.T) {
	cases := []struct {
		stage, key string
		bet, valid bool
	}{
		{"741", "001", true, true},
		{"741", "255", true, true},
		{"741", "256", true, false},
		{"741", "s001", false, false},
		{"771", "001", true, true},
		{"771", "s255", false, true},
		{"762", "j01", true, true},
		{"762", "j50", true, true},
		{"762", "j51", true, false},
	}
	for _, test := range cases {
		bet, valid := sourceSlot(test.stage, test.key)
		if bet != test.bet || valid != test.valid {
			t.Errorf("sourceSlot(%q, %q) = (%v, %v), want (%v, %v)", test.stage, test.key, bet, valid, test.bet, test.valid)
		}
	}
}
