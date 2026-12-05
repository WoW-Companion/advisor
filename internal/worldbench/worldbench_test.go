package worldbench

import (
	"os"
	"strings"
	"testing"
)

func TestMatch(t *testing.T) {
	c := Case{Q: "q", Source: "s", Facts: []Fact{{"Vile Reef"}, {"Un'Goro", "Un'Goro Crater"}, {"Badlands", "Loch Modan"}}}
	for _, tc := range []struct {
		name, answer string
		missing      []string
	}{
		{"all present", "the VILE REEF and un’goro; also loch modan", nil},
		{"case folded", "vile reef, UN'GORO, BADLANDS", nil},
		{"an alias stands for its fact", "Vile Reef, Un'Goro Crater, Loch Modan", nil},
		{"spaces folded", "vile\n reef  un'goro badlands", nil},
		{"one missing", "Vile Reef and Badlands", []string{"Un'Goro"}},
		{"none present", "I could not find that", []string{"Vile Reef", "Un'Goro", "Badlands"}},
		{"empty answer", "", []string{"Vile Reef", "Un'Goro", "Badlands"}},
	} {
		_, missing := Match(tc.answer, c)
		if strings.Join(missing, "|") != strings.Join(tc.missing, "|") {
			t.Errorf("%s: missing %v, want %v", tc.name, missing, tc.missing)
		}
		if got := Pass(tc.answer, c); got != (len(tc.missing) == 0) {
			t.Errorf("%s: Pass = %v", tc.name, got)
		}
	}
}

func TestUnverifiedNeverPasses(t *testing.T) {
	c := Case{Q: "q", Unverified: "no source"}
	if Pass("anything at all", c) || c.Counts() {
		t.Error("an unverified case counted or passed")
	}
	if Pass("anything", Case{Q: "q", Source: "s"}) {
		t.Error("a case with no facts passed")
	}
}

func TestValid(t *testing.T) {
	for _, tc := range []struct {
		c    Case
		want bool
	}{
		{Case{Q: "q", Source: "s", Facts: []Fact{{"a"}}}, true},
		{Case{Q: "q", Unverified: "why"}, true},
		{Case{Q: "q", Source: "s"}, false},                                          // nil facts, not marked
		{Case{Q: "q", Source: "s", Facts: []Fact{{"a"}}, Unverified: "why"}, false}, // both
		{Case{Q: "q", Facts: []Fact{{"a"}}}, false},                                 // no source
		{Case{Q: "q", Source: "s", Facts: []Fact{{"a", " "}}}, false},               // blank alias
		{Case{Q: "q", Source: "s", Facts: []Fact{{}}}, false},                       // no alias
		{Case{Source: "s", Facts: []Fact{{"a"}}}, false},                            // no question
	} {
		if got := tc.c.Valid() == ""; got != tc.want {
			t.Errorf("%+v: valid %v (%s)", tc.c, got, tc.c.Valid())
		}
	}
}

func TestTallyLeavesUnverifiedOut(t *testing.T) {
	ok := Case{Q: "a", Source: "s", Facts: []Fact{{"x"}}}
	rs := []Result{
		Judge(ok, "x", "fixture"),
		Judge(ok, "y", "fixture"),
		Judge(Case{Q: "b", Unverified: "why"}, "x", "fixture"),
		func() Result { r := Judge(ok, "x", "fixture"); r.Err = "boom"; return r }(),
	}
	pass, counted, unv := Tally(rs)
	if pass != 1 || counted != 3 || unv != 1 {
		t.Errorf("pass %d counted %d unverified %d", pass, counted, unv)
	}
	if s := Summary(rs); !strings.Contains(s, "1/3 pass") || !strings.Contains(s, "1 unverified") {
		t.Error(s)
	}
}

// TestCasesAreWellFormed: no case has nil facts unless it is marked unverified.
func TestCasesAreWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Cases {
		if why := c.Valid(); why != "" {
			t.Errorf("%q: %s", c.Q, why)
		}
		if seen[c.Q] {
			t.Errorf("%q twice", c.Q)
		}
		seen[c.Q] = true
	}
}

// TestRecordedAnswers is the answer-level check on the saved answers: it runs offline and in make verify.
func TestRecordedAnswers(t *testing.T) {
	f, err := os.Open("testdata/recorded_answers.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	file, err := ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	byQ := map[string]Recorded{}
	for _, r := range file.Answers {
		byQ[r.Q] = r
	}
	var rs []Result
	for _, c := range Cases {
		rec, ok := byQ[c.Q]
		if !ok {
			t.Errorf("%q: no recorded answer", c.Q)
			continue
		}
		r := Judge(c, rec.Answer, rec.Mode)
		rs = append(rs, r)
		if c.Counts() && !r.Passed() {
			t.Errorf("%q: the recorded answer lacks %v", c.Q, r.Missing)
		}
	}
	t.Log(Summary(rs))
	if pass, counted, _ := Tally(rs); counted == 0 || pass != counted {
		t.Errorf("answer-level %d/%d", pass, counted)
	}
}

// TestRecordedAnswerCheckCatches: an answer that is not right fails the check, so a pass means something.
func TestRecordedAnswerCheckCatches(t *testing.T) {
	for _, c := range Cases {
		if c.Counts() && Pass("I could not find anything about that.", c) {
			t.Errorf("%q passes an answer with no facts", c.Q)
		}
	}
}
