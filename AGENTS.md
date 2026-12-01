# Working in this repository

- Before you finish, run `make fix`: it runs `gofmt -w` on the Go files your branch changed since its
  merge-base with `origin/main`. Formatting is fixed, not failed. `make verify` still fails on `gofmt -l`
  drift until the harness's per-instance pre-finish checks land (HARN-1179).
- A player-visible change adds `changes/<MISSION-ID>.md` (see `changes/README.md`). Note-writing rules (length,
  numbers, developer words) are warnings, not failures.
- Never edit `VERSION`, `CHANGELOG.md` or the overlay version fields: only `make release-prep` writes them.
- Player-facing limits (digest, insights, asks, what's new line counts) are product behaviour: leave them alone.
