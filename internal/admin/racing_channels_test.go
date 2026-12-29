package admin

import "testing"

func boolPointer(value bool) *bool { return &value }

func TestSelectRacingChannel(t *testing.T) {
	tests := []struct {
		name           string
		central, local bool
		requestCentral *bool
		requestLocal   *bool
		wantCentral    bool
		wantLocal      bool
		wantError      bool
	}{
		{"switch to local", true, false, nil, boolPointer(true), false, true, false},
		{"switch to central", false, true, boolPointer(true), nil, true, false, false},
		{"keep current channel", true, false, nil, nil, true, false, false},
		{"reject disabling last channel", true, false, boolPointer(false), nil, false, false, true},
		{"reject enabling both", true, false, boolPointer(true), boolPointer(true), false, false, true},
		{"reject disabling both", true, false, boolPointer(false), boolPointer(false), false, false, true},
		{"accept explicit exclusive pair", true, false, boolPointer(false), boolPointer(true), false, true, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			central, local, err := selectRacingChannel(test.central, test.local, test.requestCentral, test.requestLocal)
			if central != test.wantCentral || local != test.wantLocal || (err != nil) != test.wantError {
				t.Fatalf("got central=%t local=%t err=%v", central, local, err)
			}
		})
	}
}
