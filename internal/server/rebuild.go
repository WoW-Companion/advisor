package server

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/digest"
	"github.com/WoW-Companion/advisor/internal/route"
	"github.com/WoW-Companion/advisor/internal/unlock"
)

// Phase names, in the order WriteDigest runs them, as DigestOutput.Phases keys.
const (
	PhaseLoad   = "load"   // reading the capture and the shared data (QuestieDB index, dataset)
	PhaseMerge  = "merge"  // attaching profiles and totals to each character
	PhasePlan   = "plan"   // building each character's route
	PhaseDigest = "digest" // building each character's digest
	PhaseWrite  = "write"  // Plan.lua, then Digest.lua
)

// built is one character's result of a rebuild.
type built struct {
	plan route.Plan
	dig  digest.Digest
}

// results keeps the last rebuild's per-character results, so a rebuild whose inputs did not change
// (a play style saved, a save of another character that the others' plans do not read) reuses them.
// Only the newest generation is kept.
var results struct {
	sync.Mutex
	m map[string]built
}

func cachedResult(key string) (built, bool) {
	results.Lock()
	defer results.Unlock()
	b, ok := results.m[key]
	return b, ok
}

func keepResults(m map[string]built) {
	results.Lock()
	results.m = m
	results.Unlock()
}

// stampOf names a file's size and time, "" when it is missing.
func stampOf(path string) string {
	if path == "" {
		return ""
	}
	fi, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d:%d", fi.Size(), fi.ModTime().UnixNano())
}

// resultKey is the identity of one character's result: the character as merged, every captured
// character (the plan reads them for mail), the files and dataset the advice reads, and the
// minute (the plan ages a captured wait by it). "" when it cannot be named: nothing is reused.
func resultKey(cfg Config, c character.Character, others []character.Character, extra string, now time.Time) string {
	h := sha256.New()
	enc := json.NewEncoder(h)
	if enc.Encode(c) != nil || enc.Encode(others) != nil {
		return ""
	}
	fmt.Fprintf(h, "|%s|%s|%s|%s|%s|%d|%s|%s|%s", extra, stampOf(unlock.AddonSV(cfg.SavedVariables)), stampOf(unlock.LocalPath()),
		cfg.Dataset, stampOf(cfg.Dataset), now.Unix()/60, cfg.PendingBuild, cfg.PendingReason, fmt.Sprint(cfg.PendingPublished))
	return fmt.Sprintf("%x", h.Sum(nil))
}
