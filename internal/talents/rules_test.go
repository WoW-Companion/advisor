package talents

import "testing"

func TestPointsAtLevel(t *testing.T) {
	for _, c := range []struct{ level, want int }{{1, 0}, {9, 0}, {10, 1}, {11, 2}, {30, 21}, {60, 51}} {
		if got := PointsAtLevel(c.level); got != c.want {
			t.Errorf("PointsAtLevel(%d) = %d, want %d", c.level, got, c.want)
		}
	}
}

func TestTierPoints(t *testing.T) {
	for _, c := range []struct{ tier, want int }{{0, 0}, {1, 0}, {2, 5}, {5, 20}, {7, 30}, {8, 0}} {
		if got := TierPoints(c.tier); got != c.want {
			t.Errorf("TierPoints(%d) = %d, want %d", c.tier, got, c.want)
		}
	}
}

func TestClassRoleSpecs(t *testing.T) {
	if got := ClassRoleSpecs("druid", "tank"); len(got) != 1 || got[0] != "Feral Combat" {
		t.Errorf("druid tank = %v", got)
	}
	if got := ClassRoleSpecs("Hunter", "healer"); len(got) != 0 {
		t.Errorf("hunter healer = %v", got)
	}
	for _, c := range Classes {
		if LevelingSpec(c) == "" {
			t.Errorf("no leveling spec for %s", c)
		}
	}
}

func TestEarliestTierLevel(t *testing.T) {
	for _, c := range []struct{ tier, want int }{{0, 0}, {1, 10}, {2, 15}, {3, 20}, {7, 40}, {8, 0}} {
		if got := EarliestTierLevel(c.tier); got != c.want {
			t.Errorf("EarliestTierLevel(%d) = %d, want %d", c.tier, got, c.want)
		}
	}
}
