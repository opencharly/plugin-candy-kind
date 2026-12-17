# AGENTS.md — plugin-candy-kind

Standalone plugin repo serving the `candy` box⊻layer factory kind
(`kind:candy`, compiled-in). The plugin is a Go module at
`candy/plugin-candy-kind/` (module path
`github.com/opencharly/plugin-candy-kind/candy/plugin-candy-kind`); the root
`charly.yml` only declares `discover: candy` so the repo is a project and its
candy is scanned.

Canonical files:

- `candy/plugin-candy-kind/charly.yml` — the `plugin-candy-kind:` candy entity
  (`plugin:` block, `plan:` check).
- `candy/plugin-candy-kind/plugin.go` — the one-service `kind:candy` server
  (`NewMeta()`, `NewServer()`): `Resolve` echoes the host-threaded box/layer
  node as opaque bytes with its digest, and `Build` relays `#BuildInput` to the
  one build producer through the core-relayed `api:native_image_build` api and
  returns `#BuildOutput`.
- `candy/plugin-candy-kind/schema/candykind.cue` — the self-contained
  `#CandyKindPlugin`.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.
- `README.md` — user overview only; never agent guidance.

## Load these skills first (R0)

- `/charly-image:image` — the schema for `kind: candy` (charly.yml authoring —
  `base:`/`from:` makes an image; neither makes a layer). This candy carries no
  `skill:` entity of its own; the gap is recorded against
  [opencharly/opencharly#291](https://github.com/opencharly/opencharly/issues/291).
- `/charly-internals:plugin` — the plugin authoring reference: the `plugin:`
  block, the `kind` provider class, the per-plugin CUE-schema contract.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...` in `candy/plugin-candy-kind/` — compile the plugin module.
- `go test ./...` in `candy/plugin-candy-kind/` — the plugin's Go tests.
- `charly box validate` at the repo root — the structural check (the candy +
  `plugin:` block, CUE schema).
- The merge gate is the **org-wide** `charly/pr-validator` (required check
  `validate / validate`, defined in `opencharly/.github`); this repo has **no**
  per-repo candy gate.
- The changed path is exercised by EVERY box and layer decode across the
  ecosystem (every image and composed layer routes through this kind).

## Modify this repo

- Edit the `plugin-candy-kind:` candy entity, the Go source, and
  `schema/candykind.cue` **together** — the schema is the single source for the
  kind's served declaration surface.
- The rich `candy:` value is validated host-side against `#CandyValue`; the
  plugin's `Resolve` only ECHOES the host-pre-decoded node. Keep the two shapes
  (`candy-image` → box, `candy-layer` → layer) in step with the host's fold.
- `Build` opens no store and selects no target (D-PROTO-13): it forwards the
  same `#BuildInput` to plugin-build's `api:native_image_build` over core's
  relay and returns the producer's `#BuildOutput`; core's Build stage driver
  records the reachable store entry from the returned artifact digest.

## Landing

- PR-only. Every change lands through a pull request; the org-required
  `charly/pr-validator` validates the diff and body and arms native auto-merge on
  PASS. Direct pushes to `main` are blocked.
- History is `git log`: one squash commit per PR, whose message is the PR title and
  body, at its CalVer tag.
- The authoritative rulebook is the umbrella `AGENTS.md` in
  `opencharly/opencharly` and `charly/AGENTS.md` in the charly repo. Do not
  restate its rules here.
