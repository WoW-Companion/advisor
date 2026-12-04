package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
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

// Plan.lua is written before Digest.lua, and a rebuild of the same capture rewrites neither.
func TestWriteDigestWritesPlanFirst(t *testing.T) {
	cfg := syntheticGame(t, 3, 31)
	cfg.SkipUnchanged = true
	out, err := WriteDigest(cfg, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Wrote) != 2 || filepath.Base(out.Wrote[0]) != "Plan.lua" || filepath.Base(out.Wrote[1]) != "Digest.lua" {
		t.Errorf("Wrote = %v, want Plan.lua then Digest.lua", out.Wrote)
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
		keepResults(nil)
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
			keepResults(nil)
		}
		out, err := WriteDigest(cfg, "")
		if err != nil {
			b.Fatal(err)
		}
		b.Logf("run %d (%d bytes): Plan.lua after %v, total %v: %v", i, st.Size(), out.PlanTook, out.Took, out.Phases)
	}
}
