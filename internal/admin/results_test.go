package admin

import (
	"math"
	"testing"
)

func TestPayoutFor(t *testing.T) {
	cases := []struct {
		stake, rate, want uint64
		valid             bool
	}{
		{100, 750, 750, true},
		{300, 750, 2250, true},
		{200, 0, 0, true},
		{0, 750, 0, false},
		{150, 750, 0, false},
		{math.MaxUint64 - (math.MaxUint64 % 100), math.MaxUint64, 0, false},
	}
	for _, c := range cases {
		got, err := payoutFor(c.stake, c.rate)
		if (err == nil) != c.valid || (c.valid && got != c.want) {
			t.Errorf("payoutFor(%d,%d)=(%d,%v), want (%d,valid=%v)", c.stake, c.rate, got, err, c.want, c.valid)
		}
	}
}

func TestValidateRules(t *testing.T) {
	valid := resultInput{SourceRef: "official-2025-01", Rules: []payoutRule{{BetTypeCode: "2", CombinationKey: "3", PayoutYen: 750}}}
	if err := validateRules(valid); err != nil {
		t.Fatal(err)
	}
	valid.Rules = append(valid.Rules, valid.Rules[0])
	if err := validateRules(valid); err == nil {
		t.Fatal("duplicate rule accepted")
	}
}
