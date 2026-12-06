// Package benchsummary counts the same and differ results of the advice benchmark and prints them as
// one line, so the share of advice that agrees with the game data and the Forever guides can be read per
// run. A benchmark prints a count line per area; Total adds the area lines up.
package benchsummary

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// Prefix starts every count line a benchmark area prints.
const Prefix = "advice-benchmark-count"

// Count is the number of results that match and the number that differ. A result is "match" or begins
// with "differ"; anything else (a skipped check) counts as neither.
func Count(results []string) (same, differ int) {
	for _, r := range results {
		switch {
		case r == "match":
			same++
		case strings.HasPrefix(r, "differ"):
			differ++
		}
	}
	return same, differ
}

// AreaLine is the count line one benchmark area prints: "advice-benchmark-count professions same=174 differ=37".
func AreaLine(area string, results []string) string {
	same, differ := Count(results)
	return fmt.Sprintf("%s %s same=%d differ=%d", Prefix, area, same, differ)
}

// Total reads the count lines among the lines of r and returns the one summary line: the totals first,
// then each area, "advice-benchmark: 211 checks, 185 same, 26 differ (professions 174/37, stats 99/0)".
// It reports ok false when no count line is found.
func Total(r io.Reader) (line string, ok bool) {
	var same, differ int
	var areas []string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 4 || f[0] != Prefix {
			continue
		}
		var s, d int
		if _, err := fmt.Sscanf(f[2]+" "+f[3], "same=%d differ=%d", &s, &d); err != nil {
			continue
		}
		same, differ = same+s, differ+d
		areas = append(areas, fmt.Sprintf("%s %d/%d", f[1], s, d))
	}
	if len(areas) == 0 {
		return "", false
	}
	return fmt.Sprintf("advice-benchmark: %d checks, %d same, %d differ (%s)", same+differ, same, differ, strings.Join(areas, ", ")), true
}

// Row is one line of a benchmark table: the check, the advisor's answer, the reference value, where the
// reference comes from, and the result ("match", or "differ" with a reason).
type Row struct{ Check, Advisor, Reference, Source, Result string }

// AppendTable appends the rows to the Markdown file at path as a table under title. It does nothing for
// an empty path or no rows.
func AppendTable(path, title string, rows []Row) error {
	if path == "" || len(rows) == 0 {
		return nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "### %s\n\n| Check | Advisor | Reference | Source | Result |\n| --- | --- | --- | --- | --- |\n", title)
	for _, r := range rows {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", r.Check, r.Advisor, r.Reference, r.Source, r.Result)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(b.String() + "\n")
	return err
}

// noRouteData is an answer that says no route data is loaded for the skill.
var noRouteData = regexp.MustCompile(`(?i)\bno\b[^.]{0,30}route data`)

// SkillUpResult is the result of a skill-up question ("how do I level lockpicking?") for the benchmark checks that
// share this package. An answer is useful when it names at least one place or item to use: one of names, which are the
// places and objects of the dataset's route rows for the skill. Saying "the data has no answer" is no match when the
// current dataset has route data for the skill (hasRoute): the app then had a step to give and gave none, a differ.
// Where the dataset has no route data for the skill, the answer must say so and name no place of its own.
func SkillUpResult(hasRoute bool, answer string, names []string) string {
	named := NamesAny(answer, names)
	switch {
	case named && hasRoute:
		return "match"
	case hasRoute:
		return "differ: the dataset has route data for the skill, but the answer names no place or item to use"
	case named:
		return "differ: the dataset has no route data for the skill, yet the answer names a place or item"
	case noRouteData.MatchString(answer):
		return "match"
	}
	return "differ: the dataset has no route data for the skill and the answer does not say so"
}

// NamesAny reports whether the text contains any of the names, ignoring case. A blank name never counts.
func NamesAny(text string, names []string) bool {
	lower := strings.ToLower(text)
	for _, n := range names {
		if n = strings.ToLower(strings.TrimSpace(n)); n != "" && strings.Contains(lower, n) {
			return true
		}
	}
	return false
}
