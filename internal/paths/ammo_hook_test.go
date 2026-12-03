package paths_test

import (
	"github.com/WoW-Companion/advisor/internal/ask"
	"github.com/WoW-Companion/advisor/internal/character"
	"github.com/WoW-Companion/advisor/internal/store"
)

// crAmmoFacts is the ammunition facts for a question.
var crAmmoFacts = func(c character.Character, ds store.DataStore, q string) string { return ask.AmmoFacts(c, ds, q) }
