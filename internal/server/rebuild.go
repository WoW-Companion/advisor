package server

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/digest"
	"github.com/WoW-Companion/advisor/internal/dungeonjournal"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/route"
	"github.com/WoW-Companion/advisor/internal/unlock"
)

// Phase names, as DigestOutput.Phases keys; PhaseOrder is the order the rebuild log line names them in.
const (
	PhaseLoad   = "load"   // reading the capture, the dataset and the addon's save (events, trails, XP)
	PhaseIndex  = "index"  // the QuestieDB index: from memory, its cache file, or parsed from the install
	PhaseMerge  = "merge"  // attaching profiles and totals to each character
	PhasePlan   = "plan"   // building each character's route
	PhaseDigest = "digest" // building each character's digest
	PhaseWrite  = "write"  // Plan.lua, then Digest.lua
)

var PhaseOrder = []string{PhaseLoad, PhaseIndex, PhaseMerge, PhasePlan, PhaseDigest, PhaseWrite}

// PlanTiming is one character's plan in a rebuild, in the order they were planned: how long it took, or
// that the last rebuild's plan was reused because none of its inputs changed.
type PlanTiming struct {
	Character string
	Took      time.Duration
	Reused    bool
}

// questieFor is the QuestieDB index a rebuild reads, and writeFile writes Plan.lua: tests put a synthetic index
// in the first's place and watch the second.
var (
	questieFor = questie.ForSavedVariables
	// journalFor is the player's DungeonJournal data, nil when they have none.
	journalFor = dungeonjournal.ForSavedVariables
	writeFile  = digest.WriteFile
)

func init() {
	// Once per change of the reason, so a save every few minutes never repeats it.
	questie.OnProblem = func(reason string) { fmt.Fprintln(os.Stderr, "wowc-advisor: QuestieDB not read: "+reason) }
	questie.OnSource = func(text string) { fmt.Fprintln(os.Stderr, "wowc-advisor: "+text) }
	// A DungeonJournal file that cannot be read is told once per addon version; the debug notes (a file that read
	// to nothing, a disagreement with the dataset) go to the same log and never into an answer.
	dungeonjournal.Skip = func(msg string) { fmt.Fprintln(os.Stderr, "wowc-advisor: "+msg) }
	dungeonjournal.Debug = func(msg string) { fmt.Fprintln(os.Stderr, "wowc-advisor: "+msg) }
}

// result is one character's plan and digest, kept from one rebuild to the next.
type result struct {
	key    string         // planKey of the plan's inputs; "" is never reused
	trails map[int]string // the trail stamp of each map the plan measured a walk on, when it was built
	plan   route.Plan
	digKey string // digestKey; "" is never reused
	dig    digest.Digest
}

// results keeps the last rebuild's result per character (by realm:name), so a save that changes one
// character's inputs rebuilds that character alone. Only the newest generation is kept. qx is the index the
// results were built from: held so its address, part of every key, is never handed to another index.
var results struct {
	sync.Mutex
	qx *questie.Index
	m  map[string]result
}

func lastResults() map[string]result {
	results.Lock()
	defer results.Unlock()
	return results.m
}

func keepResults(qx *questie.Index, m map[string]result) {
	results.Lock()
	results.qx, results.m = qx, m
	results.Unlock()
}

// resultID is the character a result belongs to.
func resultID(c character.Character) string { return cmp.Or(c.Key, c.Name) }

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

func sum(h interface{ Sum([]byte) []byte }) string { return fmt.Sprintf("%x", h.Sum(nil)) }

// sharedKey names what every character's plan reads besides its own data: the QuestieDB index, the dataset,
// the unlocks learned on this machine, the quest XP table, whether there are trails at all (each map's trails
// are checked apart), and who the captured characters are (the mail errands name them). Another character's
// bags, quests and gear are deliberately not in it: a save of one character reuses the others' plans, whose
// mail errands then follow that character's change on their own next save. "" when it cannot be named.
func sharedKey(cfg Config, qx *questie.Index, opt route.Options, datasetBuild string, chars []character.Character) string {
	roster := make([]string, len(chars))
	for i, c := range chars {
		roster[i] = c.Key + "|" + c.Name
	}
	slices.Sort(roster)
	h := sha256.New()
	enc := json.NewEncoder(h)
	if enc.Encode(opt.Obs) != nil || enc.Encode(opt.XP) != nil || enc.Encode(roster) != nil {
		return ""
	}
	fmt.Fprintf(h, "|%p|%s|%s|%s|%t", qx, cfg.Dataset, stampOf(cfg.Dataset), datasetBuild, opt.Trails != nil)
	return sum(h)
}

// planKey names one character's plan inputs: the shared ones, the character as merged (its capture, profile
// and addon data), the addon's events for it, and the hearthstone's wait at the plan's time in whole minutes
// (the plan weighs a wait that is still running). "" when it cannot be named: the plan is then rebuilt.
func planKey(shared string, c character.Character, opt route.Options) string {
	if shared == "" {
		return ""
	}
	h := sha256.New()
	enc := json.NewEncoder(h)
	if enc.Encode(c) != nil || enc.Encode(unlock.EventsFor(c, opt.Events)) != nil {
		return ""
	}
	var at int64
	if c.CapturedAt != nil {
		at = *c.CapturedAt
	}
	wait, usable := c.HearthWait(cmp.Or(opt.Now, at))
	fmt.Fprintf(h, "|%s|%t|%d", shared, usable, (wait+59)/60)
	return sum(h)
}

// digestKey names one character's digest inputs: its plan's, the client, the pending game build and the minute
// (the digest dates its lines by it).
func digestKey(plan string, cfg Config, client any, datasetBuild string, now time.Time) string {
	if plan == "" {
		return ""
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s|%v|%s|%s|%s|%s|%d", plan, client, datasetBuild, cfg.PendingBuild, cfg.PendingReason, fmt.Sprint(cfg.PendingPublished), now.Unix()/60)
	return sum(h)
}

// trailStamps are the stamps of the maps a plan walked on, from trails t.
func trailStamps(p route.Plan, t *route.Trails) map[int]string {
	maps := p.WalkedMaps()
	if len(maps) == 0 {
		return nil
	}
	out := make(map[int]string, len(maps))
	for _, m := range maps {
		out[m] = t.Stamp(m)
	}
	return out
}

// sameTrails reports whether every map a kept plan walked on still holds the same trails.
func sameTrails(kept map[int]string, t *route.Trails) bool {
	for m, st := range kept {
		if t.Stamp(m) != st {
			return false
		}
	}
	return true
}

// FormatPhases is the rebuild log line's timing part: Plan.lua's time, each phase, and each character's plan
// (or "reused").
func FormatPhases(out DigestOutput) string {
	r := func(d time.Duration) string { return d.Round(time.Millisecond).String() }
	var b strings.Builder
	fmt.Fprintf(&b, "Plan.lua after %s;", r(out.PlanTook))
	for _, ph := range PhaseOrder {
		if d, ok := out.Phases[ph]; ok {
			fmt.Fprintf(&b, " %s %s", ph, r(d))
			if ph == PhasePlan && len(out.Plans) > 0 {
				each := make([]string, len(out.Plans))
				for i, p := range out.Plans {
					each[i] = p.Character + " " + r(p.Took)
					if p.Reused {
						each[i] = p.Character + " reused"
					}
				}
				fmt.Fprintf(&b, " (%s)", strings.Join(each, ", "))
			}
			b.WriteString(",")
		}
	}
	return strings.TrimSuffix(b.String(), ",")
}
