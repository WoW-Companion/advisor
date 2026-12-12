package server

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/WoW-Companion/advisor/internal/questie"
)

// syntheticCapture is a ForeverScribe.lua of n characters with quests each in the log.
func syntheticCapture(chars, quests int) string {
	var b strings.Builder
	b.WriteString("ForeverScribeDB = {\n[\"schema\"] = 1,\n[\"addonVersion\"] = \"0.10.1\",\n[\"chars\"] = {\n")
	for c := 0; c < chars; c++ {
		fmt.Fprintf(&b, "[\"Testrealm:Char%d\"] = { [\"snapshot\"] = {\n[\"identity\"] = { [\"name\"] = \"Char%d\", [\"realm\"] = \"Testrealm\", [\"class\"] = \"MAGE\", [\"race\"] = \"Human\" },\n[\"level\"] = %d, [\"capturedAt\"] = %d,\n[\"quests\"] = {\n", c, c, 20+c, 1700000000+c)
		for q := 0; q < quests; q++ {
			fmt.Fprintf(&b, "{ [\"questID\"] = %d, [\"title\"] = \"Quest %d\", [\"level\"] = 20, [\"zone\"] = \"Zone%d\", [\"obj\"] = { { [\"text\"] = \"Thing %d: 1/8\", [\"have\"] = 1, [\"need\"] = 8, [\"done\"] = false, [\"type\"] = \"monster\" } } },\n", 80000+c*100+q, q, q%4, q)
		}
		b.WriteString("},\n} },\n")
	}
	b.WriteString("},\n}\n")
	return b.String()
}

func syntheticGame(t testing.TB, chars, quests int) Config {
	t.Helper()
	game := t.TempDir()
	sv := filepath.Join(game, "WTF", "Account", "ACCT", "SavedVariables", "ForeverScribe.lua")
	os.MkdirAll(filepath.Dir(sv), 0o755)
	os.MkdirAll(filepath.Join(game, "Interface", "AddOns", "WoWCompanion_Digest"), 0o755)
	if err := os.WriteFile(sv, []byte(syntheticCapture(chars, quests)), 0o644); err != nil {
		t.Fatal(err)
	}
	return Config{SavedVariables: sv, Profiles: filepath.Join(t.TempDir(), "profiles.json")}
}

// Plan.lua is written before Digest.lua: first with the primary character's plan, then with all of them.
func TestWriteDigestWritesPlanFirst(t *testing.T) {
	cfg := syntheticGame(t, 3, 31)
	cfg.SkipUnchanged = true
	keepResults(nil, nil)
	out, err := WriteDigest(cfg, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Wrote) != 3 || filepath.Base(out.Wrote[0]) != "Plan.lua" || filepath.Base(out.Wrote[1]) != "Plan.lua" || filepath.Base(out.Wrote[2]) != "Digest.lua" {
		t.Errorf("Wrote = %v, want Plan.lua twice then Digest.lua", out.Wrote)
	}
	if out.CapturedAt != 1700000002 {
		t.Errorf("CapturedAt = %d", out.CapturedAt)
	}
}

// BenchmarkWriteDigest times a rebuild of a 3-character, 31-quest capture, with each phase reported:
// the first rebuild (cold) and the next ones (the shared data and results kept).
func BenchmarkWriteDigest(b *testing.B) {
	cfg := syntheticGame(b, 3, 31)
	for i := 0; i < b.N; i++ {
		keepResults(nil, nil)
		out, err := WriteDigest(cfg, "")
		if err != nil {
			b.Fatal(err)
		}
		if i == 0 {
			b.Logf("total %v: %v", out.Took, out.Phases)
		}
	}
}

// realisticCapture is syntheticCapture plus what a played account carries: trails over ten zone maps and
// observed vendors, grown to about 340 KB of SavedVariables.
func realisticCapture(chars, quests int) string {
	s := syntheticCapture(chars, quests)
	var b strings.Builder
	b.WriteString("\nWoWCompanionDB = {\n[\"trails\"] = {\n")
	for m := 0; m < 10; m++ {
		fmt.Fprintf(&b, "[%d] = { [\"v\"] = 1, [\"cells\"] = {", 1400+m)
		for c := 0; c < 900; c++ {
			fmt.Fprintf(&b, " [%d] = true,", (c*7+m*13)%10000)
		}
		b.WriteString(" } },\n")
	}
	b.WriteString("},\n[\"observed\"] = {\n[\"vendors\"] = {\n")
	for v := 0; b.Len()+len(s) < 340_000; v++ {
		fmt.Fprintf(&b, "{ [\"npc\"] = %d, [\"name\"] = \"Vendor %d\", [\"map\"] = %d, [\"x\"] = %d.5, [\"y\"] = %d.5, [\"t\"] = 1700000000, [\"items\"] = { { [\"id\"] = %d, [\"price\"] = 100 }, { [\"id\"] = %d, [\"price\"] = 250 } } },\n", 9000+v, v, 1400+v%10, v%100, (v*3)%100, 2000+v, 3000+v)
	}
	b.WriteString("},\n},\n}\n")
	return s + b.String()
}

// BenchmarkWriteDigestRealistic times a rebuild of a capture shaped like a real account (3 characters, 36
// logged quests each, trails, observed data, about 340 KB): save to Plan.lua written, per phase.
// Run it with: go test ./internal/server -run '^$' -bench Realistic -benchtime 3x -v
func BenchmarkWriteDigestRealistic(b *testing.B) {
	cfg := syntheticGame(b, 3, 36)
	if err := os.WriteFile(cfg.SavedVariables, []byte(realisticCapture(3, 36)), 0o644); err != nil {
		b.Fatal(err)
	}
	st, _ := os.Stat(cfg.SavedVariables)
	for i := 0; i < b.N; i++ {
		if i == 0 {
			keepResults(nil, nil)
		}
		out, err := WriteDigest(cfg, "")
		if err != nil {
			b.Fatal(err)
		}
		b.Logf("run %d (%d bytes): Plan.lua after %v, total %v: %v", i, st.Size(), out.PlanTook, out.Took, out.Phases)
	}
}

// planned names the characters a rebuild planned anew and those whose plans it reused.
func planned(out DigestOutput) (built, reused []string) {
	for _, p := range out.Plans {
		if p.Reused {
			reused = append(reused, p.Character)
		} else {
			built = append(built, p.Character)
		}
	}
	return built, reused
}

// A plan is reused while none of its inputs changes, and rebuilt when one does: its character's own capture,
// its addon events, the trails of a map it walked, or the QuestieDB index. Each step starts from the last.
func TestPlanReuse(t *testing.T) {
	w := smallWorld
	cfg := w.game(t, 3)
	if out, err := WriteDigest(cfg, ""); err != nil {
		t.Fatal(err)
	} else if built, _ := planned(out); len(built) != 3 {
		t.Fatalf("first rebuild planned %v, want all three", built)
	}
	newer := map[int]int{1: 1700000500}
	other := smallWorld
	other.logged++ // another index: a copy built apart
	for _, tc := range []struct {
		name  string
		save  save
		index *questie.Index
		built []string
	}{
		{name: "nothing changed", save: save{}},
		{name: "one character saved", save: save{at: newer, level: map[int]int{1: 30}}, built: []string{"Char1"}},
		{name: "a map nobody walked", save: save{at: newer, level: map[int]int{1: 30}, retrail: []int{w.home(0) + 2}}},
		{name: "a map one character walked", save: save{at: newer, level: map[int]int{1: 30}, retrail: []int{w.home(2)}}, built: []string{"Char2"}},
		{name: "an event for one character", save: save{at: newer, level: map[int]int{1: 30}, retrail: []int{w.home(2)},
			events: fmt.Sprintf("{ [\"t\"] = 1700000900, [\"ev\"] = \"abandoned\", [\"questID\"] = %d, [\"character\"] = \"Char0\" },\n", w.quest(w.home(0), 0))},
			built: []string{"Char0"}},
		{name: "another index", save: save{at: newer, level: map[int]int{1: 30}, retrail: []int{w.home(2)},
			events: fmt.Sprintf("{ [\"t\"] = 1700000900, [\"ev\"] = \"abandoned\", [\"questID\"] = %d, [\"character\"] = \"Char0\" },\n", w.quest(w.home(0), 0))},
			index: other.index(), built: []string{"Char1", "Char0", "Char2"}},
	} {
		w.write(t, cfg, 3, tc.save)
		if tc.index != nil {
			questieFor = func(string) *questie.Index { return tc.index }
		}
		out, err := WriteDigest(cfg, "")
		if err != nil {
			t.Fatal(err)
		}
		built, reused := planned(out)
		if !slices.Equal(built, tc.built) || len(built)+len(reused) != 3 {
			t.Errorf("%s: planned %v, reused %v; want %v planned", tc.name, built, reused, tc.built)
		}
	}
}

// The primary character (the one asked for, else the most recently captured) is planned first and Plan.lua is
// written with its plan before any other is planned; a character with no plan yet joins in the second write.
func TestPrimaryPlanWrittenFirst(t *testing.T) {
	w := smallWorld
	for _, tc := range []struct{ name, want string }{{"", "Char0"}, {"char2", "Char2"}} {
		cfg := w.game(t, 3)
		var writes []string
		old := writeFile
		writeFile = func(path, text string) error { writes = append(writes, text); return old(path, text) }
		out, err := WriteDigest(cfg, tc.name)
		writeFile = old
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Plans) != 3 || out.Plans[0].Character != tc.want {
			t.Fatalf("%q: planned %+v, want %s first", tc.name, out.Plans, tc.want)
		}
		if len(writes) != 2 || len(out.Wrote) != 3 || filepath.Base(out.Wrote[2]) != "Digest.lua" {
			t.Fatalf("%q: %d Plan.lua writes, wrote %v", tc.name, len(writes), out.Wrote)
		}
		for _, c := range []string{"Char0", "Char1", "Char2"} {
			first, last := strings.Contains(writes[0], `"`+c+`"`), strings.Contains(writes[1], `"`+c+`"`)
			if first != (c == tc.want) || !last {
				t.Errorf("%q: %s in the first Plan.lua %v, in the second %v", tc.name, c, first, last)
			}
		}
		if out.PlanTook <= 0 || out.PlanTook > out.Took {
			t.Errorf("%q: Plan.lua after %v of %v", tc.name, out.PlanTook, out.Took)
		}
	}
}

// When QuestieDB is installed but cannot be read, the Plan.lua already on disk stays, with a notice;
// an install that reads again drops the notice.
func TestUnreadableQuestieKeepsLastPlan(t *testing.T) {
	w := smallWorld
	cfg := w.game(t, 2)
	if _, err := WriteDigest(cfg, ""); err != nil {
		t.Fatal(err)
	}
	game := questie.GameFromSavedVariables(cfg.SavedVariables)
	planPath := filepath.Join(game, "Interface", "AddOns", "WoWCompanion_Digest", "Plan.lua")
	good, err := os.ReadFile(planPath)
	if err != nil || !strings.Contains(string(good), "{ n = 1,") || strings.Contains(string(good), "notice =") {
		t.Fatalf("first plan: %v", err)
	}
	// Now an install of a newer contract whose storage does not decode.
	db := filepath.Join(game, "Interface", "AddOns", "QuestieDB")
	os.MkdirAll(db, 0o755)
	os.WriteFile(filepath.Join(db, "QuestieDB_Forever.toc"), []byte("## Version: 9.9.9\n## X-Contract-Version: 99\n## X-Mode: baked\n"), 0o644)
	questieFor = questie.ForSavedVariables
	keepResults(nil, nil)
	w.write(t, cfg, 2, save{level: map[int]int{1: 30}})
	if _, err := WriteDigest(cfg, ""); err != nil {
		t.Fatal(err)
	}
	kept, _ := os.ReadFile(planPath)
	if !strings.Contains(string(kept), `notice = "`+questie.Notice+`"`) || strings.Count(string(kept), "{ n = ") != strings.Count(string(good), "{ n = ") {
		t.Fatalf("plan not kept with a notice:\n%.600s", kept)
	}
	if !strings.Contains(questie.Problem(cfg.SavedVariables), "contract 99 decoded badly") {
		t.Errorf("reason %q", questie.Problem(cfg.SavedVariables))
	}
}
