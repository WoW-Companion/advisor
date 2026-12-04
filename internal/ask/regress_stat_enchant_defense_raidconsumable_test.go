package ask

import (
	"strings"
	"testing"
)

// Stacking a stat is a gear question: no item stack size line, and a question of what to stack with no stat named reaches the stat check.
func TestStackingAStatIsNoItemStack(t *testing.T) {
	for _, q := range []string{
		"Should an enhancement shaman stack agility or strength?", "Is spirit worth stacking as a mage?", "Which stat should a feral druid tank stack?",
		"Is it worth stacking intellect as a holy priest?", "What should a fury warrior stack first?",
	} {
		if got := LimitFacts(q); strings.Contains(got, "Stack size:") {
			t.Errorf("LimitFacts(%q) has the item stack size line", q)
		}
	}
	for _, q := range []string{"How many potions stack in one bag slot?", "What is the stack size of linen cloth?"} {
		if got := LimitFacts(q); !strings.Contains(got, "Stack size:") {
			t.Errorf("LimitFacts(%q) lost the stack size line", q)
		}
	}
	for _, q := range []string{"What should a fury warrior stack first?", "What should a destruction warlock stack?"} {
		if !StatQuestion(Question{Text: q}) {
			t.Errorf("StatQuestion(%q) is false", q)
		}
	}
	if StatQuestion(Question{Text: "How many herbs stack in a bag slot?"}) {
		t.Error("an item stack question was taken for a stat question")
	}
}

// A defense figure asked in numbers ("490 defense") or as what a tank needs is a combat rating question.
func TestDefenseFigureIsCombatRating(t *testing.T) {
	for _, q := range []string{"Do I need 490 defense to tank Molten Core?", "How much defense do I need to tank a raid boss?", "How much defense does a warrior need for tanking?"} {
		if got := LimitFacts(q); !strings.Contains(got, "Combat ratings and caps:") {
			t.Errorf("LimitFacts(%q) lacks the combat rating line", q)
		}
	}
	if got := LimitFacts("Where do I train defensive stance?"); strings.Contains(got, "Combat ratings and caps:") {
		t.Errorf("a stance question got the combat rating line")
	}
}

// "two-hand" holds the word hand: the two-handed weapon slot comes before the gloves, and a one-handed weapon is a weapon.
func TestEnchantSlotWords(t *testing.T) {
	for _, tc := range []struct{ q, slot string }{
		{"What enchant goes on a two-hand weapon?", "2H Weapon"}, {"Which enchants fit a two-handed sword?", "2H Weapon"}, {"Which enchants fit a one-handed weapon?", "Weapon"},
		{"What should I enchant my bracers with?", "Bracer"}, {"Should I enchant my offhand?", "Off-Hand"}, {"What enchant can I put on my gloves?", "Gloves"},
		{"What is the best head enchant at level 60?", "?"}, {"Which enchants can I put on my hands?", "Gloves"},
	} {
		if got := enchantSlotList(tc.q); got != tc.slot {
			t.Errorf("enchantSlotList(%q) = %q, want %q", tc.q, got, tc.slot)
		}
	}
}

// Which enchant to use is a question the data cannot rank and a guide page can; a formula's skill is a recipe row.
func TestEnchantPickMayReadGuide(t *testing.T) {
	for _, q := range []string{"What are the best enchants for a rogue?", "What enchant is best for a tank's chest?", "Which enchants should I put on a priest's cloak and bracers?", "What should I enchant my weapon with?"} {
		if !GuideLookup(q) {
			t.Errorf("GuideLookup(%q) is false", q)
		}
	}
	for _, q := range []string{"At what skill do I learn Enchant Bracer - Minor Stamina?", "What materials does Enchant Cloak - Minor Agility need?", "What slot is Enchant Chest - Major Health for?"} {
		if GuideLookup(q) {
			t.Errorf("GuideLookup(%q) is true: a recipe row answers it", q)
		}
	}
}

// What a raid takes, asked with no flask or potion named, still gets the raid consumable line; a weapon buff in a raid is no weapon drop.
func TestRaidConsumableWithoutAnItemNamed(t *testing.T) {
	for _, q := range []string{
		"What do raiders usually bring to Naxxramas?", "What buffs should I have before pulling Ragnaros?", "What food buff should I eat before a raid?", "Which weapon buff should I use for a rogue in raids?",
	} {
		if got := ConsumableFacts(nil, q); !strings.Contains(got, "Raid consumables:") {
			t.Errorf("ConsumableFacts(%q) lacks the raid consumable line", q)
		}
		if !GuideLookup(q) {
			t.Errorf("GuideLookup(%q) is false", q)
		}
	}
	for _, q := range []string{"Which weapon buff should I use for a rogue in raids?", "What weapon buff does Ragnaros have?"} {
		if bossLootAsked(q) || raidLootAsked(q) {
			t.Errorf("%q was taken for a question of raid loot", q)
		}
	}
	for _, q := range []string{"What buffs does Ragnaros have?", "What should I bring to the inn?"} {
		if raidConsumableAsked(q) {
			t.Errorf("raidConsumableAsked(%q) is true", q)
		}
	}
}

// "Is it good", "is it worth it" and "where do I get" name the consumable's own row: its level, price and recipe, and a flask's or elixir's effect is a guide page's.
func TestConsumableGoodAndWhereToGet(t *testing.T) {
	ds := cqStore()
	for _, tc := range []struct{ q, want string }{
		{"Is Elixir of the Sages good for a mage?", "- Elixir of the Sages: requires level"}, {"Where do I get Elixir of the Mongoose?", "- Elixir of the Mongoose: requires level"},
		{"Is Flask of the Titans worth it?", "- Flask of the Titans: requires level"},
	} {
		if got := ConsumableFacts(ds, tc.q); !strings.Contains(got, tc.want) {
			t.Errorf("ConsumableFacts(%q) lacks %q:\n%s", tc.q, tc.want, got)
		}
	}
	for _, q := range []string{"Is Elixir of the Sages good for a mage?", "Which potion should a healer drink on a boss fight?", "Is Flask of the Titans worth it?", "What does Flask of Supreme Power do?"} {
		if !GuideLookup(q) {
			t.Errorf("GuideLookup(%q) is false", q)
		}
	}
	for _, q := range []string{"How much does a Flask of the Titans cost?", "What level do I need for the Flask of Supreme Power?", "Can I make Elixir of the Mongoose at skill 150?"} {
		if consumableEffectGuide(q) {
			t.Errorf("consumableEffectGuide(%q) is true: the rows answer it", q)
		}
	}
}
