package ask

import (
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/store"
)

func TestNamedTrainerFacts(t *testing.T) {
	ds := store.NewDir("../../testdata/places_snapshot")
	for _, tc := range []struct{ q, want string }{
		{"Where is Hanashi the weapon master?", "- Hanashi: a Horde Weapon Master, in Orgrimmar"},
		{"where is Shurome?", "- Master Mycologist Shurome: teaches Alchemy Expert, Alchemy Artisan, in Emerald Sanctuary, Felwood"},
		{"Where can I find Godan the enchanter?", "- Godan: teaches Enchanting Journeyman, in Orgrimmar (Horde)"},
	} {
		if got := NamedTrainerFacts(ds, tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("NamedTrainerFacts(%q) = %q, want %q", tc.q, got, tc.want)
		}
	}
	for _, q := range []string{"Where is Hogger?", "How good is Hanashi?", "Which weapon should I train?", "Where is the alchemy trainer?"} {
		if got := NamedTrainerFacts(ds, q); got != "" {
			t.Errorf("NamedTrainerFacts(%q) = %q, want none", q, got)
		}
	}
	if got := NamedTrainerFacts(nil, "Where is Hanashi?"); got != "" {
		t.Errorf("NamedTrainerFacts(nil store) = %q, want none", got)
	}
}
