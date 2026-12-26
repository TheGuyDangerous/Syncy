package core

import "testing"

func TestFolderRules(t *testing.T) {
	cases := []struct {
		direction       SyncDirection
		paused          bool
		sends, receives bool
	}{
		{SendReceive, false, true, true},
		{SendOnly, false, true, false},
		{ReceiveOnly, false, false, true},
		{SendReceive, true, false, false},
		{SendOnly, true, false, false},
		{ReceiveOnly, true, false, false},
		{"unknown", false, false, false},
	}
	for _, c := range cases {
		f := Folder{Direction: c.direction, Paused: c.paused}
		if f.Sends() != c.sends || f.Receives() != c.receives {
			t.Errorf("%q paused=%v: sends=%v receives=%v", c.direction, c.paused, f.Sends(), f.Receives())
		}
	}
}
