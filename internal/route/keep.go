package route

import (
	"regexp"
	"strings"

	"github.com/WoW-Companion/advisor/internal/digest"
)

var blockHead = regexp.MustCompile(`^    \[("(?:[^"\\]|\\.)*")\] = \{$`)

// Blocks splits a Plan.lua this app wrote into one block per character, keyed by the character's
// name; each block runs from its "    [name] = {" line to its "    }," line, newline included. The
// file is read as text and never run. A file in another shape gives no blocks.
func Blocks(lua string) map[string]string {
	out := map[string]string{}
	var cur strings.Builder
	name := ""
	for _, l := range strings.SplitAfter(lua, "\n") {
		t := strings.TrimRight(l, "\n")
		if name == "" {
			if m := blockHead.FindStringSubmatch(t); m != nil {
				name = m[1]
				cur.Reset()
				cur.WriteString(l)
			}
			continue
		}
		cur.WriteString(l)
		if t == "    }," {
			out[name] = cur.String()
			name = ""
		}
	}
	return out
}

// EmptyNotice is the notice a plan with no steps and no other notice is written with.
const EmptyNotice = "No steps planned"

// Good reports whether a block holds at least one planned step.
func Good(block string) bool {
	_, rest, ok := strings.Cut(block, "      steps = {\n")
	return ok && strings.HasPrefix(rest, "        {")
}

// KeyOf is the name a block is keyed by in Blocks.
func KeyOf(character string) string { return digest.Quote(character) }

// withNotice returns block with its notice line set to notice (removed when empty).
func withNotice(block, notice string) string {
	head, rest, _ := strings.Cut(block, "\n")
	var keep []string
	for _, l := range strings.SplitAfter(rest, "\n") {
		if !strings.HasPrefix(l, "      notice = ") {
			keep = append(keep, l)
		}
	}
	out := head + "\n"
	if notice != "" {
		out += "      notice = " + digest.Quote(notice) + ",\n"
	}
	return out + strings.Join(keep, "")
}
