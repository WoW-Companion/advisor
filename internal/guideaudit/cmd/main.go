// Command cmd is `make guide-audit`: it runs the question set in internal/ask/testdata/guide_audit.yaml
// through the real ask pipeline with guide lookups on, using the configured API client and the live guide
// sites, and writes the verdict table. -offline only checks which questions are offered guide lookups.
// Needs the network and an API key (the saved one, or ANTHROPIC_API_KEY); not part of make verify.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/guideaudit"
	"github.com/WoW-Companion/advisor/internal/provider"
	"github.com/WoW-Companion/advisor/internal/server"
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
		file    = flag.String("questions", "internal/ask/testdata/guide_audit.yaml", "the question set")
		out     = flag.String("out", "", "write the Markdown table here (default: stdout)")
		prov    = flag.String("provider", "anthropic", "the API provider preset")
		model   = flag.String("model", "", "model id (default: the provider's balanced tier)")
		sv      = flag.String("savedvariables", "", "the addon's WoWCompanion.lua, for the character facts (optional)")
		dataset = flag.String("dataset", "", "dataset directory (optional)")
		char    = flag.String("character", "", "the character key to ask as (optional)")
		only    = flag.String("category", "", "run one category only")
		offline = flag.Bool("offline", false, "only check which questions are offered guide lookups; no API call")
	)
	flag.Parse()
	f, err := os.Open(*file)
	if err != nil {
		fail(err)
	}
	entries, err := guideaudit.Parse(f)
	f.Close()
	if err != nil {
		fail(err)
	}
	cfg := ask.Config{Guides: true, SavedVariables: *sv, Dataset: *dataset, Timeout: 4 * time.Minute}
	if !*offline {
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
	} else {
		cfg.API = &ask.API{}
	}
	var rs []guideaudit.Result
	for _, e := range entries {
		if *only != "" && e.Category != *only {
			continue
		}
		q := ask.Question{ID: e.ID, Character: *char, Text: e.Question}
		r := guideaudit.Result{Entry: e, Lookup: cfg.GuidesFor(q) || ask.WebGap(q.Text, "")}
		if !*offline {
			run(&cfg, q, &r)
			fmt.Fprintf(os.Stderr, "guide-audit: %s %d/%d facts, %d pages\n", e.ID, r.FactsFound, len(e.Facts), r.Pages)
		}
		rs = append(rs, r)
	}
	var b strings.Builder
	b.WriteString(guideaudit.ByCategory(rs) + "\n" + guideaudit.Table(rs))
	if *out == "" {
		fmt.Print(b.String())
		return
	}
	if err := os.WriteFile(*out, []byte(b.String()), 0o644); err != nil {
		fail(err)
	}
}

// run asks q the way the companion does and fills r with the verdicts; the answer text is dropped.
func run(cfg *ask.Config, q ask.Question, r *guideaudit.Result) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	prompt, ground := cfg.PromptGround(q)
	text, _, usage, err := ask.RespondUsage(ctx, *cfg, q, prompt, false, nil)
	r.Took = time.Since(start)
	if err != nil {
		r.Err = "error"
		return
	}
	text = ask.WithSources(ask.WithTravelRoute(*cfg, q.Character, q.Text, ask.GuardAnswer(*cfg, q.Character, text)), usage.Sources)
	r.Pages = len(usage.Sources)
	r.Searches = usage.Searches
	r.Sources = strings.Contains(text, "Sources:")
	r.FactsFound = guideaudit.FactsIn(text, r.Facts)
	ground.Guides, ground.Web = r.Pages > 0, usage.Searches > 0
	r.Tactics = guideaudit.TacticsLabel(ground.Footer())
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "guide-audit:", err)
	os.Exit(1)
}
