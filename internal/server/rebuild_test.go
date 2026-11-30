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
