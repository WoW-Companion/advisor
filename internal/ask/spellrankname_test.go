package ask

import "testing"

func TestSpellRankAfter(t *testing.T) {
	for _, tc := range []struct {
		q, spell string
		want     int
	}{
		{"When does a priest get Renew III?", "renew", 3},
		{"At what level do I learn Fireball VI?", "fireball", 6},
		{"What is the level requirement for Mind Blast IV?", "mind blast", 4},
		{"Fireball vi", "fireball", 0},           // lower case is no numeral
		{"Fireball Tier II gear", "fireball", 0}, // the numeral must follow the name straight away
		{"Is Mind Blast worth it? IV", "mind blast", 0},
		{"Which Renew is best, Renew V or Renew VI?", "renew", 5},
		{"Renew", "renew", 0},
	} {
		if got := spellRankAfter(tc.q, tc.spell); got != tc.want {
			t.Errorf("%q %q: rank %d, want %d", tc.q, tc.spell, got, tc.want)
		}
	}
}
