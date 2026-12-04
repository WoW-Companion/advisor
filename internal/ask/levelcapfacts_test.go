package ask

import (
	"strings"
	"testing"
)

// TestZoneHandoffAndLevelCapAsks: the hand-off and level-cap phrasings that once reached the model with no line, and the near questions that must not get one.
func TestZoneHandoffAndLevelCapAsks(t *testing.T) {
	for _, tc := range []struct {
		q, mark string // mark "" means no zone, route or preparation line at all
	}{
		{"I'm done with Hillsbrad Foothills, where next?", zoneOrderFact[:14]},
		{"After Redridge, which zone next?", zoneOrderFact[:14]},
		{"Done with Ashenvale, what's next?", zoneOrderFact[:14]},
		{"Which zone follows Stonetalon Mountains?", zoneOrderFact[:14]},
		{"Which zone is the hand-off from Redridge Mountains?", zoneOrderFact[:14]},
		{"Is it time to leave the Barrens at level 25?", zoneOrderFact[:14]},
		{"When should I start Silithus?", zoneOrderFact[:14]},
		{"I'm level 38, should I go to Tanaris or Feralas?", zoneLevelFact[:12]},
		{"Best questing zone 45-50?", zoneLevelFact[:12]},
		{"Is Winterspring worth it at 55?", zoneLevelFact[:12]},
		{"What should I do before level 60?", "Level 60 preparation:"},
		{"What do I need to get ready for level 60?", "Level 60 preparation:"},
		{"How do I prepare for Molten Core?", "Level 60 preparation:"},
		{"What is the first thing to do when I hit 60?", "Level 60 preparation:"},
		{"What do I need to do at 60 before raiding?", "Level 60 preparation:"},
		{"When can I go to Orgrimmar?", ""},
		{"What should I do first in Ashenvale?", ""},
		{"How do I prepare for a dungeon?", ""},
		{"Where do I train riding at 60?", ""},
	} {
		got := LimitFacts(tc.q)
		if tc.mark == "" {
			for _, m := range []string{"Zone levels:", "Leveling route:", "Level 60 preparation:"} {
				if strings.Contains(got, m) {
					t.Errorf("%q: wrongly has %q", tc.q, m)
				}
			}
			continue
		}
		if !strings.Contains(got, tc.mark) {
			t.Errorf("%q: no %q line in %q", tc.q, tc.mark, got)
		}
	}
	if got := LimitFacts("What do I need to do at 60 before raiding?"); strings.Contains(got, "Quest prerequisites") {
		t.Errorf("a level-cap question got the quest prerequisite line")
	}
}

// TestDarkPortalAndContinentAsks: the Dark Portal is no capital's portal row, and a trip to Outland or a continent is answered from the transport list.
func TestDarkPortalAndContinentAsks(t *testing.T) {
	if got := LimitFacts("Where is the Dark Portal?"); strings.Contains(got, "Capital city services:") {
		t.Errorf("the Dark Portal got the capital city line")
	}
	for _, q := range []string{"Where is the Dark Portal?", "How do I get to Outland?", "How do I get to Kalimdor as Alliance?"} {
		if got := TransportListFacts(q); !strings.Contains(got, "Dark Portal") || !strings.Contains(got, "Boat from Menethil Harbor to Auberdine") {
			t.Errorf("%q: transport list missing: %q", q, got)
		}
	}
	if got := TransportListFacts("How do I get from Orgrimmar to Undercity?"); got != "" {
		t.Errorf("a zone-to-zone route question got the transport list")
	}
	if got := TransportListFacts("How do I get to Ashenvale in Kalimdor?"); got != "" {
		t.Errorf("a trip to a zone got the transport list")
	}
}

// TestConsumableNeedAsk: "what flasks do I need" asks which to bring, like "what flasks do I use".
func TestConsumableNeedAsk(t *testing.T) {
	if !consumableEffectAsk.MatchString("What flasks do I need at level 60?") {
		t.Errorf("a flask question with \"need\" is no consumable question")
	}
}
