package route

import (
	"strings"
	"testing"
)

func TestBlocksAndNotice(t *testing.T) {
	e := Envelope{Generated: 1, Plans: []Plan{
		{Character: `A "x"`, Steps: []Stop{{N: 1, Kind: KindPickup, Label: "Take it"}}},
		{Character: "B", Steps: []Stop{}},
	}}
	b := Blocks(e.Lua())
	a := b[KeyOf(`A "x"`)]
	if len(b) != 2 || !Good(a) || Good(b[KeyOf("B")]) {
		t.Fatalf("blocks %v", b)
	}
	out := Envelope{Plans: []Plan{{Character: "A", Raw: a, Notice: "stale"}}}.Lua()
	if !strings.Contains(out, "notice = \"stale\",") || !strings.Contains(out, "Take it") {
		t.Fatal(out)
	}
	again := Blocks(out)[KeyOf(`A "x"`)]
	if strings.Count(withNotice(again, "stale"), "notice =") != 1 {
		t.Fatal("notice repeated")
	}
}

// A plan with no steps and no notice is never written without one.
func TestEmptyPlanLuaAlwaysHasNotice(t *testing.T) {
	lua := Envelope{Plans: []Plan{{Character: "Zehen", Steps: []Stop{}}, {Character: "Tryaj", Steps: []Stop{}, Notice: "No plan yet"}}}.Lua()
	if !strings.Contains(lua, `notice = "`+EmptyNotice+`"`) || !strings.Contains(lua, `notice = "No plan yet"`) {
		t.Fatalf("notices missing:\n%s", lua)
	}
}
