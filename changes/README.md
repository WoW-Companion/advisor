# Change fragments

A change adds `changes/<MISSION-ID>.md` with its player-facing bullets (`- ` lines, one change each, about
100 characters, plain player words: see `docs/releasing.md`). It never edits `VERSION`, `CHANGELOG.md` or the
overlay version fields. `make release-prep` bundles the fragments into one new CHANGELOG section, removes
mission ids and file names from each bullet, and writes the version.

`make verify` checks every fragment against the same writing advice as the CHANGELOG (length, numbers, developer
words, mission ids, file names) and prints warnings; none of them fails anything. Only a fragment this branch
added or changed that cannot be released at all (no `- ` bullet) fails.
