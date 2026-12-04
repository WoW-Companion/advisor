package ask

import (
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
)

func TestPetSpellAlias(t *testing.T) {
	for _, tc := range []struct {
		q, class, want string
	}{
		{"When do I learn to revive my pet?", "HUNTER", "When do I learn to Revive Pet?"},
		{"When can I heal my pet?", "HUNTER", "When can I Mend Pet?"},
		{"When can I call my pet?", "", "When can I Call Pet?"},
		{"When do I get my first pet?", "HUNTER", "When do I get my Tame Beast?"},
		{"When can I tame beasts as a hunter?", "", "When can I Tame Beast beasts as a hunter?"},
		{"When can I tame beasts as a hunter?", "MAGE", "When can I Tame Beast beasts as a hunter?"}, // the question names the hunter
		{"When can I heal my pet?", "WARLOCK", "When can I heal my pet?"},                            // no hunter: a warlock's imp is no hunter pet
		{"When do I get my first pet?", "WARLOCK", "When do I get my first pet?"},
		{"What level is Tame Beast?", "HUNTER", "What level is Tame Beast?"},
		{"What level is a warlock's Revive?", "WARLOCK", "What level is a warlock's Revive?"},
	} {
		if got := petSpellAlias(character.Character{Class: tc.class}, tc.q); got != tc.want {
			t.Errorf("%q (%s): %q, want %q", tc.q, tc.class, got, tc.want)
		}
	}
}

func TestFlightAndStartWordings(t *testing.T) {
	for _, tc := range []struct {
		q     string
		flt   bool
		start bool
	}{
		{"How many hops is the flight from Stormwind to Booty Bay?", true, false},
		{"Do I fly through Thunder Bluff to reach Camp Taurajo?", true, false},
		{"Is there a direct flight from Orgrimmar to Gadgetzan?", true, false},
		{"Can a tauren start in Durotar?", false, true},
		{"Do all races start in the same place?", false, true},
		{"What is the first quest an orc gets?", false, true},
		{"Which quest do I do first as a troll?", false, true},
		{"Where do I go after Northshire?", false, true},
		{"Do orcs start with a flight path?", true, false}, // a flight path: no start-area line needed
		{"I killed the bats in the cave and flew home", false, false},
		{"Which quest do I do first in Westfall?", false, false},
	} {
		if got := flightPathAsk.MatchString(tc.q); got != tc.flt {
			t.Errorf("%q: flight path question %v, want %v", tc.q, got, tc.flt)
		}
		if got := startAreaQuestion(tc.q); got != tc.start {
			t.Errorf("%q: start area question %v, want %v", tc.q, got, tc.start)
		}
	}
}
