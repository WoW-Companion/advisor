package digest

import (
	"testing"

	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/gear"
	"github.com/WoW-Companion/advisor/internal/mount"
	"github.com/WoW-Companion/advisor/internal/paths"
	"github.com/WoW-Companion/advisor/internal/vendors"
)

func TestUpgradeThatDipsIntoMountMoneyIsKeptAndFlagged(t *testing.T) {
	lvl, gold := 37, 1100000
	c := character.Character{Level: &lvl, Money: &gold, Class: "ROGUE", Race: "Skyborne", Faction: "Horde", SkillsCaptured: true}
	way := paths.Path{Kind: paths.Vendor, Line: "Buy it", Offer: &vendors.Offer{PriceCopper: 300000}}
	l := upgradeLine(c, "head", gear.Candidate{Item: gear.Item{Name: "Helm"}}, way, "")
	if len(l.Details) == 0 || l.Details[0] != mount.DipNote || l.Text != "Helm" {
		t.Fatalf("line: %+v", l)
	}
	gold = 1400000
	if l := upgradeLine(c, "head", gear.Candidate{Item: gear.Item{Name: "Helm"}}, way, ""); len(l.Details) > 0 && l.Details[0] == mount.DipNote {
		t.Fatalf("flagged with 110g to spare: %+v", l)
	}
}
