// Package ask answers the questions the addon queues with /ask (schema 1, see docs/ask.md). It
// reads WoWCompanionDB.asks from the addon's SavedVariables file, runs a headless agent CLI once
// per unanswered question, and writes the WoWCompanion_Answers slot addon's Answers.lua.
//
// The agent gets the question and the character key, never the capture: it reads facts through
// the advisor's MCP tools.
package ask

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/WoW-Companion/advisor/internal/provider"
)

// Schema is the Answers.lua format version this package writes.
const Schema = 1

// SlotAddon is the data-only addon the answers are written into.
const SlotAddon = "WoWCompanion_Answers"

// Limits. MaxAnswer is in characters. MaxOutput bounds what is read from the agent at all.
const (
	MaxAnswer        = 1500
	MaxOutput        = 64 << 10
	DefaultTimeout   = 2 * time.Minute
	DefaultMaxPerRun = 5
)

// ServerName is the advisor's name in the generated MCP config and in each CLI's own settings.
const ServerName = "wowc-advisor"

// Presets are the documented agent commands (docs/ask.md lists what each passes). {prompt} is the
// question text, {mcp_config} the path of a generated MCP config file, {mcp_codex} the advisor server
// as a Codex inline config table, {mcp_policy} the path of a generated Gemini policy file; a command
// without {prompt} gets the prompt as its last argument.
//
// Each preset pre-allows the advisor's tools and nothing else, because a headless run refuses what
// it cannot ask about.
var Presets = map[string][]string{
	// Only the advisor's context reaches the model: --strict-mcp-config keeps the player's own MCP
	// servers out, --tools "" removes every built-in tool schema (the MCP tools stay), --setting-sources ""
	// loads no user, project or local settings, --disable-slash-commands drops skills and commands, and
	// --exclude-dynamic-system-prompt-sections keeps the system prompt cacheable across machines.
	// --allowedTools names the whole server, as a headless run refuses what it cannot ask about. (--bare
	// would also skip CLAUDE.md and memory, but it needs an API key, so it is not used.)
	"claude": {"claude", "-p", "{prompt}", "--mcp-config", "{mcp_config}", "--strict-mcp-config",
		"--tools", "", "--setting-sources", "", "--disable-slash-commands", "--no-session-persistence",
		"--exclude-dynamic-system-prompt-sections", "--allowedTools", "mcp__" + ServerName},
	// The server is defined and its tools approved on the command line (nothing written to the
	// player's config); the sandbox is read-only.
	"codex": {"codex", "exec", "--skip-git-repo-check", "--ephemeral", "-s", "read-only", "-c", "mcp_servers." + ServerName + "={mcp_codex}", "{prompt}"},
	// The server comes from the player's gemini settings (setup gemini); the policy allows its
	// tools and denies shell, file writes and the web.
	// Antigravity CLI (docs: https://antigravity.google/docs/cli/headless/): -p runs one prompt
	// non-interactively. It has no flag for an MCP config or a settings file, so the advisor server is
	// defined in a per-run workspace file (<dir>/.agents/mcp_config.json, see AgyWorkspace) and the run
	// starts in that folder. Tools are not pre-allowed on the command line: --dangerously-skip-permissions
	// would also allow shell and file writes. Instead `wowc-advisor setup agy --write` adds the one
	// rule mcp(wowc-advisor/*) to agy's permissions.allow; everything else stays Ask, which a print-mode
	// run soft-denies.
	"agy": {"agy", "-p", "{prompt}"},
	// Legacy: Gemini CLI now serves only paid Gemini API and Enterprise keys (since 2026-06-18).
	"gemini": {"gemini", "--allowed-mcp-server-names", ServerName, "--policy", "{mcp_policy}", "-p", "{prompt}"},
}

// Tools are the advisor tool names; an answer that names one gets it in its sources line.
var Tools = []string{"character_brief", "get_character_profile", "list_characters", "profession_plan", "quest_plan", "server_info", "set_character_profile", "stat_check", "talent_tree", "update_digest", "upgrade_finder", "upgrade_paths", "whats_next"}

// Question is one queued question.
type Question struct {
	ID        string
	Character string
	Text      string
	AskedAt   int64
	Answered  bool
	// Ref is the subject the question is about (a digest entry's ref, see docs/digest.md); empty for a
	// free-typed question. The advisor expands it into the entry's facts.
	Ref string
	// Icy is set when the player pressed Check guides: the same question is asked again and the AI
	// client may read the matching WoW Forever guide at runtime.
	Icy bool
}

// Config is one pass's settings.
type Config struct {
	SavedVariables string             // the addon's WoWCompanion.lua
	Command        []string           // the agent argv, see Presets; empty when no agent is set up (the companion only)
	Name, Source   string             // the agent's short name and where it came from (see Agent); may be empty
	Dataset        string             // dataset directory for the pre-fetched next steps (empty: none)
	MCPConfig      string             // path of the MCP config file handed to the agent; may be empty
	Options        Options            // answer length, model tier and reasoning, see Options
	API            *API               // set: ask this model provider API instead of running Command
	Guides         bool               // the player's setting: the model may look up guides by itself when the data has no answer
	Server         func() *mcp.Server // builds the advisor's tools for an API client (nil: none)
	Fallback       []Config           // tried in order when this client cannot start (see RespondUsage)
	Notice         func(string)       // told a one-line notice, e.g. that the CLI rejected a flag (may be nil)
	Timeout        time.Duration
	MaxPerRun      int
	Now            func() time.Time
}

func (c Config) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// runAgent runs the agent for q. The error is short and fit to show the player.
func runAgent(ctx context.Context, cfg Config, q Question) (string, error) {
	if cfg.API != nil || len(cfg.Fallback) > 0 {
		text, _, _, err := RespondUsage(ctx, cfg, q, cfg.Prompt(q), false, nil)
		return text, err
	}
	var out bytes.Buffer
	if err := execAgent(ctx, cfg, q, cfg.Prompt(q), nil, &capped{w: &out, left: MaxOutput}); err != nil {
		return "", err
	}
	if strings.TrimSpace(out.String()) == "" {
		return "", errors.New("the agent gave no answer")
	}
	return out.String(), nil
}

// execAgent runs the agent with prompt, extra argv appended, and its stdout sent to stdout. If the
// CLI rejects the reasoning flag before writing anything, it runs once more without it and tells
// cfg.Notice.
func execAgent(ctx context.Context, cfg Config, q Question, prompt string, extra []string, stdout io.Writer) error {
	wrote, err := execOnce(ctx, cfg, q, prompt, extra, stdout)
	if err != nil && !wrote && !cfg.Options.noReasoning && len(reasoningArgs(ClientName(cfg.Command), "low")) > 0 && rejectedFlag(err) {
		cfg.Options.noReasoning = true
		if cfg.Notice != nil {
			cfg.Notice("This AI client does not accept the reasoning setting; it ran with its own default.")
		}
		_, err = execOnce(ctx, cfg, q, prompt, extra, stdout)
	}
	return err
}

// rejectedFlag reports whether the CLI's error looks like it refused an option: the first line of
// its stderr names the reasoning flag or says the option is unknown.
func rejectedFlag(err error) bool {
	m := strings.ToLower(err.Error())
	for _, w := range []string{"effort", "reasoning", "unknown option", "unknown argument", "unrecognized", "unexpected argument", "invalid option", "unknown flag"} {
		if strings.Contains(m, w) {
			return true
		}
	}
	return false
}

// execOnce runs the agent once; wrote is true when it wrote any output.
func execOnce(ctx context.Context, cfg Config, q Question, prompt string, extra []string, stdout io.Writer) (wrote bool, _ error) {
	if len(cfg.Command) == 0 {
		return false, &provider.StartError{Msg: "no agent command is configured"}
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	argv := WithModel(Argv(cfg.Command, prompt, cfg.MCPConfig), cfg.Command, cfg.Options)
	search := cfg.searchFor(q, prompt)
	if cfg.guidesFor(q) || search {
		argv = WithBrowse(argv, cfg.Command)
	}
	if search {
		sp := ""
		if cfg.MCPConfig != "" && ClientName(cfg.Command) == "gemini" {
			sp = SearchPolicyPath(cfg.MCPConfig)
			if err := os.WriteFile(sp, GeminiSearchPolicy(), 0o600); err != nil {
				sp = ""
			}
		}
		argv = WithSearch(argv, cfg.Command, sp)
	}
	argv = append(argv, extra...)
	cmd, err := Launch(ctx, argv, "WOWC_QUESTION="+q.Text, "WOWC_CHARACTER="+q.Character, "WOWC_MCP_CONFIG="+cfg.MCPConfig)
	if err != nil {
		return false, &provider.StartError{Msg: err.Error()}
	}
	cmd.WaitDelay = time.Second
	if ClientName(cfg.Command) == "agy" && cfg.MCPConfig != "" {
		cmd.Dir = AgyWorkspace(cfg.MCPConfig)
	}
	var errOut bytes.Buffer
	out := &counter{w: stdout}
	cmd.Stdout = out
	cmd.Stderr = &capped{w: &errOut, left: 2048}
	err = cmd.Run()
	switch {
	case ctx.Err() == context.DeadlineExceeded:
		return out.n > 0, fmt.Errorf("the agent took longer than %s", timeout)
	case ctx.Err() != nil:
		return out.n > 0, ctx.Err()
	case err != nil:
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return out.n > 0, exitError(ee, out.n > 0, errOut.String())
		}
		return false, &provider.StartError{Msg: startError(cmd.Path, err).Error()}
	}
	return out.n > 0, nil
}

// capped keeps the first left bytes and discards the rest, so a chatty agent cannot fill memory.
type capped struct {
	w    io.Writer
	left int
}

func (c *capped) Write(p []byte) (int, error) {
	n := len(p)
	if len(p) > c.left {
		p = p[:c.left]
	}
	c.left -= len(p)
	_, err := c.w.Write(p)
	return n, err
}

// Prompt is PromptFor at the default (Standard) length.
func Prompt(q Question) string { return PromptFor(q, LengthStandard) }

// PromptFor is what the agent is asked: the question and the character key, where the facts are, what
// to say if the tools are missing, and how long the answer should be. It is kept short on purpose,
// as it is sent with every ask.
func PromptFor(q Question, length string) string {
	r := lengthRule[Options{Length: length}.Normalize().Length]
	if NextQuestion(q) {
		r.text += HeadsUpRule
	}
	return fmt.Sprintf("You are the WoW Companion advisor. Character key: %s. Use the %s MCP tools for facts about this character or the game (brief=true on upgrade_finder and dungeon_plan); do not guess. For stat questions call stat_check. For how-do-I-get and which-upgrade-first questions call upgrade_paths; never say a source is unknown without it; a random drop is not worth chasing, so name the gettable item instead. For crafted items, lead with whether the character can make it now. For a broad gear question use upgrade_finder and upgrade_paths: at most 5 ranked upgrades (slot, item, gain, path: quest, craft, vendor or AH), then \"Ask about any of these for details\". "+
		LogisticsFraming+" "+
		"Gear the character's level can't use yet goes after the main list under \"Soon (level N)\", never ranked. Name NPCs, places, prices, skills and Lockpicking spots only from the facts; else name the kind of place (\"your Undercity trainer\"). "+
		"If a tool fails, answer from the rest and give the best practical step. Never tell the player to change permissions or settings. If the tools are refused or missing, answer exactly: %q "+
		"%s "+FormatRule+" under %d characters.\n\nQuestion: %s", q.Character, ServerName, ToolsUnavailable, r.text, r.limit, q.Text)
}

// LogisticsFraming is the product framing (docs/product-principles.md) in the prompt's words.
const LogisticsFraming = "WoW Companion is a gameplay logistics planner: one route of stops and legs over everything the player opted into. " +
	"Think in routes and errands: bundle errands into stops the route already visits (\"while you're here\"); cut back-trips and wasted flights."

// FormatRule asks for tight Markdown; the text after it is the length limit. Prompt rewriters find the
// rule by this marker, so keep it at the start of the prompt's last sentence.
const FormatRule = "Concise Markdown: short # headings, bullets with no blank lines, no tables over 3 columns,"

// ToolsUnavailable is the answer when the AI client would not run the advisor's tools.
const ToolsUnavailable = "The advisor's tools weren't available to the AI client (setup problem)."

// Argv fills the placeholders in the command template; with no {prompt}, the prompt is appended.
// An argument that needs the MCP config is dropped, with the flag before it, when there is none.
func Argv(tmpl []string, prompt, mcpConfig string) []string {
	var out []string
	hasPrompt := false
	codex := codexServer(mcpConfig)
	for _, a := range tmpl {
		if mcpConfig == "" && (strings.Contains(a, "{mcp_config}") || strings.Contains(a, "{mcp_codex}") || strings.Contains(a, "{mcp_policy}")) {
			if len(out) > 0 && strings.HasPrefix(out[len(out)-1], "-") {
				out = out[:len(out)-1]
			}
			continue
		}
		hasPrompt = hasPrompt || strings.Contains(a, "{prompt}")
		out = append(out, strings.NewReplacer("{prompt}", prompt, "{mcp_config}", mcpConfig,
			"{mcp_codex}", codex, "{mcp_policy}", PolicyPath(mcpConfig)).Replace(a))
	}
	if !hasPrompt {
		out = append(out, prompt)
	}
	return out
}

// Clean trims the agent's output and cuts it to MaxAnswer characters, at a rune boundary.
func Clean(s string) string { return CleanTo(s, MaxAnswer) }

// CleanTo is Clean with a limit of max characters.
func CleanTo(s string, max int) string {
	s = strings.ToValidUTF8(strings.TrimSpace(s), "")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return strings.TrimRight(string([]rune(s)[:max-3]), " \n") + "..."
}

// Sources lists the advisor tools the output names, in Tools order.
func Sources(s string) []string {
	var out []string
	for _, t := range Tools {
		if strings.Contains(s, t) {
			out = append(out, t)
		}
	}
	return out
}
