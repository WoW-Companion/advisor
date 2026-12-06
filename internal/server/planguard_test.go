package server

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/route"
)

// emptyIndex is a Questie index that knows no quest: every plan built from it has no steps.
func emptyIndex() *questie.Index {
	return &questie.Index{DB: "empty", Quests: map[int]*questie.Quest{}, Npcs: map[int]questie.Entity{},
		Objects: map[int]questie.Entity{}, Items: map[int]questie.Item{}, Areas: map[int]questie.Area{}}
}

// planBlock is Char0's block of the Plan.lua a rebuild wrote.
func planBlock(t *testing.T, cfg Config) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(filepath.Dir(cfg.SavedVariables), "..", "..", "..", "..", "Interface", "AddOns", "WoWCompanion_Digest", "Plan.lua"))
	if err != nil {
		t.Fatal(err)
	}
	blk, ok := route.Blocks(string(b))[route.KeyOf("Char0")]
	if !ok {
		t.Fatalf("no block for Char0:\n%.400s", b)
	}
	return blk
}

func rebuild(t *testing.T, cfg Config, ix *questie.Index) {
	t.Helper()
	questieFor = func(string) *questie.Index { return ix }
	keepResults(nil, nil)
	if _, err := WriteDigest(cfg, ""); err != nil {
		t.Fatal(err)
	}
}

// An empty plan is never written without a notice, whatever made it empty; a good block already on disk
// stays, and without one the empty plan says why. Run with no dataset (cfg.Dataset ""), as in the failure
// that wrote empty plans over good ones.
func TestEmptyPlanNeverWithoutNotice(t *testing.T) {
	w := smallWorld
	good := w.index()
	for _, c := range []struct {
		name    string
		data    bool // a dataset directory is configured
		ix      *questie.Index
		capture func(string) string
		reason  string
	}{
		{"no dataset", false, emptyIndex(), nil, "no game data downloaded yet"},
		{"no quest index", true, nil, nil, "no quest data"},
		{"no level", true, good, func(s string) string {
			return regexp.MustCompile(`\["level"\] = \d+, \["capturedAt"\]`).ReplaceAllString(s, `["capturedAt"]`)
		}, "the capture has no level"},
	} {
		for _, hadGood := range []bool{true, false} {
			name := c.name + map[bool]string{true: ", last plan on disk", false: ", none on disk"}[hadGood]
			t.Run(name, func(t *testing.T) {
				cfg := w.game(t, 1)
				if c.data {
					cfg.Dataset = t.TempDir()
				}
				if hadGood {
					rebuild(t, cfg, good)
					if b := planBlock(t, cfg); !route.Good(b) || strings.Contains(b, "notice =") {
						t.Fatalf("first plan:\n%.300s", b)
					}
				}
				if c.capture != nil {
					raw, _ := os.ReadFile(cfg.SavedVariables)
					os.WriteFile(cfg.SavedVariables, []byte(c.capture(string(raw))), 0o644)
				}
				rebuild(t, cfg, c.ix)
				b := planBlock(t, cfg)
				if !strings.Contains(b, `notice = "`) {
					t.Fatalf("a plan went out with no notice:\n%.400s", b)
				}
				if !strings.Contains(b, c.reason) {
					t.Errorf("notice does not say why (%q):\n%.300s", c.reason, b)
				}
				if kept := route.Good(b); kept != hadGood {
					t.Errorf("last plan kept = %v, want %v", kept, hadGood)
				}
			})
		}
	}
}

// A dataset for another build than the game's plans, and says so in the plan's notice.
func TestOlderDatasetPlanCarriesMismatchNotice(t *testing.T) {
	w := smallWorld
	cfg := w.game(t, 1)
	cfg.Dataset = t.TempDir()
	os.WriteFile(filepath.Join(cfg.Dataset, "manifest.json"), []byte(`{"game_build":"1.60.1.71139"}`), 0o644)
	raw, _ := os.ReadFile(cfg.SavedVariables)
	os.WriteFile(cfg.SavedVariables, []byte(strings.Replace(string(raw), `["addonVersion"] = "0.10.1",`, `["addonVersion"] = "0.10.1", ["client"] = { ["version"] = "1.60.1", ["build"] = "71309" },`, 1)), 0o644)
	rebuild(t, cfg, w.index())
	b := planBlock(t, cfg)
	if !route.Good(b) || !strings.Contains(b, `notice = "Dataset is build 1.60.1.71139, game is 71309; advice may miss changes from the patch"`) {
		t.Fatalf("plan lacks the mismatch notice:\n%.400s", b)
	}
}
