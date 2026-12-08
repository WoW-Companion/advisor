package dungeonjournal

import (
	"sort"
	"strings"

	"github.com/WoW-Companion/advisor/internal/lua"
)

// assignment is one table literal assigned at the top level of a Lua file: `Name = {...}`,
// `a.b.Name = {...}`, `a.b.Name[key] = {...}` or `return {...}` (named "return").
type assignment struct {
	name string // the last word of the target, as written
	key  any    // the [key] of the target, nil when none
	text string // the table literal
}

func isIdent(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// skipOpaque returns the position after a comment or string starting at i, or i when none does.
func skipOpaque(s string, i int) int {
	switch {
	case strings.HasPrefix(s[i:], "--"):
		if lvl, end := longOpen(s, i+2); lvl >= 0 {
			return closeLong(s, end, lvl)
		}
		if nl := strings.IndexByte(s[i:], '\n'); nl >= 0 {
			return i + nl
		}
		return len(s)
	case s[i] == '"' || s[i] == '\'':
		q := s[i]
		for j := i + 1; j < len(s); j++ {
			switch s[j] {
			case '\\':
				j++
			case q:
				return j + 1
			case '\n':
				return j // an unterminated string ends at its line
			}
		}
		return len(s)
	case s[i] == '[':
		if lvl, end := longOpen(s, i); lvl >= 0 {
			return closeLong(s, end, lvl)
		}
	}
	return i
}

// longOpen reports the level of a long bracket opening at i (`[[`, `[=[`) and where its body starts, or -1.
func longOpen(s string, i int) (level, body int) {
	if i >= len(s) || s[i] != '[' {
		return -1, 0
	}
	j := i + 1
	for j < len(s) && s[j] == '=' {
		j++
	}
	if j < len(s) && s[j] == '[' {
		return j - i - 1, j + 1
	}
	return -1, 0
}

func closeLong(s string, body, level int) int {
	end := "]" + strings.Repeat("=", level) + "]"
	if k := strings.Index(s[body:], end); k >= 0 {
		return body + k + len(end)
	}
	return len(s)
}

// balanced returns the end (exclusive) of the table literal that opens at s[i] == '{', and false
// when it never closes.
func balanced(s string, i int) (int, bool) {
	depth := 0
	for j := i; j < len(s); {
		if k := skipOpaque(s, j); k != j {
			j = k
			continue
		}
		switch s[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return j + 1, true
			}
		}
		j++
	}
	return len(s), false
}

// scanTables finds the table literals a Lua data file assigns at its top level. Nothing is run:
// the text is only walked, so code around the tables (functions, calls, locals) is passed over.
func scanTables(src string) []assignment {
	src = strings.TrimPrefix(src, "\xef\xbb\xbf")
	var out []assignment
	var last string
	var key any
	for i := 0; i < len(src); {
		if j := skipOpaque(src, i); j != i {
			i = j
			continue
		}
		c := src[i]
		switch {
		case isIdent(c) && !(c >= '0' && c <= '9'):
			j := i
			for j < len(src) && (isIdent(src[j]) || src[j] == '.' || src[j] == ':') {
				j++
			}
			word := src[i:j]
			i = j
			last, key = word, nil
			if word == "return" {
				k := i
				for k < len(src) && strings.IndexByte(" \t\r\n", src[k]) >= 0 {
					k++
				}
				if k < len(src) && src[k] == '{' {
					if end, ok := balanced(src, k); ok {
						out = append(out, assignment{name: "return", text: src[k:end]})
						i = end
					}
				}
			}
		case c == '[' && last != "":
			end := strings.IndexByte(src[i:], ']')
			if end < 0 {
				return out
			}
			key = literalKey(src[i+1 : i+end])
			i += end + 1
		case c == '=' && last != "" && (i == 0 || strings.IndexByte("=<>~", src[i-1]) < 0) && (i+1 >= len(src) || src[i+1] != '='):
			k := i + 1
			for k < len(src) && strings.IndexByte(" \t\r\n", src[k]) >= 0 {
				k++
			}
			if k < len(src) && src[k] == '{' {
				end, ok := balanced(src, k)
				out = append(out, assignment{name: last[strings.LastIndexAny(last, ".:")+1:], key: key, text: src[k:end]})
				if !ok {
					return out
				}
				i = end
				last, key = "", nil
				continue
			}
			i++
			last, key = "", nil
		case c == '{': // a table that is not assigned (a call's argument, an `or {}` default): not data of ours
			end, _ := balanced(src, i)
			i = end
			last, key = "", nil
		default:
			i++
		}
	}
	return out
}

// literalKey reads a number or quoted string key, nil for anything else.
func literalKey(s string) any {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	if n := atoi(s); n != 0 || s == "0" {
		return int64(n)
	}
	return nil
}

// fileTables parses every top-level table of a file into {lower-cased name: table}. A table that
// does not parse is counted in bad. Keyed assignments (`X[12] = {...}`) are folded into one table
// per name.
func fileTables(src string) (tables map[string]lua.Table, bad int) {
	tables = map[string]lua.Table{}
	for _, a := range scanTables(src) {
		parsed, err := lua.Parse("t = " + a.text)
		t, _ := parsed["t"].(lua.Table)
		if err != nil || t == nil {
			bad++
			continue
		}
		name := strings.ToLower(a.name)
		if a.key == nil {
			if tables[name] == nil {
				tables[name] = t
				continue
			}
			for k, v := range t {
				tables[name][k] = v
			}
			continue
		}
		if tables[name] == nil {
			tables[name] = lua.Table{}
		}
		tables[name][a.key] = t
	}
	return tables, bad
}

// pickTable chooses a file's data table: the one named like the file's role, else the only one,
// else the largest.
func pickTable(tables map[string]lua.Table, roles ...string) lua.Table {
	for _, r := range roles {
		if t := tables[strings.ToLower(r)]; t != nil {
			return t
		}
	}
	var best lua.Table
	for _, name := range sortedNames(tables) {
		if t := tables[name]; len(t) > len(best) {
			best = t
		}
	}
	return best
}

func sortedNames(m map[string]lua.Table) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
