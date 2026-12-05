// Command cmd is `make world-benchmark`: it asks the world-benchmark questions through the real ask pipeline
// with web search on, using the saved (or ANTHROPIC_API_KEY) API client, checks each answer's text for its key
// facts, prints the answer-level pass rate with the latency and tokens of each answer, and writes the same to
// a log file. -fixture checks the recorded answers instead (no network, no key). -record saves the live
// answers as a recorded-answers file. Needs the network and a key for a live run; not part of make verify.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/provider"
	"github.com/WoW-Companion/advisor/internal/server"
	"github.com/WoW-Companion/advisor/internal/worldbench"
)

type envKeys struct{ provider.KeyStore }

func (e envKeys) Get(p string) (string, error) {
	if k, err := e.KeyStore.Get(p); err == nil && k != "" {
		return k, nil
	}
	if p == "anthropic" {
		return os.Getenv("ANTHROPIC_API_KEY"), nil
	}
	return "", nil
}

func main() {
	var (
		out     = flag.String("out", "", "write the log (Markdown) here as well as to stdout")
		record  = flag.String("record", "", "write the live answers here as a recorded-answers file")
		fixture = flag.String("fixture", "", "check this recorded-answers file instead of asking live (no network, no key)")
		prov    = flag.String("provider", "anthropic", "the API provider preset")
		model   = flag.String("model", "", "model id (default: the provider's balanced tier)")
		sv      = flag.String("savedvariables", "", "the addon's WoWCompanion.lua, for the character facts (optional)")
		dataset = flag.String("dataset", "", "dataset directory (optional)")
		char    = flag.String("character", "", "the character key to ask as (optional)")
	)
	flag.Parse()
	var rs []worldbench.Result
	var recs []worldbench.Recorded
	if *fixture != "" {
		rs = fromFixture(*fixture)
	} else {
		cfg := ask.Config{Guides: true, SavedVariables: *sv, Dataset: *dataset, Timeout: 4 * time.Minute}
		api, err := ask.APIFor(provider.ClientRef{Kind: "api", Provider: *prov, Model: *model}, ask.Options{Tier: ask.TierBalanced}, envKeys{provider.DefaultKeyStore()}, nil)
		if err != nil {
			fail(err)
		}
		if api.NeedKey && !api.HasKey {
			fail(fmt.Errorf("no %s API key: save one in the app or set ANTHROPIC_API_KEY", *prov))
		}
		cfg.API = api
		scfg := server.Config{SavedVariables: *sv, Dataset: *dataset}
		cfg.Server = func() *mcp.Server { return server.New(scfg) }
		for _, c := range worldbench.Cases {
			r := run(cfg, c, *char)
			fmt.Fprintf(os.Stderr, "world-benchmark: %s\n", line(r))
			rs = append(rs, r)
			recs = append(recs, worldbench.Recorded{Q: c.Q, Answer: r.Answer, Mode: "live", Searches: r.Searches, Millis: r.Latency.Milliseconds(), Tokens: r.Tokens})
		}
	}
	log := report(rs)
	fmt.Print(log)
	if *out != "" {
		if err := os.WriteFile(*out, []byte(log), 0o644); err != nil {
			fail(err)
		}
		fmt.Fprintln(os.Stderr, "world-benchmark: wrote", *out)
	}
	if *record != "" && len(recs) > 0 {
		b, _ := json.MarshalIndent(worldbench.File{Note: "Recorded by make world-benchmark (mode live) on " + time.Now().UTC().Format("2006-01-02") + ".", Answers: recs}, "", "  ")
		if err := os.WriteFile(*record, append(b, '\n'), 0o644); err != nil {
			fail(err)
		}
		fmt.Fprintln(os.Stderr, "world-benchmark: recorded answers in", *record)
	}
	if pass, counted, _ := worldbench.Tally(rs); pass != counted {
		os.Exit(1)
	}
}

// run asks one question the way the companion does and judges the answer text.
func run(cfg ask.Config, c worldbench.Case, character string) worldbench.Result {
	q := ask.Question{ID: "world-benchmark", Character: character, Text: c.Q}
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	prompt := cfg.Prompt(q)
	text, _, usage, err := ask.RespondUsage(ctx, cfg, q, prompt, false, nil)
	took := time.Since(start)
	if err != nil {
		r := worldbench.Judge(c, "", "live")
		r.Latency, r.Err = took, "error: "+oneLine(err.Error())
		return r
	}
	text = ask.WithSources(ask.WithTravelRoute(cfg, q.Character, q.Text, ask.GuardAnswer(cfg, q.Character, text)), usage.Sources)
	r := worldbench.Judge(c, text, "live")
	r.Latency, r.Tokens, r.Searches = took, usage.Tokens, usage.Searches
	return r
}

// fromFixture judges the recorded answers; the latency and tokens are the ones recorded with them.
func fromFixture(path string) []worldbench.Result {
	f, err := os.Open(path)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	file, err := worldbench.ReadFile(f)
	if err != nil {
		fail(err)
	}
	byQ := map[string]worldbench.Recorded{}
	for _, a := range file.Answers {
		byQ[a.Q] = a
	}
	var rs []worldbench.Result
	for _, c := range worldbench.Cases {
		a, ok := byQ[c.Q]
		r := worldbench.Judge(c, a.Answer, a.Mode)
		if !ok {
			r.Err = "no recorded answer"
		}
		r.Searches, r.Latency, r.Tokens = a.Searches, time.Duration(a.Millis)*time.Millisecond, a.Tokens
		rs = append(rs, r)
	}
	return rs
}

func line(r worldbench.Result) string {
	v := "pass"
	switch {
	case !r.Counts():
		v = "unverified"
	case r.Err != "":
		v = r.Err
	case !r.Passed():
		v = "FAIL, missing " + strings.Join(r.Missing, ", ")
	}
	return fmt.Sprintf("%q %s, %s, %d tokens, %d searches", r.Q, v, r.Latency.Round(100*time.Millisecond), r.Tokens, r.Searches)
}

// report is the log: the table, the means over the answered cases, and the summary line last.
func report(rs []worldbench.Result) string {
	var lat time.Duration
	var tok, n int
	for _, r := range rs {
		if r.Err == "" && r.Latency > 0 {
			lat += r.Latency
			tok += r.Tokens
			n++
		}
	}
	var b strings.Builder
	b.WriteString("# World benchmark\n\n" + worldbench.Table(rs) + "\n")
	if n > 0 {
		fmt.Fprintf(&b, "Per answer: mean latency %s, mean tokens %d, total tokens %d over %d answers.\n\n", (lat / time.Duration(n)).Round(100*time.Millisecond), tok/n, tok, n)
	}
	b.WriteString(worldbench.Summary(rs) + "\n")
	return b.String()
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func fail(err error) {
	fmt.Fprintln(os.Stderr, "world-benchmark:", err)
	os.Exit(1)
}
