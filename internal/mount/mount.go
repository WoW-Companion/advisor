// Package mount is the first-mount goal: the gold a character saves toward Apprentice Riding (level 40,
// 100g, from the race's riding trainer), when they can afford it, and where their race trains it.
package mount

import (
	"fmt"
	"strings"

	"github.com/WoW-Companion/advisor/internal/character"
)

// The riding rules of WoW Forever (BC-style). Sources: warcrafttavern.com/forever/guides/riding and the
// method.gg and games.gg WoW Forever mount guides (Oct to Nov 2026): Apprentice Riding at level 40 for 100g,
// a tenth off at Honored with the home faction, and the first racial mount free from the trainer's quest chain.
const (
	Level      = 40       // the level Apprentice Riding is learned
	ShowFrom   = 30       // the goal shows from this level
	SaveFrom   = 35       // from this level a purchase that dips into the savings is flagged
	Cost       = 1000000  // copper: 100g
	HonoredOff = 900000   // copper: 90g at Honored
	JourneyG   = "1,000g" // Journeyman Riding at level 60, with 200g more for a swift mount
)

// DipNote is added to a purchase suggestion that would drop the character's gold below the mount cost.
const DipNote = "(this dips into your mount money)"

// Trainer is a race's riding trainer. The dataset has no coordinates for NPCs, so the rows are kept here: Map is
// the UI map id of the zone (0: resolved by Zone's name at plan time), X and Y are the map percent.
// Source: the WoW Forever riding guides named above.
type Trainer struct {
	Race    string // display name
	NPC     string
	Spot    string // the place in words: "Fairweather Stables, Zephras Isle"
	Zone    string
	Map     int
	X, Y    float64
	Vendor  string
	Mount   string
	City    string // the home city, for "Honored with <city>"
	Faction string // the home faction's reputation name
}

var trainers = map[string]Trainer{
	"human":    {"Human", "Randal Hunter", "Eastvale Logging Camp, Elwynn Forest", "Elwynn Forest", 1429, 84.3, 64.9, "Katie Hunter", "Horse", "Stormwind City", "Stormwind"},
	"nightelf": {"Night Elf", "Jartsam", "Darnassus", "Darnassus", 1457, 38.1, 16.1, "Lelanai", "Saber", "Darnassus", "Darnassus"},
	"dwarf":    {"Dwarf", "Ultham Ironhorn", "Amberstill Ranch, Dun Morogh", "Dun Morogh", 1426, 63.7, 50.1, "Veron Amberstill", "Ram", "Ironforge", "Ironforge"},
	"gnome":    {"Gnome", "Binjy Featherwhistle", "Steelgrill's Depot, Dun Morogh", "Dun Morogh", 1426, 49.2, 48.1, "Milli Featherwhistle", "Mechanostrider", "Ironforge", "Gnomeregan Exiles"},
	"skyborne": {"Skyborne", "Genn Fairweather", "Fairweather Stables, Zephras Isle", "Zephras Isle", 0, 53.8, 81.3, "Genn Fairweather", "Galestrider", "Zephras Isle", "Skyborne"},
	"orc":      {"Orc", "Kildar", "Orgrimmar", "Orgrimmar", 1454, 69.4, 13.1, "Ogunaro Wolfrunner", "Wolf", "Orgrimmar", "Orgrimmar"},
	"troll":    {"Troll", "Xar'Ti", "Sen'jin Village, Durotar", "Durotar", 1411, 55.3, 75.5, "Zjolnir", "Raptor", "Orgrimmar", "Darkspear Trolls"},
	"tauren":   {"Tauren", "Kar Stormsinger", "Bloodhoof Village, Mulgore", "Mulgore", 1412, 46.8, 61.9, "Harb Clawhoof", "Kodo", "Thunder Bluff", "Thunder Bluff"},
	"undead":   {"Undead", "Velma Warnam", "Brill, Tirisfal Glades", "Tirisfal Glades", 1420, 60.2, 52.4, "Zachariah Post", "Skeletal horse", "Undercity", "Undercity"},
}

// homeCities are the home cities of races with no trainer row: the label says which city to ask in.
var homeCities = map[string]string{"draenei": "The Exodar", "bloodelf": "Silvermoon City", "goblin": "Orgrimmar", "worgen": "Stormwind City", "pandaren": ""}

func raceKey(race string) string {
	k := strings.ToLower(strings.NewReplacer(" ", "", "'", "", "-", "", "_", "").Replace(race))
	switch {
	case strings.Contains(k, "skyborn"):
		return "skyborne"
	case k == "scourge":
		return "undead"
	}
	return k
}

// TrainerOf is the riding trainer row of the race; ok is false for a race with none.
func TrainerOf(race string) (Trainer, bool) {
	t, ok := trainers[raceKey(race)]
	return t, ok
}

// CityOf is the home city to ask in for a race with no trainer row ("" when unknown).
func CityOf(race string) string { return homeCities[raceKey(race)] }

// Kind says what the character gets.
type Kind int

const (
	None       Kind = iota // nothing to say
	Saving                 // a gold goal: the progress line
	ClassQuest             // a Paladin or Warlock at 40: the class quest
)

// Status is where a character stands on the first mount.
type Status struct {
	Kind    Kind
	Level   int
	Have    int // copper
	Cost    int // copper: 100g, or 90g at Honored
	Honored bool
	Alts    int // copper on the player's other characters of the same realm and faction
	Race    string
	Class   string
	Trainer Trainer
	HasRow  bool // the race has a trainer row
}

// Ready is true at level 40 with the gold.
func (s Status) Ready() bool { return s.Kind == Saving && s.Level >= Level && s.Have >= s.Cost }

// Short is the copper still needed, 0 when none.
func (s Status) Short() int { return max(s.Cost-s.Have, 0) }

var ridingSpells = map[int64]bool{33388: true, 33391: true, 34090: true, 34091: true}

// mountItemWords mark an item in the bags or bank that is a mount.
var mountItemWords = []string{"reins of", "bridle", "horn of the", "whistle of", "mechanostrider", "skeletal horse", "kodo", "riding horse", "riding ram", "riding saber", "riding wolf", "riding raptor"}

// hasRiding reports whether the capture shows riding or a mount; known is false when the capture cannot tell.
func hasRiding(c character.Character) (has, known bool) {
	if !c.SkillsCaptured {
		return false, false
	}
	for _, s := range c.Skills {
		if strings.Contains(strings.ToLower(s.Name), "riding") {
			return true, true
		}
	}
	for id := range c.KnownSpells {
		if ridingSpells[id] && c.KnownSpells[id] {
			return true, true
		}
	}
	for _, list := range [][]character.ItemStack{c.Bags, c.Bank} {
		for _, it := range list {
			n := strings.ToLower(it.Name)
			for _, w := range mountItemWords {
				if strings.Contains(n, w) {
					return true, true
				}
			}
		}
	}
	return false, true
}

func honored(c character.Character, t Trainer) bool {
	for _, r := range c.Reputations {
		n := strings.ToLower(r.Name)
		if r.Standing != nil && *r.Standing >= 6 && (strings.EqualFold(r.Name, t.Faction) || (t.Faction == "Skyborne" && strings.Contains(n, "skyborn"))) {
			return true
		}
	}
	return false
}

// Of is the character's mount status. others are the player's other captured characters (their gold is
// mentioned, never counted as the character's own).
func Of(c character.Character, others []character.Character) Status {
	if c.Level == nil || *c.Level < ShowFrom {
		return Status{}
	}
	if has, known := hasRiding(c); has || !known {
		return Status{}
	}
	s := Status{Level: *c.Level, Race: c.Race, Class: c.Class}
	if strings.EqualFold(c.Class, "paladin") || strings.EqualFold(c.Class, "warlock") {
		if s.Level >= Level {
			s.Kind = ClassQuest
		}
		return s
	}
	s.Kind = Saving
	if c.Money != nil {
		s.Have = *c.Money
	}
	s.Cost = Cost
	if t, ok := TrainerOf(c.Race); ok {
		s.Trainer, s.HasRow = t, true
		if honored(c, t) {
			s.Honored, s.Cost = true, HonoredOff
		}
	}
	for _, o := range others {
		if o.Key != c.Key && o.Realm == c.Realm && strings.EqualFold(o.Faction, c.Faction) && o.Money != nil {
			s.Alts += *o.Money
		}
	}
	return s
}

// Gold writes copper as "91g 70s": rounded down to the silver, no copper. Zero is "0s".
func Gold(copper int) string { return silver(copper / 100) }

// GoldUp is Gold rounded up to the next silver, for what is still missing.
func GoldUp(copper int) string { return silver((copper + 99) / 100) }

func silver(s int) string {
	g, sv := s/100, s%100
	switch {
	case g > 0 && sv > 0:
		return fmt.Sprintf("%dg %ds", g, sv)
	case g > 0:
		return fmt.Sprintf("%dg", g)
	}
	return fmt.Sprintf("%ds", sv)
}

// costWord is the cost with its discount named: "100g (90g at Honored with Orgrimmar)" or "90g (Honored discount)".
func (s Status) costWord() string {
	if s.Honored {
		return Gold(s.Cost) + " (Honored discount)"
	}
	return Gold(Cost)
}

func (s Status) honoredHint() string {
	if s.Honored {
		return ""
	}
	city := s.Trainer.City
	if city == "" {
		city = CityOf(s.Race)
	}
	if city == "" {
		return " (" + Gold(HonoredOff) + " at Honored)"
	}
	return " (" + Gold(HonoredOff) + " at Honored with " + city + ")"
}

func (s Status) altsWord() string {
	if s.Alts < 100 {
		return ""
	}
	return ", your alts hold " + Gold(s.Alts)
}

// Line is the progress line for the plan's notice: "" when the character is ready (the errand speaks) or has no goal.
func (s Status) Line() string {
	if s.Kind != Saving || s.Ready() {
		return ""
	}
	switch {
	case s.Level >= Level:
		return "Mount: " + GoldUp(s.Short()) + " short of " + s.costWord() + s.honoredHint() + s.altsWord()
	case s.Have >= s.Cost:
		return "Mount at 40: you have the " + s.costWord() + ". Keep it for level 40" + s.altsWord()
	}
	return "Mount at 40: " + Gold(s.Have) + " of " + s.costWord() + ", " + GoldUp(s.Short()) + " to go" + s.honoredHint() + s.altsWord()
}

// ClassLine is the LATER line for a Paladin or Warlock at 40.
func (s Status) ClassLine() string {
	if s.Kind != ClassQuest {
		return ""
	}
	class := strings.ToUpper(s.Class[:1]) + strings.ToLower(s.Class[1:])
	return "Mount: your " + strings.ToLower(class) + " class quest teaches riding and gives your mount, no trainer or gold needed"
}

// Errand is the label of the ride-learning errand.
func (s Status) Errand() string {
	if s.HasRow {
		return "Learn to ride: " + s.Trainer.NPC + ", " + s.Trainer.Spot + ". Your mount comes free with the quest."
	}
	if city := CityOf(s.Race); city != "" {
		return "Learn to ride: ask the riding trainer in " + city + ". Your mount comes free with the quest."
	}
	return "Learn to ride: ask the riding trainer in your race's home city. Your mount comes free with the quest."
}

// Dips reports whether paying price (copper) now would leave the character under the mount cost. It is false
// when there is no goal, below SaveFrom, or when the price is unknown (0).
func Dips(c character.Character, price int) bool {
	s := Of(c, nil)
	return s.Kind == Saving && s.Level >= SaveFrom && price > 0 && s.Have-price < s.Cost
}

// AuctionGuess is the price assumed for an Auction House suggestion, which names no price: 30g, a mid-level
// piece. It only decides whether the dips-into-savings note shows.
const AuctionGuess = 300000

// DipsAuction is Dips for a suggestion that names no price (the Auction House).
func DipsAuction(c character.Character) bool { return Dips(c, AuctionGuess) }

// Answer is the /ask text: the numbers and the trainer in plain words.
func (s Status) Answer(name string) string {
	var b strings.Builder
	switch s.Kind {
	case ClassQuest:
		b.WriteString(s.ClassLine() + ". ")
	case Saving:
		b.WriteString("Apprentice Riding is learned at level 40 for " + s.costWord() + s.honoredHint() + ". ")
		switch {
		case s.Level < Level && s.Have >= s.Cost:
			b.WriteString("You have the gold (" + Gold(s.Have) + "); keep it for level 40. ")
		case s.Level < Level:
			b.WriteString("You have " + Gold(s.Have) + ", " + GoldUp(s.Short()) + " short, and you reach level 40 in " + fmt.Sprint(Level-s.Level) + " more levels. ")
		case s.Have >= s.Cost:
			b.WriteString("You are level 40 with " + Gold(s.Have) + ": you can learn it now. ")
		default:
			b.WriteString("You are level 40 but " + GoldUp(s.Short()) + " short of it (you have " + Gold(s.Have) + "). ")
		}
		if s.altsWord() != "" {
			b.WriteString("Your alts hold " + Gold(s.Alts) + " (not counted as yours). ")
		}
		if s.HasRow {
			b.WriteString("Your race trains it at " + s.Trainer.NPC + ", " + s.Trainer.Spot + ", and the trainer's Learning to Ride quest, handed in at " + s.Trainer.Vendor + ", gives your first " + s.Trainer.Mount + " free. ")
		} else if city := CityOf(s.Race); city != "" {
			b.WriteString("The game data has no riding trainer for your race: ask in " + city + ". ")
		} else {
			b.WriteString("The game data has no riding trainer for your race: ask in your race's home city. ")
		}
	}
	b.WriteString("Journeyman Riding at level 60 costs " + JourneyG + ", plus 200g for a swift mount.")
	return b.String()
}
