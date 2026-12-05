// Package worldbench is the world-question benchmark: the Operator's past world questions, the key facts a
// right answer holds, and the check that an answer's text holds them. It checks answer text, not routing
// (internal/ask checks that a question reaches a search). A recorded-answer file lets the check run offline
// and in make verify; `make world-benchmark` asks the questions live and logs the pass rate, latency and
// tokens. The package imports nothing of the advisor so the ask package's tests can use the cases.
package worldbench

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// Fact is one key fact: it is in an answer when any one of its aliases is (case-insensitive).
type Fact []string

// Case is one benchmark question. A case with Facts is verified and counts in the pass rate. A case whose
// facts could not be sourced has Unverified set to why, no Facts, and is left out of the pass rate.
type Case struct {
	Q          string
	Facts      []Fact
	Source     string // where the facts come from: the dataset table or the Forever guide
	Unverified string // why no fact could be sourced; "" for a verified case
}

// Counts reports whether the case enters the pass rate.
func (c Case) Counts() bool { return c.Unverified == "" }

// Valid is "" when the case is well formed: a verified case has facts and a source, an unverified one has none.
func (c Case) Valid() string {
	switch {
	case c.Q == "":
		return "no question"
	case c.Unverified != "" && len(c.Facts) > 0:
		return "marked unverified but holds facts"
	case c.Unverified == "" && len(c.Facts) == 0:
		return "no key facts and not marked unverified"
	case c.Unverified == "" && c.Source == "":
		return "no source for its facts"
	}
	for _, f := range c.Facts {
		if len(f) == 0 {
			return "a fact has no alias"
		}
		for _, a := range f {
			if strings.TrimSpace(a) == "" {
				return "a fact has an empty alias"
			}
		}
	}
	return ""
}

// norm lower-cases s and folds the typographic apostrophes and runs of space, so "Un’Goro  Crater" holds "un'goro crater".
func norm(s string) string {
	s = strings.NewReplacer("’", "'", "‘", "'", " ", " ").Replace(strings.ToLower(s))
	return strings.Join(strings.Fields(s), " ")
}

// Match is the facts of c found in answer and the ones missing (the first alias names a missing fact).
// A case with no facts matches nothing: Pass is false.
func Match(answer string, c Case) (found, missing []string) {
	a := norm(answer)
	for _, f := range c.Facts {
		hit := false
		for _, alias := range f {
			if n := norm(alias); n != "" && strings.Contains(a, n) {
				hit = true
				break
			}
		}
		if hit {
			found = append(found, f[0])
		} else {
			missing = append(missing, f[0])
		}
	}
	return found, missing
}

// Pass is true when the case is verified and the answer holds every key fact.
func Pass(answer string, c Case) bool {
	if !c.Counts() || len(c.Facts) == 0 {
		return false
	}
	_, missing := Match(answer, c)
	return len(missing) == 0
}

// Recorded is one saved answer. Mode is "live" (captured by make world-benchmark with RECORD set) or
// "fixture" (written from the cited sources, not by a model).
type Recorded struct {
	Q        string `json:"q"`
	Answer   string `json:"answer"`
	Mode     string `json:"mode"`
	Searches int    `json:"searches,omitempty"`
	Millis   int64  `json:"latency_ms,omitempty"`
	Tokens   int    `json:"tokens,omitempty"`
}

// File is the recorded-answers file.
type File struct {
	Note    string     `json:"note"`
	Answers []Recorded `json:"answers"`
}

// ReadFile parses a recorded-answers file.
func ReadFile(r io.Reader) (File, error) {
	var f File
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return File{}, err
	}
	return f, nil
}

// Result is the verdict for one case.
type Result struct {
	Case
	Answer   string
	Mode     string // "live" or "fixture"
	Found    []string
	Missing  []string
	Searches int
	Latency  time.Duration
	Tokens   int
	Err      string
}

// Judge fills the verdict of c for an answer.
func Judge(c Case, answer, mode string) Result {
	r := Result{Case: c, Answer: answer, Mode: mode}
	r.Found, r.Missing = Match(answer, c)
	return r
}

// Passed is true for a counted case whose answer held every fact and that ran without an error.
func (r Result) Passed() bool { return r.Err == "" && Pass(r.Answer, r.Case) }

// Tally is how many counted cases passed, how many count, and how many are unverified (left out).
func Tally(rs []Result) (pass, counted, unverified int) {
	for _, r := range rs {
		if !r.Counts() {
			unverified++
			continue
		}
		counted++
		if r.Passed() {
			pass++
		}
	}
	return
}

// Summary is the one line a run ends with.
func Summary(rs []Result) string {
	pass, counted, unv := Tally(rs)
	mode := "fixture"
	for _, r := range rs {
		if r.Mode == "live" {
			mode = "live"
		}
	}
	return fmt.Sprintf("world-benchmark (%s): answer-level %d/%d pass, %d unverified left out", mode, pass, counted, unv)
}

// Table is a Markdown table of the verdicts, with latency and tokens per answer.
func Table(rs []Result) string {
	var b strings.Builder
	b.WriteString("| question | verdict | facts missing | searches | latency | tokens |\n|---|---|---|---|---|---|\n")
	for _, r := range rs {
		verdict, missing := "pass", "-"
		switch {
		case !r.Counts():
			verdict = "unverified (left out)"
		case r.Err != "":
			verdict, missing = "error", r.Err
		case !r.Passed():
			verdict, missing = "FAIL", strings.Join(r.Missing, ", ")
		}
		lat, tok := "-", "-"
		if r.Latency > 0 {
			lat = r.Latency.Round(100 * time.Millisecond).String()
		}
		if r.Tokens > 0 {
			tok = fmt.Sprint(r.Tokens)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %s | %s |\n", r.Q, verdict, missing, r.Searches, lat, tok)
	}
	return b.String()
}
