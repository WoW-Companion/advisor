package whatsnew

import (
	"fmt"
	"regexp"
	"strings"
)

// MaxBulletLen is the length a release-note bullet should stay within: one change, said briefly. It is
// writing advice: a longer bullet is a warning, never a failure.
const MaxBulletLen = 100

// LintFrom is the first version whose notes follow the bullet rule; older entries are history.
const LintFrom = "0.7.58"

var (
	missionID = regexp.MustCompile(`\b[A-Z]{2,6}-\d+\b`)
	fileName  = regexp.MustCompile(`(?i)\b[\w./-]+\.(go|js|rs|md|json|toml|lua|yml|yaml|html|css|exe|sh)\b`)
	devWords  = regexp.MustCompile(`(?i)\b(sidecar|endpoint|regex|json|api|refactor|struct|goroutine|commit|pull request|golden|schema)\b`)
	odds      = regexp.MustCompile(`\d+\s*%|\b\d+\s*/\s*\d+\b|\b(one|two|three) (in|out of) (two|three|four|five|ten)\b`)
)

// Lint checks the notes of every version from LintFrom up against the writing advice: each bullet is one
// change of at most MaxBulletLen characters, with no mission id, file name, developer word or odds. It
// returns one warning per offending bullet, "<version>: <why>: <bullet>"; nil means the notes read well.
// The result is advice to print: callers never fail a test, a check or the build on it.
func Lint(md string) []string {
	lo, _ := semver(LintFrom)
	var probs []string
	ver, in := "", false
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r", ""), "\n") {
		if m := heading.FindStringSubmatch(line); m != nil {
			n, ok := semver(m[1])
			ver, in = m[1], ok && !less(n, lo)
			continue
		}
		if !in || !strings.HasPrefix(line, "- ") {
			continue
		}
		probs = append(probs, lintBullet(ver, strings.TrimSpace(line[2:]))...)
	}
	return probs
}

// LintFragment applies the same advice to the bullets of one change fragment (changes/<ID>.md). Each
// warning is "<name>: <why>: <bullet>"; like Lint it is never a failure.
func LintFragment(name, md string) []string {
	var probs []string
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r", ""), "\n") {
		if strings.HasPrefix(line, "- ") {
			probs = append(probs, lintBullet(name, strings.TrimSpace(line[2:]))...)
		}
	}
	return probs
}

func lintBullet(ver, b string) []string {
	var probs []string
	add := func(why string) { probs = append(probs, fmt.Sprintf("%s: %s: %s", ver, why, b)) }
	if n := len([]rune(b)); n > MaxBulletLen {
		add(fmt.Sprintf("%d characters, over %d", n, MaxBulletLen))
	}
	if missionID.MatchString(b) {
		add("mission id")
	}
	if fileName.MatchString(b) {
		add("file name")
	}
	if devWords.MatchString(b) {
		add("developer word")
	}
	if odds.MatchString(b) {
		add("numbers or odds")
	}
	return probs
}

var (
	idInParens  = regexp.MustCompile(`\s*[(\[]\s*[A-Z]{2,6}-\d+(\s*[,/&]\s*[A-Z]{2,6}-\d+)*\s*[)\]]`)
	emptyParens = regexp.MustCompile(`\s*[(\[]\s*[)\]]`)
	spaceBefore = regexp.MustCompile(`\s+([.,;:!?])`)
	manySpaces  = regexp.MustCompile(`\s{2,}`)
)

// Player returns a bullet as a player may read it: mission ids and file names removed, the gaps closed. A
// bullet that said only an id or a file name comes back empty. release-prep applies it to every bullet it
// writes to CHANGELOG.md, so an id or a file name never reaches a player whatever the fragment said.
func Player(bullet string) string {
	b := idInParens.ReplaceAllString(bullet, "")
	b = withPreposition(missionID).ReplaceAllString(b, "")
	b = withPreposition(fileName).ReplaceAllString(b, "")
	b = emptyParens.ReplaceAllString(b, "")
	b = manySpaces.ReplaceAllString(b, " ")
	b = spaceBefore.ReplaceAllString(b, "$1")
	b = strings.TrimSpace(b)
	if strings.Trim(b, " .,;:!?-") == "" {
		return ""
	}
	return b
}

// withPreposition widens re to take the preposition just before a match with it ("a crash in db.go" loses
// " in db.go", not only "db.go"), so the sentence is not left ending on one.
func withPreposition(re *regexp.Regexp) *regexp.Regexp {
	return regexp.MustCompile(`(\s+(in|on|from|to|of|for|with|by|via))?\s*(` + re.String() + `)`)
}
