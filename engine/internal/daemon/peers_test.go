package daemon

import (
	"slices"
	"testing"
)

func roundsUntilContact(t *peerTable) (rounds int) {
	for !t.begin("x") {
		t.nextRound()
		rounds++
	}
	return rounds
}

func TestPauseGrowsAfterFailuresAndEndsWithAContact(t *testing.T) {
	table := newPeerTable()
	var pauses []int
	for range 5 {
		pauses = append(pauses, roundsUntilContact(table))
		table.end("x", false)
	}
	if want := []int{0, 2, 4, 8, 8}; !slices.Equal(pauses, want) {
		t.Errorf("rounds before each contact = %v, want %v", pauses, want)
	}
	table.reached("x")
	if got := roundsUntilContact(table); got != 0 {
		t.Errorf("waited %d rounds for a device that just connected", got)
	}
	table.end("x", true)
	if got := roundsUntilContact(table); got != 0 {
		t.Errorf("waited %d rounds after a good contact", got)
	}
}

func TestNewAddressEndsThePause(t *testing.T) {
	table := newPeerTable()
	table.found("x", []string{"old"})
	table.begin("x")
	table.end("x", false)
	if table.found("x", []string{"old"}) || table.begin("x") {
		t.Fatal("the same address should not end the pause")
	}
	if !table.found("x", []string{"new"}) || !table.begin("x") {
		t.Fatal("a new address should end the pause")
	}
	table.found("x", []string{"newer"})
	table.end("x", false)
	if !table.begin("x") {
		t.Error("a contact at the old address should not delay the new one")
	}
}

func TestDeviceThatReturnsDuringAFailingContactIsContactedAgain(t *testing.T) {
	table := newPeerTable()
	table.begin("x")
	table.reached("x")
	if table.begin("x") {
		t.Fatal("two contacts at the same time")
	}
	if !table.end("x", false) || !table.begin("x") {
		t.Error("the return of the device was missed")
	}
	if table.end("x", true) {
		t.Error("contacted a third time without a reason")
	}
}

func TestAddressesOfAGoneDeviceAreForgotten(t *testing.T) {
	table := newPeerTable()
	table.found("x", []string{"b", "a"})
	for range forgetAfterRounds {
		table.nextRound()
	}
	if got := table.addresses("x"); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("addresses = %v, want both", got)
	}
	table.nextRound()
	if got := table.addresses("x"); got != nil {
		t.Errorf("addresses = %v, want none", got)
	}
}
