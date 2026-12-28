package admin

import "testing"

func TestEditDeltaReconcilesStakeAndPayout(t *testing.T) {
	cases := []struct {
		name                                     string
		oldStake, newStake, oldPayout, newPayout uint64
		direction                                string
		amount                                   uint64
	}{
		{"higher stake", 100, 300, 0, 0, "debit", 200},
		{"lower stake", 300, 100, 0, 0, "credit", 200},
		{"won to lost", 100, 100, 750, 0, "debit", 750},
		{"lost to won", 100, 100, 0, 750, "credit", 750},
		{"combined correction", 300, 100, 2250, 750, "debit", 1300},
		{"no balance change", 100, 100, 0, 0, "credit", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			direction, amount := editDelta(c.oldStake, c.newStake, c.oldPayout, c.newPayout)
			if direction != c.direction || amount != c.amount {
				t.Fatalf("got %s %d, want %s %d", direction, amount, c.direction, c.amount)
			}
		})
	}
}
