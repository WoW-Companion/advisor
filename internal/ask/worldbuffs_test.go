package ask

import "testing"

func TestWorldBuffAsked(t *testing.T) {
	for _, tc := range []struct {
		q    string
		want bool
	}{
		{"How long does Rallying Cry of the Dragonslayer last?", true},
		{"where do I find a Songflower in Felwood?", true},
		{"how do I get the Dire Maul buff?", true},
		{"what is the Dire Maul tribute?", true},
		{"do world buffs disappear when I die?", true},
		{"what does Sayge's Dark Fortune give?", true},
		{"which Darkmoon Faire cards turn in for a trinket?", true},
		{"when does a warrior learn Rallying Cry?", false},
		{"at what level do druids learn Maul?", false},
		{"when is the Darkmoon Faire?", false},
		{"who is the Warchief of the Horde?", false},
		{"what level is Dire Maul?", false},
	} {
		if got := worldBuffAsked(tc.q); got != tc.want {
			t.Errorf("worldBuffAsked(%q) = %v, want %v", tc.q, got, tc.want)
		}
	}
}
