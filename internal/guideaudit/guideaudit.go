// Package guideaudit runs a fixed set of guide-type questions through the ask pipeline and records
// verdicts: pages read, whether the key facts appear, whether Sources is present, the Tactics label and the
// time taken. It stores phrases and verdicts only, never page text. See docs/guide-audit.md.
package guideaudit

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Entry is one question and the short phrases a correct answer contains.
type Entry struct {
	ID, Category, Question string
	Facts                  []string
}

// Result is the verdict for one question.
type Result struct {
	Entry
	Lookup     bool // the pipeline offered guide pages for this question
	Pages      int  // guide pages read (offline runs: 0)
	Searches   int  // web searches run (offline runs: 0)
	FactsFound int
	Sources    bool
	Tactics    string // "guides", "general WoW knowledge" or ""
	Took       time.Duration
	Err        string
}

// Pass is true when every key fact appeared, and when the answer read pages it names them in Sources.
func (r Result) Pass() bool {
	return r.Err == "" && r.FactsFound == len(r.Facts) && (r.Pages == 0 || r.Sources)
}

// Parse reads the question file: a list of "- id:" entries with category, question and a flow list of
// quoted facts, and "#" comment lines. It is a small subset of YAML, enough for this one file.
func Parse(r io.Reader) ([]Entry, error) {
	var out []Entry
	sc := bufio.NewScanner(r)
	line := 0
	for sc.Scan() {
		line++
		s := strings.TrimSpace(sc.Text())
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		if rest, ok := strings.CutPrefix(s, "- "); ok {
			out = append(out, Entry{})
			s = rest
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("line %d: a field before the first entry", line)
		}
		key, val, ok := strings.Cut(s, ":")
		if !ok {
			return nil, fmt.Errorf("line %d: no key", line)
		}
		val = strings.TrimSpace(val)
		e := &out[len(out)-1]
		switch key {
		case "id":
			e.ID = val
		case "category":
			e.Category = val
		case "question":
			e.Question = unquote(val)
		case "facts":
			list, err := flowList(val)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", line, err)
			}
			e.Facts = list
		default:
			return nil, fmt.Errorf("line %d: unknown key %q", line, key)
		}
	}
	for _, e := range out {
		if e.ID == "" || e.Category == "" || e.Question == "" || len(e.Facts) == 0 {
			return nil, fmt.Errorf("entry %q is missing a field", e.ID)
		}
	}
	return out, sc.Err()
}

func unquote(s string) string {
	if u, err := strconv.Unquote(s); err == nil {
		return u
	}
	return s
}

func flowList(s string) ([]string, error) {
	if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, "]") {
		return nil, fmt.Errorf("facts must be a [\"a\", \"b\"] list")
	}
	var out []string
	for rest := strings.TrimSpace(s[1 : len(s)-1]); rest != ""; {
		q, err := strconv.QuotedPrefix(rest)
		if err != nil {
			return nil, fmt.Errorf("facts must be quoted phrases")
		}
		v, _ := strconv.Unquote(q)
		out = append(out, v)
		rest = strings.TrimLeft(strings.TrimSpace(rest[len(q):]), ", ")
	}
	return out, nil
}

// FactsIn counts the phrases found in the answer, ignoring case.
func FactsIn(answer string, facts []string) int {
	a, n := strings.ToLower(answer), 0
	for _, f := range facts {
		if strings.Contains(a, strings.ToLower(f)) {
			n++
		}
	}
	return n
}

// TacticsLabel is the source label of the footer ("Tactics: guides"), "" when it has none.
func TacticsLabel(footer string) string {
	_, rest, ok := strings.Cut(footer, "Tactics: ")
	if !ok {
		return ""
	}
	label, _, _ := strings.Cut(rest, " · ")
	return strings.TrimSpace(label)
}

// Table is the Markdown results table: one row per question, verdicts only.
func Table(rs []Result) string {
	var b strings.Builder
	b.WriteString("| Question | Category | Guide lookup | Pages | Searches | Facts | Sources | Tactics | Seconds | Verdict |\n|---|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range rs {
		verdict := "fail"
		if r.Pass() {
			verdict = "pass"
		}
		if r.Err != "" {
			verdict = "error"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %d | %d/%d | %s | %s | %.0f | %s |\n", r.ID, r.Category, yes(r.Lookup), r.Pages, r.Searches,
			r.FactsFound, len(r.Facts), yes(r.Sources), orDash(r.Tactics), r.Took.Seconds(), verdict)
	}
	return b.String()
}

// ByCategory is the pass rate per category as a Markdown table, categories in order of first appearance.
func ByCategory(rs []Result) string {
	var order []string
	total, pass, lookup := map[string]int{}, map[string]int{}, map[string]int{}
	for _, r := range rs {
		if total[r.Category] == 0 {
			order = append(order, r.Category)
		}
		total[r.Category]++
		if r.Pass() {
			pass[r.Category]++
		}
		if r.Lookup {
			lookup[r.Category]++
		}
	}
	var b strings.Builder
	b.WriteString("| Category | Questions | Guide lookup offered | Passed |\n|---|---|---|---|\n")
	for _, c := range order {
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", c, total[c], lookup[c], pass[c])
	}
	return b.String()
}

// Categories lists the distinct categories, sorted.
func Categories(es []Entry) []string {
	seen := map[string]bool{}
	var out []string
	for _, e := range es {
		if !seen[e.Category] {
			seen[e.Category] = true
			out = append(out, e.Category)
		}
	}
	sort.Strings(out)
	return out
}

func yes(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
