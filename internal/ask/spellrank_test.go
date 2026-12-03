package ask

import "testing"

func TestAskedRank(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want int
	}{
		{"What level is Frostbolt rank 3?", 3},
		{"the 4th rank of Smite", 4},
		{"Rank III of Lesser Healing Wave", 3},
		{"rank xii of Fireball", 12},
		{"the second rank of Fire Blast", 2},
		{"rank nine of Regrowth", 9},
		{"Rank I of Heal?", 1},
		{"I think rank I can learn it at 10", 0},
		{"What level is Frostbolt?", 0},
	} {
		if got := askedRank(tc.q); got != tc.want {
			t.Errorf("askedRank(%q) = %d, want %d", tc.q, got, tc.want)
		}
	}
}

func TestAskedLevel(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want int
	}{
		{"What spells does a level 20 mage learn at the trainer?", 20},
		{"What does a level 12 rogue learn?", 12},
		{"What do I learn at level 40?", 40},
		{"What level is Frostbolt?", 0},
	} {
		if got := askedLevel(tc.q); got != tc.want {
			t.Errorf("askedLevel(%q) = %d, want %d", tc.q, got, tc.want)
		}
	}
}
