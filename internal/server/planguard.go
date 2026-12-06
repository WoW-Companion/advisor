package server

import (
	"fmt"
	"os"
	"sync"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/dataset"
	"github.com/WoW-Companion/advisor/internal/questie"
	"github.com/WoW-Companion/advisor/internal/route"
)

// priorBlocks reads the characters' blocks of the Plan.lua already on disk, once and only when a plan
// needs them.
type priorBlocks struct {
	path string
	once sync.Once
	m    map[string]string
}

func (b *priorBlocks) get(character string) (string, bool) {
	b.once.Do(func() {
		old, _ := os.ReadFile(b.path)
		b.m = route.Blocks(string(old))
	})
	blk, ok := b.m[route.KeyOf(character)]
	return blk, ok
}

// planProblems remembers the last reason logged per character, so an unchanged reason is logged once.
var planProblems struct {
	sync.Mutex
	m map[string]string
}

func logPlanProblem(character, reason string) {
	planProblems.Lock()
	defer planProblems.Unlock()
	if planProblems.m == nil {
		planProblems.m = map[string]string{}
	}
	if planProblems.m[character] == reason {
		return
	}
	planProblems.m[character] = reason
	if reason != "" {
		fmt.Fprintf(os.Stderr, "wowc-advisor: %s: plan has no steps (%s)\n", character, reason)
	}
}

// guardPlan sets the notice a plan owes and keeps a good earlier plan over an empty one. A plan with
// steps carries only the dataset-mismatch notice; an empty plan always carries a notice, and when the
// capture has quests in the log or a position and Plan.lua already held steps for the character, that
// earlier block stays (with the notice) in place of the empty plan.
func guardPlan(p *route.Plan, c character.Character, hasData bool, qx *questie.Index, client character.Client, datasetBuild string, prior *priorBlocks) {
	if p.Raw != "" || (len(p.Steps) == 0 && p.Notice != "") {
		return // already kept, or noticed (QuestieDB unreadable)
	}
	if len(p.Steps) > 0 {
		logPlanProblem(p.Character, "")
		if p.Notice == "" && hasData {
			p.Notice = dataset.MismatchNotice(datasetBuild, client.Version, client.Build)
		}
		return
	}
	hasInput := len(c.Quests) > 0 || c.LastKnownPosition() != nil
	reason, failure := "", true
	switch {
	case !hasData:
		reason = "no game data downloaded yet"
	case qx == nil:
		reason = "no quest data (install Questie for your client)"
	case c.Level == nil:
		reason = "the capture has no level"
	case len(c.Quests) == 0 && c.LastKnownPosition() == nil:
		reason, failure = "Nothing captured yet to plan from", false
	default:
		// Data, quests and a level are all there, so an empty plan is a failure only when logged quests
		// came out neither planned nor parked nor listed as a later trip: a finished log is a real empty plan.
		reason = "the plan came out empty"
		if failure = len(c.Quests) > 0 && len(p.Parked) == 0 && len(p.Trips) == 0 && len(p.Later) == 0 && len(p.Find) == 0; !failure {
			reason = "Nothing left to plan right now"
		}
	}
	if m := dataset.MismatchNotice(datasetBuild, client.Version, client.Build); m != "" && hasData && failure {
		reason += "; " + m
	}
	if b, ok := prior.get(p.Character); ok && route.Good(b) && hasInput && failure {
		p.Raw = b
		p.Notice = "Couldn't plan from your latest save (" + reason + "); showing your last plan"
	} else if failure {
		p.Notice = "No plan yet (" + reason + ")"
	} else {
		p.Notice = reason
	}
	logPlanProblem(p.Character, p.Notice)
}
